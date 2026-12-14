package policies

import (
	"regexp"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/utilities"
)

const (
	GuardAllow = "allow"
	GuardAsk   = "ask"
	GuardDeny  = "deny"

	GuardTargetCommand   = "command"
	GuardTargetPath      = "path"
	GuardTargetReadPath  = "read-path"
	GuardTargetWritePath = "write-path"

	AccessRead  = "read"
	AccessWrite = "write"
)

// GuardDecision is the verdict of the guards for one action.
type GuardDecision struct {
	Decision string
	Guard    string
	Reason   string
}

// GuardEvaluator evaluates commands and paths against the permission guards.
type GuardEvaluator struct {
	guards []entities.Guard
	glob   utilities.Glob
}

// pathTargets tells which guard targets apply to each kind of access.
var pathTargets = map[string][]string{
	AccessRead:  {GuardTargetPath, GuardTargetReadPath},
	AccessWrite: {GuardTargetPath, GuardTargetWritePath},
}

// decisionRank orders decisions so that the most restrictive wins.
var decisionRank = map[string]int{GuardAllow: 0, GuardAsk: 1, GuardDeny: 2}

// NewGuardEvaluator creates an evaluator over the guards of every policy.
func NewGuardEvaluator(guards []entities.Guard) GuardEvaluator {
	return GuardEvaluator{guards: guards}
}

// Command evaluates a command line.
func (e GuardEvaluator) Command(command string, governance entities.EffectiveGovernance) GuardDecision {
	decision := GuardDecision{Decision: GuardAllow}
	for _, guard := range e.guards {
		if guard.Target != GuardTargetCommand || e.waived(guard, governance) {
			continue
		}
		expression, err := regexp.Compile(guard.Pattern)
		if err != nil || !expression.MatchString(command) {
			continue
		}
		decision = stricter(decision, guard)
	}
	return decision
}

// Path evaluates the access to a path, relative to the project root with forward slashes.
func (e GuardEvaluator) Path(path string, access string, governance entities.EffectiveGovernance) GuardDecision {
	decision := GuardDecision{Decision: GuardAllow}
	targets, known := pathTargets[access]
	if !known {
		// An access the runtime does not know is judged by every path guard: it fails closed.
		targets = []string{GuardTargetPath, GuardTargetReadPath, GuardTargetWritePath}
	}
	for _, guard := range e.guards {
		if !containsTarget(targets, guard.Target) || e.waived(guard, governance) {
			continue
		}
		if !e.glob.Matches(guard.Pattern, path) && !e.glob.Matches(guard.Pattern, "root/"+path) {
			continue
		}
		decision = stricter(decision, guard)
	}
	return decision
}

func (GuardEvaluator) waived(guard entities.Guard, governance entities.EffectiveGovernance) bool {
	return guard.UnlessPolicy != "" && governance.Is(guard.UnlessPolicy, guard.Equals)
}

func stricter(current GuardDecision, guard entities.Guard) GuardDecision {
	if decisionRank[guard.Decision] <= decisionRank[current.Decision] {
		return current
	}
	return GuardDecision{Decision: guard.Decision, Guard: guard.ID, Reason: guard.Reason}
}

func containsTarget(targets []string, wanted string) bool {
	for _, target := range targets {
		if target == wanted {
			return true
		}
	}
	return false
}
