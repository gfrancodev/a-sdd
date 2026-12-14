package controls

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/workspace"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	WorkspacePayloadUpdate      = "update"
	WorkspacePayloadMessage     = "message"
	WorkspacePayloadMessageFile = "message-file"
	WorkspacePayloadTitle       = "title"
	WorkspacePayloadBranch      = "branch"
	WorkspacePayloadBase        = "base"
	WorkspacePayloadReferences  = "refs"
	WorkspacePayloadTarget      = "target"
	WorkspacePayloadDryRun      = "dry-run"
	WorkspacePayloadAuthority   = "authority"

	workspacePayloadTrue      = "true"
	workspaceBranchReference  = "refs/heads/"
	workspaceShortRevision    = 8
	workspaceReferenceFields  = 4
	workspaceRemoteReference  = 2
	workspaceMergeSubject     = "merge"
	workspaceDetachedLabel    = "detached"
	workspaceUnregistered     = "unregistered"
	workspaceMainLabel        = "main working tree"
	workspaceDryRunPrefix     = "would be "
	workspaceRemovalAdjective = "removed"
)

// Workspace builds the builtins and the probes of the workspace context: branches,
// worktrees, commits, safe cleanup and the remote facts of a delivery.
type Workspace struct {
	worktrees    *workspace.Worktrees
	synchronizer *workspace.Synchronizer
	cleaner      *workspace.Cleaner
	committer    *workspace.Committer
	observer     *workspace.DeliveryObserver
	register     *workspace.ResourceRegister
	checks       *workspace.SafetyChecks
	locator      *workspace.Locator
	reader       interfaces.WorkingCopyReader
	files        interfaces.HookFiles
	gates        *services.GateService
	store        interfaces.StateStore
	commits      policies.WorkspaceCommitRules
}

// WorkspaceDependencies are what the workspace controls call.
type WorkspaceDependencies struct {
	Worktrees    *workspace.Worktrees
	Synchronizer *workspace.Synchronizer
	Cleaner      *workspace.Cleaner
	Committer    *workspace.Committer
	Observer     *workspace.DeliveryObserver
	Register     *workspace.ResourceRegister
	Checks       *workspace.SafetyChecks
	Locator      *workspace.Locator
	Reader       interfaces.WorkingCopyReader
	Files        interfaces.HookFiles
	Gates        *services.GateService
	Store        interfaces.StateStore
}

// NewWorkspace creates the workspace controls.
func NewWorkspace(dependencies WorkspaceDependencies) *Workspace {
	return &Workspace{
		worktrees: dependencies.Worktrees, synchronizer: dependencies.Synchronizer, cleaner: dependencies.Cleaner, committer: dependencies.Committer,
		observer: dependencies.Observer, register: dependencies.Register, checks: dependencies.Checks, locator: dependencies.Locator,
		reader: dependencies.Reader, files: dependencies.Files, gates: dependencies.Gates, store: dependencies.Store,
	}
}

// Builtins returns the builtin providers of the workspace context by reference.
func (w *Workspace) Builtins() map[string]interfaces.Builtin {
	return map[string]interfaces.Builtin{
		"git.branch.synchronize":   w.synchronizeBranches,
		"git.commit-message-check": w.checkCommitMessage,
		"git.worktree.create":      w.createWorktree,
		"git.worktree.discover":    w.discoverWorktrees,
		"git.worktree.cleanup":     w.cleanupWorktrees,
		"guard.merge-authorized":   w.guardMergeAuthorized,
		"guard.protected-branch":   w.guardProtectedBranch,
		"guard.safe-cleanup":       w.guardSafeCleanup,
		"task.commit":              w.commitTask,
	}
}

func (w *Workspace) synchronizeBranches(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	report, err := w.synchronizer.Synchronize(ctx, workspace.SynchronizationRequest{Demand: input.Demand, Update: input.Payload[WorkspacePayloadUpdate] == workspacePayloadTrue, Governance: input.Governance})
	if err != nil {
		return workspaceFailed(err.Error()), nil
	}
	lines := []string{"the repository has no remote: nothing was fetched"}
	if report.Remote != "" {
		lines = []string{"fetched " + report.Remote + " and pruned stale references"}
	}
	if report.Remote != "" && !report.Fetched {
		lines = []string{"the remote " + report.Remote + " could not be fetched: branches are compared with the last known state"}
	}
	counts := map[string]int{}
	for _, branch := range report.Branches {
		counts[branch.Action]++
		lines = append(lines, branch.Branch+" "+branch.Action+": "+branch.Detail)
	}
	result := interfaces.BuiltinResult{Status: entities.OutcomePassed, Summary: workspaceCounts(len(report.Branches), "branches", counts), Output: strings.Join(lines, "\n")}
	if report.Conflicted() {
		result.Status = entities.OutcomeFailed
		result.Summary = "a conflict stopped the synchronization and nothing was changed: " + result.Summary
	}
	return result, nil
}

