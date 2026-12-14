package policies_test

import (
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

func syntheticGuards() []entities.Guard {
	return []entities.Guard{
		{ID: "force-push", Target: policies.GuardTargetCommand, Pattern: `\bgit\s+push\b.*--force`, Decision: policies.GuardDeny, UnlessPolicy: "git.force-push.allowed", Equals: "true", Reason: "history is shared"},
		{ID: "any-push", Target: policies.GuardTargetCommand, Pattern: `\bgit\s+push\b`, Decision: policies.GuardAsk, Reason: "publishing needs the owner"},
		{ID: "second-ask", Target: policies.GuardTargetCommand, Pattern: `\bpush\b`, Decision: policies.GuardAsk, Reason: "same rank, later guard"},
		{ID: "broken", Target: policies.GuardTargetCommand, Pattern: `rm (`, Decision: policies.GuardDeny, Reason: "the expression does not compile"},
		{ID: "environment-file", Target: policies.GuardTargetPath, Pattern: "**/.env", Decision: policies.GuardDeny, Reason: "secrets"},
		{ID: "state", Target: policies.GuardTargetWritePath, Pattern: "**/.sdd/{state,evidence}/**", Decision: policies.GuardDeny, Reason: "the runtime owns it"},
		{ID: "keys", Target: policies.GuardTargetReadPath, Pattern: "**/*.pem", Decision: policies.GuardAsk, Reason: "key material"},
	}
}

func governanceWith(policy string, value string) entities.EffectiveGovernance {
	return entities.EffectiveGovernance{Policies: map[string]entities.EffectivePolicy{policy: {Value: value}}}
}

func TestGuardEvaluatorCommand(t *testing.T) {
	evaluator := policies.NewGuardEvaluator(syntheticGuards())
	cases := []struct {
		name       string
		command    string
		governance entities.EffectiveGovernance
		decision   string
		guard      string
	}{
		{"a harmless command is allowed", "go test ./...", entities.EffectiveGovernance{}, policies.GuardAllow, ""},
		{"the empty command is allowed", "", entities.EffectiveGovernance{}, policies.GuardAllow, ""},
		{"deny wins over ask", "git push --force origin main", entities.EffectiveGovernance{}, policies.GuardDeny, "force-push"},
		{"the first guard of the same rank is reported", "git push origin main", entities.EffectiveGovernance{}, policies.GuardAsk, "any-push"},
		{"a waived guard leaves the weaker one in force", "git push --force origin main", governanceWith("git.force-push.allowed", "true"), policies.GuardAsk, "any-push"},
		{"a waiver needs the exact value", "git push --force origin main", governanceWith("git.force-push.allowed", "false"), policies.GuardDeny, "force-push"},
		{"a word boundary keeps a look alike out", "legit pusher --force", entities.EffectiveGovernance{}, policies.GuardAllow, ""},
		{"the command is matched anywhere in a pipeline", "cd repo && git   push --force", entities.EffectiveGovernance{}, policies.GuardDeny, "force-push"},
		{"a guard with a broken expression matches nothing", "rm (", entities.EffectiveGovernance{}, policies.GuardAllow, ""},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			decision := evaluator.Command(item.command, item.governance)
			if decision.Decision != item.decision || decision.Guard != item.guard {
				t.Fatalf("got %s by %q, expected %s by %q", decision.Decision, decision.Guard, item.decision, item.guard)
			}
			if (decision.Decision == policies.GuardAllow) != (decision.Reason == "") {
				t.Fatalf("only a guard that fired carries a reason, got %+v", decision)
			}
		})
	}
}

