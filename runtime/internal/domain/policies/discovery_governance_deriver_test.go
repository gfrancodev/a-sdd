package policies_test

import (
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

var discoveryDefinitions = []entities.PolicyDefinition{
	{ID: "git.commits.convention", Domain: "git", Type: entities.PolicyEnum, Default: "free", Options: []entities.PolicyOption{{Value: "free"}, {Value: "conventional"}, {Value: "gitmoji-conventional"}}},
	{ID: "quality.lint.enabled", Domain: "quality", Type: entities.PolicyBoolean, Default: "false"},
	{ID: "testing.coverage.minimum", Domain: "testing", Type: entities.PolicyInteger, Default: "0", HasMinimum: true, Minimum: 0, HasMaximum: true, Maximum: 100},
	{ID: "git.push.allowed", Domain: "git", Type: entities.PolicyBoolean, Default: "false", Protected: true},
	{ID: "ci.provider", Domain: "ci", Type: entities.PolicyString, Default: "none"},
}

func discoveryEffective(overrides map[string]entities.EffectivePolicy) entities.EffectiveGovernance {
	effective := entities.EffectiveGovernance{Policies: map[string]entities.EffectivePolicy{}}
	for _, definition := range discoveryDefinitions {
		effective.Policies[definition.ID] = entities.EffectivePolicy{Definition: definition, Value: definition.Default, Layer: entities.LayerPlugin, Status: entities.StatusDefault}
	}
	for id, policy := range overrides {
		effective.Policies[id] = policy
	}
	return effective
}

func deriveGovernance(layer []entities.PolicyAssignment, effective entities.EffectiveGovernance, matches ...entities.DiscoveryMatch) entities.DiscoveryGovernanceDerivation {
	return policies.DiscoveryGovernanceDeriver{}.Derive(policies.DiscoveryGovernanceInput{
		Matches: matches, Definitions: discoveryDefinitions, Layer: entities.GovernanceLayerDocument{Layer: entities.LayerRepository, Source: "governance/project.xml", Assignments: layer},
		Effective: effective, Parameters: discoveryParameters,
	})
}

func outcomeOf(t *testing.T, derivation entities.DiscoveryGovernanceDerivation, policy string) entities.DiscoveryPolicyOutcome {
	t.Helper()
	for _, outcome := range derivation.Outcomes {
		if outcome.Policy == policy {
			return outcome
		}
	}
	t.Fatalf("no outcome for %s among %+v", policy, derivation.Outcomes)
	return entities.DiscoveryPolicyOutcome{}
}

func assignmentOf(derivation entities.DiscoveryGovernanceDerivation, policy string) (entities.PolicyAssignment, bool) {
	for _, assignment := range derivation.Layer.Assignments {
		if assignment.ID == policy {
			return assignment, true
		}
	}
	return entities.PolicyAssignment{}, false
}

func TestDiscoveryGovernanceAdoptsOnlyHighConfidence(t *testing.T) {
	lint := withPolicy(discoveryMatch("eslint", "quality", 1, ".eslintrc.json"), "quality.lint.enabled", "true", "high")
	coverage := withPolicy(discoveryMatch("coverage-threshold", "testing", 2, "vitest.config.ts"), "testing.coverage.minimum", "80", "medium")
	provider := withPolicy(discoveryMatch("workflow", "ci", 3, ".github/workflows/ci.yml"), "ci.provider", "github-actions", "low")

	derivation := deriveGovernance(nil, discoveryEffective(nil), lint, coverage, provider)
	if !derivation.Changed || len(derivation.Layer.Assignments) != 1 {
		t.Fatalf("only the value of high confidence enters the layer, got %+v", derivation.Layer.Assignments)
	}
	adopted := derivation.Layer.Assignments[0]
	if adopted.ID != "quality.lint.enabled" || adopted.Value != "true" || adopted.Status != entities.StatusDetected || adopted.Origin != "discovery:eslint" {
		t.Fatalf("an adopted value is detected and names its detectors, got %+v", adopted)
	}
	if derivation.Layer.Layer != entities.LayerRepository || derivation.Layer.Source != "governance/project.xml" {
		t.Fatalf("the derivation writes the repository layer, got %+v", derivation.Layer)
	}
	for policy, action := range map[string]string{"quality.lint.enabled": "adopted", "testing.coverage.minimum": "recommended", "ci.provider": "noted"} {
		if outcome := outcomeOf(t, derivation, policy); outcome.Action != action {
			t.Errorf("%s: action %s, expected %s", policy, outcome.Action, action)
		}
	}
	findings := policies.DiscoveryGovernanceDeriver{}.Findings(derivation.Outcomes)
	lintFinding := findingByID(t, findings, "governance.quality.lint.enabled")
	if lintFinding.Status != "detected" || lintFinding.Strategy != "adopt" || lintFinding.Detector != "eslint" || lintFinding.Sources[0].Path != ".eslintrc.json" || lintFinding.Domain != "governance" {
		t.Fatalf("an adopted value is recorded with its detectors and sources, got %+v", lintFinding)
	}
	if recommended := findingByID(t, findings, "governance.testing.coverage.minimum"); recommended.Status != "inferred" || recommended.Strategy != "adopt" || recommended.Confidence != "medium" {
		t.Fatalf("a medium value is a recommendation, got %+v", recommended)
	}
	if noted := findingByID(t, findings, "governance.ci.provider"); noted.Status != "inferred" || noted.Strategy != "none" || noted.Confidence != "low" {
		t.Fatalf("a low value stays a note, got %+v", noted)
	}

	again := deriveGovernance(derivation.Layer.Assignments, discoveryEffective(nil), lint, coverage, provider)
	if again.Changed {
		t.Fatalf("the same findings change nothing, got %+v", again.Layer.Assignments)
	}
}

func TestDiscoveryGovernanceCorroboratesAcrossDomainsOnly(t *testing.T) {
	husky := withPolicy(discoveryMatch("husky-commitlint", "quality", 1, ".husky/commit-msg"), "git.commits.convention", "conventional", "medium")
	workflow := withPolicy(discoveryMatch("workflow-commitlint", "ci", 2, ".github/workflows/ci.yml"), "git.commits.convention", "conventional", "medium")
	sameDomain := withPolicy(discoveryMatch("lefthook-commitlint", "quality", 3, "lefthook.yml"), "git.commits.convention", "conventional", "medium")
	weak := withPolicy(discoveryMatch("history-sample", "git", 4, ".git/packed-refs"), "git.commits.convention", "conventional", "low")

	across := deriveGovernance(nil, discoveryEffective(nil), husky, workflow)
	if outcome := outcomeOf(t, across, "git.commits.convention"); outcome.Action != "adopted" || outcome.Confidence != "high" || strings.Join(outcome.Detectors, ",") != "husky-commitlint,workflow-commitlint" {
		t.Fatalf("two medium yields of different domains rise to high, got %+v", outcome)
	}
	if assignment, _ := assignmentOf(across, "git.commits.convention"); assignment.Origin != "discovery:husky-commitlint,workflow-commitlint" {
		t.Fatalf("the origin lists every detector, got %q", assignment.Origin)
	}
	within := deriveGovernance(nil, discoveryEffective(nil), husky, sameDomain)
	if outcome := outcomeOf(t, within, "git.commits.convention"); outcome.Action != "recommended" || outcome.Confidence != "medium" {
		t.Fatalf("two medium yields of one domain stay medium, got %+v", outcome)
	}
	withLow := deriveGovernance(nil, discoveryEffective(nil), husky, weak)
	if outcome := outcomeOf(t, withLow, "git.commits.convention"); outcome.Action != "recommended" {
		t.Fatalf("a low yield never raises anything, got %+v", outcome)
	}
	onlyLow := deriveGovernance(nil, discoveryEffective(nil), weak, withPolicy(discoveryMatch("other-sample", "ci", 5, "x"), "git.commits.convention", "conventional", "low"))
	if outcome := outcomeOf(t, onlyLow, "git.commits.convention"); outcome.Action != "noted" || len(onlyLow.Layer.Assignments) != 0 {
		t.Fatalf("two low yields stay a note, got %+v", outcome)
	}
}

func TestDiscoveryGovernanceSettlesDifferentValues(t *testing.T) {
	conventional := withPolicy(discoveryMatch("commitlint", "quality", 1, "commitlint.config.js"), "git.commits.convention", "conventional", "high")
	gitmoji := withPolicy(discoveryMatch("gitmoji", "quality", 2, ".gitmojirc.json"), "git.commits.convention", "gitmoji-conventional", "high")
	weakGitmoji := withPolicy(discoveryMatch("gitmoji-hint", "quality", 3, "package.json"), "git.commits.convention", "gitmoji-conventional", "medium")
	free := withPolicy(discoveryMatch("no-convention", "git", 4, ".git/config"), "git.commits.convention", "free", "high")
	weakFree := withPolicy(discoveryMatch("free-hint", "git", 5, "README.md"), "git.commits.convention", "free", "low")

	refined := deriveGovernance(nil, discoveryEffective(nil), conventional, gitmoji)
	if outcome := outcomeOf(t, refined, "git.commits.convention"); outcome.Action != "adopted" || outcome.Value != "gitmoji-conventional" || len(outcome.Alternatives) != 0 || len(outcome.Detectors) != 2 {
		t.Fatalf("a refinement is not a conflict: the more specific value is taken, got %+v", outcome)
	}
	stronger := deriveGovernance(nil, discoveryEffective(nil), conventional, weakGitmoji, weakFree)
	outcome := outcomeOf(t, stronger, "git.commits.convention")
	if outcome.Action != "adopted" || outcome.Value != "conventional" || len(outcome.Alternatives) != 2 || outcome.Alternatives[0].Value != "gitmoji-conventional" {
		t.Fatalf("the higher confidence wins and the others are discarded alternatives, got %+v", outcome)
	}
	listed := policies.DiscoveryGovernanceDeriver{}.Findings(stronger.Outcomes)[0]
	if !strings.Contains(listed.Sources[len(listed.Sources)-1].Text, "value free at low confidence from free-hint") {
		t.Fatalf("a discarded alternative is listed with its detector, got %+v", listed.Sources)
	}

	conflict := deriveGovernance(nil, discoveryEffective(nil), conventional, free)
	disputed := outcomeOf(t, conflict, "git.commits.convention")
	if disputed.Action != "conflicting" || disputed.Value != "" || len(disputed.Alternatives) != 2 {
		t.Fatalf("different values at the same highest confidence are a conflict, got %+v", disputed)
	}
	assignment, written := assignmentOf(conflict, "git.commits.convention")
	if !written || assignment.Status != entities.StatusConflicting || assignment.Value != "free" || assignment.Origin != "discovery:commitlint,no-convention" {
		t.Fatalf("the conflict is recorded without choosing a value, got %+v", assignment)
	}
	report := findingByID(t, policies.DiscoveryGovernanceDeriver{}.Findings(conflict.Outcomes), "governance.git.commits.convention")
	texts := []string{}
	for _, source := range report.Sources {
		texts = append(texts, source.Path+source.Text)
	}
	joined := strings.Join(texts, " | ")
	if report.Status != "conflicting" || !strings.Contains(joined, "value conventional at high confidence from commitlint") || !strings.Contains(joined, "value free at high confidence from no-convention") || !strings.Contains(joined, "commitlint.config.js") {
		t.Fatalf("one conflicting record lists every value with its detector and source, got %s", joined)
	}

	weakConflict := deriveGovernance(nil, discoveryEffective(nil), weakFree, withPolicy(discoveryMatch("weak-conventional", "ci", 6, "x"), "git.commits.convention", "conventional", "low"))
	if outcome := outcomeOf(t, weakConflict, "git.commits.convention"); outcome.Action != "noted" || len(weakConflict.Layer.Assignments) != 0 {
		t.Fatalf("weak signals that disagree ask nothing, got %+v", outcome)
	}
}

func TestDiscoveryGovernanceNeverReplacesWhatAPersonDecided(t *testing.T) {
	confirmed := entities.PolicyAssignment{ID: "quality.lint.enabled", Value: "false", Status: entities.StatusConfirmed, Origin: "user", Decision: "DEC-001"}
	delegated := entities.PolicyAssignment{ID: "git.commits.convention", Value: "conventional", Status: entities.StatusDelegated, Origin: "agent"}
	implicit := entities.PolicyAssignment{ID: "testing.coverage.minimum", Value: "70"}
	lint := withPolicy(discoveryMatch("eslint", "quality", 1, ".eslintrc.json"), "quality.lint.enabled", "true", "high")
	convention := withPolicy(discoveryMatch("commitlint", "quality", 2, "commitlint.config.js"), "git.commits.convention", "conventional", "high")
	coverage := withPolicy(discoveryMatch("coverage-threshold", "testing", 3, "vitest.config.ts"), "testing.coverage.minimum", "80", "high")

	derivation := deriveGovernance([]entities.PolicyAssignment{confirmed, delegated, implicit}, discoveryEffective(nil), lint, convention, coverage)
	if derivation.Changed || len(derivation.Layer.Assignments) != 3 || derivation.Layer.Assignments[0] != confirmed || derivation.Layer.Assignments[2] != implicit {
		t.Fatalf("confirmed, delegated and unmarked values are kept as they are, got %+v", derivation.Layer.Assignments)
	}
	kept := outcomeOf(t, derivation, "quality.lint.enabled")
	if kept.Action != "kept" || kept.Value != "false" || kept.Alternatives[0].Value != "true" {
		t.Fatalf("the difference is reported, got %+v", kept)
	}
	findings := policies.DiscoveryGovernanceDeriver{}.Findings(derivation.Outcomes)
	if len(findings) != 2 {
		t.Fatalf("only a difference is reported as a finding, got %d findings", len(findings))
	}
	difference := findingByID(t, findings, "governance.quality.lint.enabled")
	if difference.Strategy != "improve" || difference.Status != "confirmed" || !strings.Contains(difference.Description, "Detection found true") {
		t.Fatalf("a difference from a confirmed value is a finding with strategy improve, got %+v", difference)
	}
	if same := outcomeOf(t, derivation, "git.commits.convention"); same.Action != "kept" || len(same.Alternatives) != 0 {
		t.Fatalf("a detected value equal to the recorded one is only kept, got %+v", same)
	}
}

func TestDiscoveryGovernanceLeavesProtectedAndLockedPolicies(t *testing.T) {
	push := withPolicy(discoveryMatch("push-hook", "git", 1, ".husky/pre-push"), "git.push.allowed", "true", "high")
	lint := withPolicy(discoveryMatch("eslint", "quality", 2, ".eslintrc.json"), "quality.lint.enabled", "true", "high")
	undefined := withPolicy(discoveryMatch("unknown", "quality", 3, "x"), "quality.nothing", "true", "high")
	invalid := withPolicy(discoveryMatch("coverage-threshold", "testing", 4, "vitest.config.ts"), "testing.coverage.minimum", "250", "high")
	locked := discoveryEffective(map[string]entities.EffectivePolicy{"quality.lint.enabled": {Definition: discoveryDefinitions[1], Value: "false", Layer: entities.LayerOrganization, Status: entities.StatusConfirmed, Locked: true}})
	previous := entities.PolicyAssignment{ID: "git.push.allowed", Value: "true", Status: entities.StatusDetected, Origin: "discovery:push-hook"}

	derivation := deriveGovernance([]entities.PolicyAssignment{previous}, locked, push, lint, undefined, invalid)
	if len(derivation.Layer.Assignments) != 0 || !derivation.Changed {
		t.Fatalf("nothing is settled and a detected value of a protected policy leaves the layer, got %+v", derivation.Layer.Assignments)
	}
	for policy, action := range map[string]string{"git.push.allowed": "protected", "quality.lint.enabled": "locked", "quality.nothing": "rejected", "testing.coverage.minimum": "rejected"} {
		if outcome := outcomeOf(t, derivation, policy); outcome.Action != action {
			t.Errorf("%s: action %s, expected %s", policy, outcome.Action, action)
		}
	}
	protected := findingByID(t, policies.DiscoveryGovernanceDeriver{}.Findings(derivation.Outcomes), "governance.git.push.allowed")
	if protected.Status != "detected" || protected.Strategy != "none" || !strings.Contains(protected.Description, "only its authority changes it") {
		t.Fatalf("what was found about a protected policy is a finding for its authority, got %+v", protected)
	}
}

func TestDiscoveryGovernanceMarksVanishedEvidenceAsStale(t *testing.T) {
	adopted := entities.PolicyAssignment{ID: "quality.lint.enabled", Value: "true", Status: entities.StatusDetected, Origin: "discovery:eslint,make-lint"}
	weakened := entities.PolicyAssignment{ID: "testing.coverage.minimum", Value: "80", Status: entities.StatusDetected, Origin: "discovery:coverage-threshold"}
	human := entities.PolicyAssignment{ID: "ci.provider", Value: "github-actions", Status: entities.StatusConfirmed, Origin: "user"}
	weak := withPolicy(discoveryMatch("coverage-hint", "testing", 1, "README.md"), "testing.coverage.minimum", "60", "medium")

	derivation := deriveGovernance([]entities.PolicyAssignment{adopted, weakened, human}, discoveryEffective(nil), weak)
	if !derivation.Changed || len(derivation.Layer.Assignments) != 3 {
		t.Fatalf("a value whose evidence vanished is kept and marked, got %+v", derivation.Layer.Assignments)
	}
	stale, _ := assignmentOf(derivation, "quality.lint.enabled")
	if stale.Value != "true" || stale.Status != entities.StatusInferred || stale.Origin != "discovery:stale:eslint,make-lint" {
		t.Fatalf("the value stays, as inferred, with a stale origin, got %+v", stale)
	}
	lowered, _ := assignmentOf(derivation, "testing.coverage.minimum")
	if lowered.Value != "80" || lowered.Status != entities.StatusInferred {
		t.Fatalf("a value that no longer reaches high confidence is not replaced by a weaker one, got %+v", lowered)
	}
	if outcome := outcomeOf(t, derivation, "testing.coverage.minimum"); outcome.Action != "stale" || outcome.Alternatives[0].Value != "60" {
		t.Fatalf("the weaker value found now is listed, got %+v", outcome)
	}
	if outcome := outcomeOf(t, derivation, "quality.lint.enabled"); outcome.Action != "stale" || strings.Join(outcome.Detectors, ",") != "eslint,make-lint" {
		t.Fatalf("the outcome names the detectors that had adopted the value, got %+v", outcome)
	}
	if kept, _ := assignmentOf(derivation, "ci.provider"); kept != human {
		t.Fatalf("a confirmed value without detectors is untouched, got %+v", kept)
	}

	again := deriveGovernance(derivation.Layer.Assignments, discoveryEffective(nil), weak)
	if again.Changed {
		t.Fatalf("a stale value is marked once, got %+v", again.Layer.Assignments)
	}
	lint := withPolicy(discoveryMatch("eslint", "quality", 2, ".eslintrc.json"), "quality.lint.enabled", "true", "high")
	recovered := deriveGovernance(derivation.Layer.Assignments, discoveryEffective(nil), lint, weak)
	if back, _ := assignmentOf(recovered, "quality.lint.enabled"); back.Status != entities.StatusDetected || back.Origin != "discovery:eslint" {
		t.Fatalf("evidence that returns makes the value detected again, got %+v", back)
	}
	if detectors := policies.DiscoveryOriginDetectors("discovery:stale:eslint,make-lint"); strings.Join(detectors, " ") != "eslint make-lint" {
		t.Fatalf("the origin names its detectors, got %v", detectors)
	}
	if detectors := policies.DiscoveryOriginDetectors("user"); len(detectors) != 0 {
		t.Fatalf("an origin of a person names no detector, got %v", detectors)
	}
}

func TestDiscoveryGovernanceReadsOnlyTheProjectScope(t *testing.T) {
	machine := withPolicy(discoveryMatch("machine-tool", "runtime", 1, "/usr/bin/eslint"), "quality.lint.enabled", "true", "high")
	machine.Detector.Scope = entities.DiscoveryScopeMachine
	derivation := deriveGovernance(nil, discoveryEffective(nil), machine)
	if derivation.Changed || len(derivation.Outcomes) != 0 {
		t.Fatalf("a policy value never comes from the machine or the harness, got %+v", derivation.Outcomes)
	}
}