func (w *Workspace) checkCommitMessage(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	message := input.Payload[WorkspacePayloadMessage]
	if file := input.Payload[WorkspacePayloadMessageFile]; message == "" && file != "" {
		content, found, err := w.files.Read(ctx, file)
		if err != nil || !found {
			return workspaceFailed("the message file " + file + " could not be read"), nil
		}
		message = content
	}
	if strings.TrimSpace(message) == "" {
		return workspaceFailed("no commit message was given: pass message or message-file in the payload"), nil
	}
	convention, _ := input.Governance.Value(workspace.PolicyCommitConvention)
	violations := w.commits.Violations(message, convention, input.Governance.Is(workspace.PolicyHarnessCoAuthor, workspacePayloadTrue))
	if len(violations) > 0 {
		return interfaces.BuiltinResult{Status: entities.OutcomeFailed, Summary: violations[0], Output: strings.Join(violations, "\n")}, nil
	}
	return interfaces.BuiltinResult{Status: entities.OutcomePassed, Summary: "the message follows the convention " + convention}, nil
}

func (w *Workspace) createWorktree(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	provision, err := w.worktrees.Create(ctx, workspace.WorktreeRequest{Demand: input.Demand, Task: input.Task, Branch: input.Payload[WorkspacePayloadBranch], Base: input.Payload[WorkspacePayloadBase], Governance: input.Governance})
	if err != nil {
		return workspaceFailed(err.Error()), nil
	}
	if provision.Refusal != "" {
		return workspaceFailed(provision.Refusal), nil
	}
	lines := append([]string{"path " + provision.Path, "branch " + provision.Branch, "base " + provision.Base, "resource " + provision.Resource.ID + " " + provision.Resource.State}, provision.Notes...)
	summary := "created the worktree " + provision.Resource.Location + " on " + provision.Branch + " from " + provision.Base
	if provision.Reused {
		summary = "the demand already has the worktree " + provision.Resource.Location + " on " + provision.Branch + ": reused"
	}
	return interfaces.BuiltinResult{Status: entities.OutcomePassed, Summary: summary, Output: strings.Join(lines, "\n")}, nil
}

func (w *Workspace) discoverWorktrees(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	discovered, err := w.worktrees.Discover(ctx, input.Governance)
	if err != nil {
		return workspaceFailed(err.Error()), nil
	}
	lines := []string{}
	registered := 0
	for _, entry := range discovered {
		if entry.Registered {
			registered++
		}
		lines = append(lines, WorkspaceWorktreeLine(entry))
	}
	return interfaces.BuiltinResult{Status: entities.OutcomePassed, Summary: fmt.Sprintf("%d working trees, %d registered by the runtime", len(discovered), registered), Output: strings.Join(lines, "\n")}, nil
}

// cleanupWorktrees removes resources through the safe cleanup gate. A target the runtime does
// not own is an error of the caller; every other refusal is a failed result with its reason.
func (w *Workspace) cleanupWorktrees(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	request := workspace.CleanupRequest{
		Demand: input.Demand, Target: input.Payload[WorkspacePayloadTarget], DryRun: input.Payload[WorkspacePayloadDryRun] == workspacePayloadTrue,
		OwnerAsked: input.Payload[WorkspacePayloadAuthority] == services.ActorUser, Governance: input.Governance,
	}
	report, err := w.cleaner.Clean(ctx, request)
	if err != nil {
		return interfaces.BuiltinResult{}, err
	}
	if report.Refusal != "" {
		return workspaceFailed(report.Refusal), nil
	}
	counts := map[string]int{}
	lines := []string{}
	kept := 0
	for _, verdict := range report.Verdicts {
		outcome := workspaceOutcomeLabel(verdict.Outcome, report.DryRun)
		counts[outcome]++
		if verdict.Outcome == entities.CleanupKeep {
			kept++
		}
		lines = append(lines, strings.TrimSuffix(verdict.Resource.ID+" "+verdict.Resource.Kind+" "+verdict.Resource.Location+" "+outcome+": "+verdict.Reason, ": "))
	}
	result := interfaces.BuiltinResult{Status: entities.OutcomePassed, Summary: workspaceCounts(len(report.Verdicts), "resources", counts), Output: strings.Join(lines, "\n")}
	refusedTarget := request.Target != "" && !report.DryRun && report.Removed() == 0
	if kept > 0 || refusedTarget {
		result.Status = entities.OutcomeFailed
	}
	if refusedTarget && len(report.Verdicts) > 0 {
		result.Summary = report.Verdicts[0].Resource.ID + " was not removed: " + report.Verdicts[0].Reason
	}
	return result, nil
}