func TestGuardEvaluatorPath(t *testing.T) {
	evaluator := policies.NewGuardEvaluator(syntheticGuards())
	none := entities.EffectiveGovernance{}
	cases := []struct {
		name     string
		path     string
		access   string
		decision string
		guard    string
	}{
		{"a path guard applies to reads", ".env", policies.AccessRead, policies.GuardDeny, "environment-file"},
		{"a path guard applies to writes", ".env", policies.AccessWrite, policies.GuardDeny, "environment-file"},
		{"a nested file matches the any depth pattern", "services/api/.env", policies.AccessRead, policies.GuardDeny, "environment-file"},
		{"an absolute path matches the any depth pattern", "/home/someone/project/.env", policies.AccessRead, policies.GuardDeny, "environment-file"},
		{"a longer name does not match", ".environment", policies.AccessRead, policies.GuardAllow, ""},
		{"a file inside a directory of that name does not match", ".env/readme", policies.AccessRead, policies.GuardAllow, ""},
		{"a write guard ignores reads", ".sdd/state/asdd.db", policies.AccessRead, policies.GuardAllow, ""},
		{"a write guard denies writes", ".sdd/state/asdd.db", policies.AccessWrite, policies.GuardDeny, "state"},
		{"a brace alternative matches", ".sdd/evidence/run.log", policies.AccessWrite, policies.GuardDeny, "state"},
		{"another directory of the runtime is free", ".sdd/demands/DEMAND-001/demand.xml", policies.AccessWrite, policies.GuardAllow, ""},
		{"a read guard ignores writes", "certificates/server.pem", policies.AccessWrite, policies.GuardAllow, ""},
		{"a read guard asks on reads", "certificates/server.pem", policies.AccessRead, policies.GuardAsk, "keys"},
		{"an ordinary source file is allowed", "src/main.go", policies.AccessWrite, policies.GuardAllow, ""},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			decision := evaluator.Path(item.path, item.access, none)
			if decision.Decision != item.decision || decision.Guard != item.guard {
				t.Fatalf("got %s by %q, expected %s by %q", decision.Decision, decision.Guard, item.decision, item.guard)
			}
		})
	}
}

// An access the evaluator does not know must not make every protected path free: the guard
// is the last barrier before a tool touches a secret.
func TestGuardEvaluatorUnknownAccessFailsClosed(t *testing.T) {
	evaluator := policies.NewGuardEvaluator(syntheticGuards())
	for _, access := range []string{"", "delete", "READ", "read-write", "append"} {
		t.Run("access "+access, func(t *testing.T) {
			if decision := evaluator.Path(".env", access, entities.EffectiveGovernance{}); decision.Decision != policies.GuardDeny {
				t.Fatalf("the environment file is %s for access %q", decision.Decision, access)
			}
			if decision := evaluator.Path(".sdd/state/asdd.db", access, entities.EffectiveGovernance{}); decision.Decision != policies.GuardDeny {
				t.Fatalf("the state store is %s for access %q", decision.Decision, access)
			}
		})
	}
}

func TestGuardEvaluatorWithoutGuards(t *testing.T) {
	evaluator := policies.NewGuardEvaluator(nil)
	if decision := evaluator.Command("git push --force", entities.EffectiveGovernance{}); decision.Decision != policies.GuardAllow {
		t.Fatalf("no guard, no refusal: got %s", decision.Decision)
	}
	if decision := evaluator.Path(".env", policies.AccessWrite, entities.EffectiveGovernance{}); decision.Decision != policies.GuardAllow {
		t.Fatalf("no guard, no refusal: got %s", decision.Decision)
	}
}

func TestGuardEvaluatorIgnoresUnknownDecisionRank(t *testing.T) {
	guards := []entities.Guard{
		{ID: "typo", Target: policies.GuardTargetCommand, Pattern: "danger", Decision: "forbid", Reason: "a decision the evaluator does not know"},
		{ID: "ask", Target: policies.GuardTargetCommand, Pattern: "danger", Decision: policies.GuardAsk, Reason: "ask"},
	}
	decision := policies.NewGuardEvaluator(guards).Command("danger", entities.EffectiveGovernance{})
	if decision.Decision != policies.GuardAsk {
		t.Fatalf("the known guard must still fire, got %+v", decision)
	}
}
