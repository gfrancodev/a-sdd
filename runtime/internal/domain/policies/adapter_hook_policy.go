package policies

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// Canonical events the adapters translate the native events of a harness to.
const (
	AdapterEventToolBefore        = "tool.before"
	AdapterEventToolAfter         = "tool.after"
	AdapterEventSessionStarted    = "session.started"
	AdapterEventSessionStopping   = "session.stopping"
	AdapterEventSessionEnded      = "session.ended"
	AdapterEventPromptSubmitted   = "prompt.submitted"
	AdapterEventContextInject     = "context.inject"
	AdapterEventContextCompacting = "context.compacting"
	AdapterEventSubagentStarted   = "subagent.started"
	AdapterEventSubagentStopped   = "subagent.stopped"
)

const (
	adapterPatchTool         = "apply_patch"
	adapterRefusalReason     = "A-SDD could not judge this action, so it is refused"
	adapterHookFailureReason = "A mandatory A-SDD hook failed"
)

// adapterGuardMarkers are the fragments that mark a native event as a moment the harness
// lets a hook block: before a tool, before a prompt, before stopping, on a permission.
var adapterGuardMarkers = []string{"pre", "before", "stop", "permission", "submit", "guard"}

// adapterReadTools are the tools that only read. Any other tool that names a path is
// judged as a write, which is the stricter reading.
var adapterReadTools = map[string]bool{
	"read": true, "view": true, "grep": true, "glob": true, "ls": true, "list": true,
	"read_file": true, "list_dir": true, "search": true, "notebookread": true,
}

// adapterPatchHeaders are the lines of an apply_patch payload that name a file.
var adapterPatchHeaders = []string{"*** Add File: ", "*** Update File: ", "*** Delete File: ", "*** Move to: "}

var adapterDecisionRank = map[string]int{GuardAllow: 0, GuardAsk: 1, GuardDeny: 2}

// AdapterHookPolicy holds the decisions of the hook translation that need no input or output.
type AdapterHookPolicy struct{}

// LooksLikeGuard reports whether the name of an unmapped native event reads as a moment
// the harness lets a hook block. Such an event fails closed.
func (AdapterHookPolicy) LooksLikeGuard(native string) bool {
	name := strings.ToLower(native)
	for _, marker := range adapterGuardMarkers {
		if strings.Contains(name, marker) {
			return true
		}
	}
	return false
}

// Access returns the access a tool needs on the paths it names.
func (AdapterHookPolicy) Access(tool string) string {
	if adapterReadTools[strings.ToLower(tool)] {
		return AccessRead
	}
	return AccessWrite
}

// CarriesPatch reports whether the command of the tool is a patch and not a shell command.
func (AdapterHookPolicy) CarriesPatch(tool string) bool {
	return strings.ToLower(tool) == adapterPatchTool
}

// PatchPaths returns the files a patch adds, updates, deletes or moves to.
func (AdapterHookPolicy) PatchPaths(patch string) []string {
	paths := []string{}
	for _, line := range strings.Split(patch, "\n") {
		for _, header := range adapterPatchHeaders {
			if path, found := strings.CutPrefix(strings.TrimSpace(line), strings.TrimSpace(header)); found {
				paths = append(paths, strings.TrimSpace(path))
			}
		}
	}
	return paths
}

// Verdict turns the decision of a guard into a verdict.
func (AdapterHookPolicy) Verdict(decision GuardDecision) entities.AdapterHookVerdict {
	reason := decision.Reason
	if decision.Guard != "" && reason != "" {
		reason = decision.Guard + ": " + reason
	}
	return entities.AdapterHookVerdict{Decision: decision.Decision, Reason: reason}
}

// Stricter returns the stricter of two verdicts. The current one wins a tie.
func (AdapterHookPolicy) Stricter(current entities.AdapterHookVerdict, candidate entities.AdapterHookVerdict) entities.AdapterHookVerdict {
	if adapterDecisionRank[candidate.Decision] > adapterDecisionRank[current.Decision] {
		candidate.Context = current.Context
		return candidate
	}
	return current
}

// Allowed is the verdict of an event nothing objects to.
func (AdapterHookPolicy) Allowed() entities.AdapterHookVerdict {
	return entities.AdapterHookVerdict{Decision: GuardAllow}
}

// Refusal is the verdict of a blocking event that could not be judged. The cause is the
// identifier of the failure, never the payload.
func (AdapterHookPolicy) Refusal(cause string) entities.AdapterHookVerdict {
	return entities.AdapterHookVerdict{Decision: GuardDeny, Reason: adapterRefusalReason + " (" + cause + ")."}
}

// HookFailure is the verdict of a blocking event whose mandatory hook failed.
func (AdapterHookPolicy) HookFailure(hook string) entities.AdapterHookVerdict {
	return entities.AdapterHookVerdict{Decision: GuardDeny, Reason: adapterHookFailureReason + " (" + hook + ")."}
}

// Orientation writes what an agent needs to know when a session starts, as plain facts.
func (AdapterHookPolicy) Orientation(orientation entities.AdapterOrientation) string {
	lines := []string{"A-SDD governs the work in this project. Project root: " + orientation.ProjectRoot + "."}
	lines = append(lines, adapterProjectLines(orientation)...)
	lines = append(lines, "The next step of the protocol is: "+orientation.Next+".")
	lines = append(lines, "The a-sdd skill routes every request. The asdd command line holds the state, the gates and the evidence: asdd status shows where the work stands.")
	return strings.Join(lines, "\n")
}

func adapterProjectLines(orientation entities.AdapterOrientation) []string {
	if !orientation.Initialized {
		return []string{"The project is not initialized for A-SDD yet."}
	}
	if orientation.Demand == "" {
		return []string{"The project is initialized and no demand is active."}
	}
	return []string{fmt.Sprintf("The active demand is %s, in state %s, phase %s, with %d open tasks.", orientation.Demand, orientation.State, orientation.Phase, orientation.OpenTasks)}
}