// guardMergeAuthorized allows a merge only with passing checks, the required approvals and
// the authority to merge: governance lets the agent merge, or the owner attested the merge.
func (w *Workspace) guardMergeAuthorized(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	observation, err := w.observer.Observe(ctx, input.Demand, input.Governance)
	if err != nil {
		return workspaceFailed(err.Error()), nil
	}
	requirements := w.observer.Requirements(input.Governance)
	lines, refusals := []string{}, []string{}
	checked, checksDetail := w.observer.ChecksPassed(observation, requirements)
	approved, reviewDetail := w.observer.ReviewApproved(observation, requirements)
	authorized, authorityDetail, err := w.mergeAuthority(ctx, input)
	if err != nil {
		return interfaces.BuiltinResult{}, err
	}
	for _, fact := range []struct {
		name   string
		holds  bool
		detail string
	}{{"checks", checked, checksDetail}, {"review", approved, reviewDetail}, {"authority", authorized, authorityDetail}} {
		lines = append(lines, fact.name+": "+fact.detail)
		if !fact.holds {
			refusals = append(refusals, fact.detail)
		}
	}
	if len(refusals) > 0 {
		return interfaces.BuiltinResult{Status: entities.OutcomeFailed, Summary: "the merge is not authorized: " + strings.Join(refusals, "; "), Output: strings.Join(lines, "\n")}, nil
	}
	return interfaces.BuiltinResult{Status: entities.OutcomePassed, Summary: "checks, review and authority allow the merge", Output: strings.Join(lines, "\n")}, nil
}

func (w *Workspace) mergeAuthority(ctx context.Context, input interfaces.BuiltinInput) (bool, string, error) {
	if input.Governance.Is(workspace.PolicyMergeAllowed, workspacePayloadTrue) {
		return true, "governance lets the agent merge", nil
	}
	records, err := w.store.Evidence(ctx, entities.EvidenceQuery{Demand: input.Demand, Type: entities.EvidenceAttestation, Subject: workspaceMergeSubject})
	if err != nil {
		return false, "", err
	}
	for _, record := range records {
		if record.Status == entities.OutcomePassed && record.Authority == services.ActorUser {
			return true, "the owner authorized the merge in " + record.ID, nil
		}
	}
	return false, "governance reserves the merge to the owner and no attestation of the owner exists for the subject merge", nil
}

// guardProtectedBranch refuses a push to a protected branch. It reads the branch from the
// payload, from the references a push hook hands over, or from the working tree of the demand.
func (w *Workspace) guardProtectedBranch(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	branches := workspacePushedBranches(input.Payload)
	if len(branches) == 0 {
		demand, _ := w.locator.Demand(ctx, input.Demand)
		status, err := w.reader.Status(ctx, w.locator.Directory(demand))
		if err != nil {
			return workspaceFailed("the branch could not be read: " + err.Error()), nil
		}
		if status.Detached || status.Branch == "" {
			return workspaceFailed("the working tree is on a detached revision: there is no branch to push"), nil
		}
		branches = []string{status.Branch}
	}
	for _, branch := range branches {
		if w.locator.Protected(branch, input.Governance) {
			return workspaceFailed("the branch " + branch + " is protected: it never receives a direct push from the agent. Deliver from the branch of the demand"), nil
		}
	}
	return interfaces.BuiltinResult{Status: entities.OutcomePassed, Summary: "not protected: " + listed(branches)}, nil
}

func (w *Workspace) guardSafeCleanup(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	gate, err := w.gates.Evaluate(ctx, workspace.GateSafeCleanup, entities.ScopeContext{DemandID: input.Demand})
	if err != nil {
		return interfaces.BuiltinResult{}, err
	}
	lines := []string{}
	for _, check := range gate.Checks {
		lines = append(lines, check.Check.ID+" "+check.Status+": "+check.Message)
	}
	if !gate.Passed() {
		failed := gate.Failures()
		return interfaces.BuiltinResult{Status: entities.OutcomeFailed, Summary: "the safe cleanup gate refused: " + failed[0].Check.ID + ": " + failed[0].Message, Output: strings.Join(lines, "\n")}, nil
	}
	return interfaces.BuiltinResult{Status: entities.OutcomePassed, Summary: "the safe cleanup gate passed", Output: strings.Join(lines, "\n")}, nil
}

