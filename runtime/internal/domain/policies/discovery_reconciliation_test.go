package policies_test

import (
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

var discoveryParameters = entities.DiscoveryReconciliation{
	Refinements:      map[string][]string{"git.commits.convention": {"gitmoji-conventional", "conventional"}},
	ExclusiveAspects: []string{"git.provider", "git.default-branch"},
}

func discoveryMatch(id string, domain string, order int, source string) entities.DiscoveryMatch {
	return entities.DiscoveryMatch{
		Detector: entities.DiscoveryDetector{ID: id, Domain: domain, Scope: entities.DiscoveryScopeProject, Order: order},
		Sources:  []entities.DiscoverySource{{Path: source, Text: "the file exists"}},
	}
}

func withFinding(match entities.DiscoveryMatch, id string, confidence string, strategy string) entities.DiscoveryMatch {
	match.Detector.Findings = append(match.Detector.Findings, entities.DiscoveryFindingYield{ID: id, Confidence: confidence, Strategy: strategy, Description: "from " + match.Detector.ID})
	return match
}

func withPolicy(match entities.DiscoveryMatch, id string, value string, confidence string) entities.DiscoveryMatch {
	match.Detector.Policies = append(match.Detector.Policies, entities.DiscoveryPolicyYield{ID: id, Value: value, Confidence: confidence})
	return match
}

func withCapability(match entities.DiscoveryMatch, id string, confidence string, priority int, command ...string) entities.DiscoveryMatch {
	match.Detector.Capabilities = append(match.Detector.Capabilities, entities.DiscoveryCapabilityYield{ID: id, Confidence: confidence, Priority: priority, Command: command})
	return match
}

func findingByID(t *testing.T, findings []entities.DiscoveryFinding, id string) entities.DiscoveryFinding {
	t.Helper()
	for _, finding := range findings {
		if finding.ID == id {
			return finding
		}
	}
	t.Fatalf("no finding %s among %d findings", id, len(findings))
	return entities.DiscoveryFinding{}
}

func TestDiscoveryFindingReconcilerKeepsOneRecordPerFinding(t *testing.T) {
	weak := withFinding(discoveryMatch("files-of-github", "git", 1, ".github"), "git.provider.github", "medium", "adopt")
	strong := withFinding(discoveryMatch("origin-on-github", "git", 2, ".git/config"), "git.provider.github", "high", "improve")
	late := withFinding(discoveryMatch("origin-again", "git", 3, ".git/packed-refs"), "git.provider.github", "high", "none")
	late.Version = "2.0"
	other := withFinding(discoveryMatch("make", "project", 0, "Makefile"), "project.tooling.make", "low", "none")

	findings := policies.DiscoveryFindingReconciler{}.Reconcile([]entities.DiscoveryMatch{late, strong, weak, other}, discoveryParameters)
	if len(findings) != 2 || findings[0].ID != "git.provider.github" || findings[1].ID != "project.tooling.make" {
		t.Fatalf("one record per finding sorted by identifier, got %+v", findings)
	}
	merged := findings[0]
	if merged.Confidence != "high" || merged.Status != "detected" {
		t.Fatalf("the highest confidence wins and high means detected, got %s %s", merged.Confidence, merged.Status)
	}
	if merged.Detector != "origin-on-github" || merged.Description != "from origin-on-github" {
		t.Fatalf("the first detector in document order that reached the confidence is named, got %s", merged.Detector)
	}
	if len(merged.Sources) != 3 {
		t.Fatalf("the sources of every matching detector are kept, got %d", len(merged.Sources))
	}
	if merged.Strategy != "improve" {
		t.Fatalf("the most cautious strategy is kept, got %s", merged.Strategy)
	}
	if merged.Version != "2.0" {
		t.Fatalf("the first version reported is kept, got %q", merged.Version)
	}
	if findings[1].Status != "inferred" || findings[1].Confidence != "low" {
		t.Fatalf("anything below high is inferred, got %s %s", findings[1].Confidence, findings[1].Status)
	}
}

func TestDiscoveryFindingReconcilerMarksExclusiveAspectConflicts(t *testing.T) {
	github := withFinding(discoveryMatch("origin-on-github", "git", 1, ".git/config"), "git.provider.github", "high", "adopt")
	gitlab := withFinding(discoveryMatch("origin-on-gitlab", "git", 2, ".git/config"), "git.provider.gitlab", "high", "adopt")
	bitbucket := withFinding(discoveryMatch("files-of-bitbucket", "git", 3, "bitbucket-pipelines.yml"), "git.provider.bitbucket", "medium", "adopt")
	branch := withFinding(discoveryMatch("default-main", "git", 4, ".git/refs/remotes/origin/HEAD"), "git.default-branch.main", "high", "adopt")
	weakBranch := withFinding(discoveryMatch("default-master", "git", 5, ".git/packed-refs"), "git.default-branch.master", "low", "adopt")

	findings := policies.DiscoveryFindingReconciler{}.Reconcile([]entities.DiscoveryMatch{github, gitlab, bitbucket, branch, weakBranch}, discoveryParameters)
	for id, status := range map[string]string{
		"git.provider.github": "conflicting", "git.provider.gitlab": "conflicting", "git.provider.bitbucket": "inferred",
		"git.default-branch.main": "detected", "git.default-branch.master": "inferred",
	} {
		if found := findingByID(t, findings, id); found.Status != status {
			t.Errorf("%s: status %s, expected %s", id, found.Status, status)
		}
	}
}

func TestDiscoveryConfidenceTreatsUnknownAsLow(t *testing.T) {
	confidence := policies.DiscoveryConfidence{}
	if confidence.Rank("certain") != confidence.Rank("low") || confidence.Name(42) != "low" || confidence.Status("certain") != "inferred" {
		t.Fatal("a confidence outside the vocabulary counts as low")
	}
	if confidence.Cautious("adopt", "complement") != "complement" || confidence.Cautious("improve", "none") != "improve" {
		t.Fatal("improve is more cautious than complement, complement than adopt, adopt than none")
	}
}

func TestDiscoveryCapabilityDeriverRanksCandidates(t *testing.T) {
	declared := []entities.Capability{{ID: "test.unit", Category: "testing", Evidence: true}, {ID: "quality.lint", Category: "quality", Evidence: true}}
	goTest := withCapability(discoveryMatch("go-test", "testing", 5, "go.mod"), "test.unit", "high", 50, "go", "test", "./...")
	makeTest := withCapability(discoveryMatch("make-test", "testing", 9, "Makefile"), "test.unit", "high", 70, "make", "test")
	weakTest := withCapability(discoveryMatch("guess", "testing", 1, "Makefile"), "test.unit", "low", 50, "sh", "test.sh")
	duplicate := withCapability(discoveryMatch("go-test-again", "testing", 7, "go.sum"), "test.unit", "medium", 40, "go", "test", "./...")
	unknown := withCapability(discoveryMatch("e2e", "testing", 2, "playwright.config.ts"), "test.e2e", "high", 50, "npx", "playwright", "test")
	empty := withCapability(discoveryMatch("nothing", "testing", 3, "x"), "quality.lint", "high", 50)

	derivation := policies.DiscoveryCapabilityDeriver{}.Derive([]entities.DiscoveryMatch{goTest, makeTest, weakTest, duplicate, unknown, empty}, declared, nil)
	if !derivation.Changed || len(derivation.Capabilities) != 1 {
		t.Fatalf("one declared capability with a command is derived, got %+v", derivation.Capabilities)
	}
	capability := derivation.Capabilities[0]
	if capability.ID != "test.unit" || capability.Category != "testing" || !capability.Evidence {
		t.Fatalf("the capability takes its category from the plugin registry, got %+v", capability)
	}
	commands := []string{}
	for _, provider := range capability.Providers {
		if provider.Origin != "discovery" || provider.Type != "command" {
			t.Fatalf("a derived provider is a command of origin discovery, got %+v", provider)
		}
		commands = append(commands, strings.Join(provider.Command, " "))
	}
	if strings.Join(commands, " | ") != "make test | go test ./... | sh test.sh" {
		t.Fatalf("priority, then confidence, then document order, without repeated commands, got %v", commands)
	}
	if best, found := capability.Best(); !found || best.Command[0] != "make" {
		t.Fatalf("the kernel resolves the first provider, got %+v", best)
	}
	actions := map[string]string{}
	for _, outcome := range derivation.Outcomes {
		actions[outcome.Capability] = outcome.Action
	}
	if actions["test.unit"] != "derived" || actions["test.e2e"] != "unknown" {
		t.Fatalf("a capability the plugin does not declare is reported and left out, got %v", actions)
	}
}

func TestDiscoveryCapabilityDeriverNeverTouchesWhatAPersonDeclared(t *testing.T) {
	declared := []entities.Capability{{ID: "test.unit", Category: "testing", Evidence: true}, {ID: "build.compile", Category: "build", Evidence: true}, {ID: "quality.lint", Category: "quality"}}
	human := entities.Provider{Type: "command", Origin: "project", Priority: 50, Confidence: "high", Command: []string{"go", "test", "-short", "./..."}}
	stale := entities.Provider{Type: "command", Origin: "discovery", Priority: 90, Confidence: "high", Command: []string{"old", "command"}}
	recorded := []entities.Capability{
		{ID: "test.unit", Category: "test", Evidence: true, Description: "kept text", Providers: []entities.Provider{human, stale}},
		{ID: "build.compile", Category: "build", Evidence: true, Providers: []entities.Provider{stale}},
		{ID: "quality.lint", Category: "quality", Providers: []entities.Provider{stale}},
	}
	goTest := withCapability(discoveryMatch("go-test", "testing", 5, "go.mod"), "test.unit", "high", 99, "go", "test", "./...")
	goBuild := withCapability(discoveryMatch("go-build", "quality", 6, "go.mod"), "build.compile", "high", 50, "go", "build", "./...")

	derivation := policies.DiscoveryCapabilityDeriver{}.Derive([]entities.DiscoveryMatch{goTest, goBuild}, declared, recorded)
	if len(derivation.Capabilities) != 2 {
		t.Fatalf("a capability whose only provider lost its evidence leaves the register, got %+v", derivation.Capabilities)
	}
	unit := derivation.Capabilities[0]
	if len(unit.Providers) != 1 || unit.Providers[0].Origin != "project" || unit.Category != "test" || unit.Description != "kept text" {
		t.Fatalf("the capability a person declared keeps exactly what the person wrote, got %+v", unit)
	}
	build := derivation.Capabilities[1]
	if len(build.Providers) != 1 || strings.Join(build.Providers[0].Command, " ") != "go build ./..." {
		t.Fatalf("a provider of origin discovery is replaced by what is detected now, got %+v", build.Providers)
	}
	actions := map[string]string{}
	for _, outcome := range derivation.Outcomes {
		actions[outcome.Capability] = outcome.Action
	}
	if actions["test.unit"] != "kept" || actions["build.compile"] != "derived" {
		t.Fatalf("outcomes tell what was kept and what was derived, got %v", actions)
	}

	again := policies.DiscoveryCapabilityDeriver{}.Derive([]entities.DiscoveryMatch{goTest, goBuild}, declared, derivation.Capabilities)
	if again.Changed {
		t.Fatal("deriving again from the same findings changes nothing")
	}
}

func TestDiscoveryFingerprintComparesFiles(t *testing.T) {
	fingerprint := policies.DiscoveryFingerprint{}
	recorded := []entities.DiscoveryFileFingerprint{{Path: "go.mod", Digest: "a"}, {Path: "Makefile", Digest: "b"}, {Path: ".github/workflows/ci.yml", Digest: "c"}}
	shuffled := []entities.DiscoveryFileFingerprint{recorded[2], recorded[0], recorded[1]}
	if fingerprint.Digest(recorded) != fingerprint.Digest(shuffled) {
		t.Fatal("the digest does not depend on the order the files were collected in")
	}
	current := []entities.DiscoveryFileFingerprint{{Path: "go.mod", Digest: "a"}, {Path: "Makefile", Digest: "changed"}, {Path: "package.json", Digest: "d"}}
	if fingerprint.Digest(recorded) == fingerprint.Digest(current) {
		t.Fatal("a different set of files has a different digest")
	}
	changes := fingerprint.Changes(recorded, current)
	described := []string{}
	for _, change := range changes {
		described = append(described, change.Path+":"+change.Kind)
	}
	if strings.Join(described, " ") != ".github/workflows/ci.yml:removed Makefile:changed package.json:added" {
		t.Fatalf("changes are sorted by path and name their kind, got %v", described)
	}
	if len(fingerprint.Changes(recorded, shuffled)) != 0 {
		t.Fatal("the same files in another order are not a change")
	}
	detectors := []entities.DiscoveryDetector{
		{ID: "workflow", Order: 2, Matchers: []entities.DiscoveryMatcher{{Kind: "glob", Pattern: ".github/workflows/*.{yml,yaml}"}}},
		{ID: "make-test", Order: 1, Matchers: []entities.DiscoveryMatcher{{Kind: "text-match", Path: "Makefile", Pattern: "^test"}}},
		{ID: "go", Order: 0, Matchers: []entities.DiscoveryMatcher{{Kind: "file", Path: "go.mod"}, {Kind: "executable", Name: "go"}}},
		{ID: "pattern-is-not-a-path", Order: 3, Matchers: []entities.DiscoveryMatcher{{Kind: "text-match", Path: "README.md", Pattern: "Makefile"}}},
	}
	affected := []string{}
	for _, detector := range fingerprint.Affected(detectors, changes) {
		affected = append(affected, detector.ID)
	}
	if strings.Join(affected, " ") != "make-test workflow" {
		t.Fatalf("only the detectors that read a changed file are affected, in document order, got %v", affected)
	}
}

func TestDiscoveryVersionComparesDottedVersions(t *testing.T) {
	cases := []struct {
		version   string
		minimum   string
		satisfied bool
	}{
		{"2.43.0", "2.17", true}, {"2.17", "2.17", true}, {"2.17.0", "2.17", true}, {"2.9.5", "2.17", false}, {"1.9.2", "1.9", true},
		{"8.19", "8.19.1", false}, {"10.0", "9.99", true}, {"1.7.1-rc1", "1.7", true}, {"", "1.0", false}, {"", "", true}, {"0.1", "", true}, {"banana", "1.0", false},
	}
	for _, item := range cases {
		if got := (policies.DiscoveryVersion{}).Satisfies(item.version, item.minimum); got != item.satisfied {
			t.Errorf("%q against the minimum %q: got %v, expected %v", item.version, item.minimum, got, item.satisfied)
		}
	}
}

func TestDiscoveryScopeSelector(t *testing.T) {
	selector := policies.DiscoveryScopeSelector{}
	for name, expected := range map[string]int{"": 3, "all": 3, "machine": 1, "harness": 1, "project": 1} {
		scopes, err := selector.Select(name)
		if err != nil || len(scopes) != expected {
			t.Errorf("scope %q: %d scopes and error %v, expected %d", name, len(scopes), err, expected)
		}
	}
	if _, err := selector.Select("planet"); err == nil {
		t.Fatal("an unknown scope is refused")
	}
	all, _ := selector.Select("all")
	if !selector.Includes(all, entities.DiscoveryScopeProject) || selector.Includes([]entities.DiscoveryScope{entities.DiscoveryScopeMachine}, entities.DiscoveryScopeProject) {
		t.Fatal("a selection knows the scopes it holds")
	}
	if all[0] != entities.DiscoveryScopeMachine || all[2] != entities.DiscoveryScopeProject {
		t.Fatalf("the machine is recognized before the project, got %v", all)
	}
}