func (w *Workspace) commitTask(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	outcome, err := w.committer.Commit(ctx, workspace.CommitRequest{Demand: input.Demand, Task: input.Task, Message: input.Payload[WorkspacePayloadMessage], Title: input.Payload[WorkspacePayloadTitle], Governance: input.Governance})
	if err != nil {
		return workspaceFailed(err.Error()), nil
	}
	lines := []string{}
	for _, file := range outcome.Files {
		lines = append(lines, "in scope "+file)
	}
	for _, file := range outcome.LeftOut {
		lines = append(lines, "left uncommitted, outside the write scope "+file)
	}
	lines = append(lines, strings.TrimSpace(outcome.Output))
	result := interfaces.BuiltinResult{Status: entities.OutcomePassed, Output: strings.TrimSpace(strings.Join(lines, "\n"))}
	if outcome.Refusal != "" {
		result.Status, result.Summary = entities.OutcomeFailed, outcome.Refusal
		return result, nil
	}
	if !outcome.Committed {
		result.Summary = "nothing to commit inside the write scope"
		return result, nil
	}
	result.Summary = fmt.Sprintf("committed %s on %s: %d files", outcome.Revision[:min(len(outcome.Revision), workspaceShortRevision)], outcome.Branch, len(outcome.Files))
	return result, nil
}

// WorkspaceWorktreeLine describes one working tree in one line: path, branch, owner and what
// deserves attention.
func WorkspaceWorktreeLine(entry entities.WorkspaceWorktree) string {
	branch := entry.Worktree.Branch
	if branch == "" {
		branch = workspaceDetachedLabel
	}
	owner := workspaceUnregistered
	if entry.Registered {
		owner = entry.Resource.ID + " " + entry.Resource.Owner() + " " + entry.Resource.State
	}
	if entry.Worktree.Main {
		owner = workspaceMainLabel
	}
	marks := []string{}
	if entry.Dirty {
		marks = append(marks, fmt.Sprintf("%d uncommitted files", entry.ChangedFiles))
	}
	if entry.Worktree.Locked {
		marks = append(marks, "locked")
	}
	if entry.Worktree.Prunable {
		marks = append(marks, "directory missing")
	}
	if entry.Stale {
		marks = append(marks, "stale")
	}
	return strings.TrimSpace(entry.Worktree.Path + " " + branch + " [" + owner + "] " + strings.Join(marks, ", "))
}

func workspaceFailed(summary string) interfaces.BuiltinResult {
	return interfaces.BuiltinResult{Status: entities.OutcomeFailed, Summary: summary}
}

// workspaceCounts writes a summary such as "3 branches: 1 fast-forwarded, 2 current".
func workspaceCounts(total int, noun string, counts map[string]int) string {
	parts := []string{}
	for _, label := range workspaceSortedKeys(counts) {
		parts = append(parts, fmt.Sprintf("%d %s", counts[label], label))
	}
	if len(parts) == 0 {
		return fmt.Sprintf("%d %s", total, noun)
	}
	return fmt.Sprintf("%d %s: %s", total, noun, strings.Join(parts, ", "))
}

func workspaceSortedKeys(counts map[string]int) []string {
	keys := []string{}
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func workspaceOutcomeLabel(outcome string, dryRun bool) string {
	if dryRun && outcome == entities.CleanupRemove {
		return workspaceDryRunPrefix + workspaceRemovalAdjective
	}
	if dryRun && outcome == entities.CleanupPreserve {
		return workspaceDryRunPrefix + entities.CleanupPreserve
	}
	return outcome
}

// workspacePushedBranches returns the branches a push would update on the remote.
func workspacePushedBranches(payload map[string]string) []string {
	if branch := strings.TrimSpace(payload[WorkspacePayloadBranch]); branch != "" {
		return []string{branch}
	}
	branches := []string{}
	for _, line := range strings.Split(payload[WorkspacePayloadReferences], "\n") {
		fields := strings.Fields(line)
		if len(fields) != workspaceReferenceFields {
			continue
		}
		if branch, isBranch := strings.CutPrefix(fields[workspaceRemoteReference], workspaceBranchReference); isBranch {
			branches = append(branches, branch)
		}
	}
	return branches
}
