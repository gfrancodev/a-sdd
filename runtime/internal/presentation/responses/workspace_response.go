package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/workspace"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	workspaceDetachedLabel = "detached"
	workspaceNoneLabel     = "none"
	workspaceMainLabel     = "main working tree"
	workspaceForeignLabel  = "unregistered"
	workspaceShortLength   = 8
)

// workspaceDryRunOutcomes say what a dry run of the cleanup would do with a resource.
var workspaceDryRunOutcomes = map[string]string{
	entities.CleanupRemove:   "would be removed",
	entities.CleanupPreserve: "would be preserved",
	entities.CleanupKeep:     "would be kept",
}

// WorkspaceResourceResponse is one temporary resource of the register.
type WorkspaceResourceResponse struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	State      string `json:"state"`
	Origin     string `json:"origin"`
	Owner      string `json:"owner"`
	Demand     string `json:"demand,omitempty"`
	Task       string `json:"task,omitempty"`
	Location   string `json:"location"`
	Branch     string `json:"branch,omitempty"`
	BaseBranch string `json:"base_branch,omitempty"`
	ProcessID  int    `json:"process_id,omitempty"`
	Reason     string `json:"reason,omitempty"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

// Lines renders the resource in one line.
func (r WorkspaceResourceResponse) Lines() []string {
	line := fmt.Sprintf("%s %s %s [%s, %s, owner %s]", r.ID, r.Kind, r.Location, r.State, r.Origin, r.Owner)
	if r.Branch != "" {
		line += " branch " + r.Branch
	}
	if r.Reason != "" {
		line += ": " + r.Reason
	}
	return []string{line}
}

// WorkspaceResourceListResponse lists resources of the register.
type WorkspaceResourceListResponse struct {
	Resources []WorkspaceResourceResponse `json:"resources"`
}

// Lines renders one resource per line.
func (r WorkspaceResourceListResponse) Lines() []string {
	if len(r.Resources) == 0 {
		return []string{"no registered resources"}
	}
	lines := []string{}
	for _, resource := range r.Resources {
		lines = append(lines, resource.Lines()...)
	}
	return lines
}

// WorkspaceWorktreeResponse is one working tree joined with the register.
type WorkspaceWorktreeResponse struct {
	Path         string `json:"path"`
	Branch       string `json:"branch"`
	Head         string `json:"head"`
	Main         bool   `json:"main"`
	Registered   bool   `json:"registered"`
	Resource     string `json:"resource,omitempty"`
	Owner        string `json:"owner,omitempty"`
	State        string `json:"state,omitempty"`
	Dirty        bool   `json:"dirty"`
	ChangedFiles int    `json:"changed_files"`
	Locked       bool   `json:"locked"`
	Prunable     bool   `json:"prunable"`
	Stale        bool   `json:"stale"`
}

// Lines renders the working tree in one line with what deserves attention.
func (r WorkspaceWorktreeResponse) Lines() []string {
	owner := workspaceForeignLabel
	if r.Registered {
		owner = r.Resource + " " + r.Owner + " " + r.State
	}
	if r.Main {
		owner = workspaceMainLabel
	}
	marks := []string{}
	if r.Dirty {
		marks = append(marks, fmt.Sprintf("%d uncommitted files", r.ChangedFiles))
	}
	if r.Locked {
		marks = append(marks, "locked")
	}
	if r.Prunable {
		marks = append(marks, "directory missing")
	}
	if r.Stale {
		marks = append(marks, "stale")
	}
	return []string{strings.TrimSpace(r.Path + " " + r.Branch + " [" + owner + "] " + strings.Join(marks, ", "))}
}

// WorkspaceWorktreeListResponse lists the working trees of the repository.
type WorkspaceWorktreeListResponse struct {
	Worktrees []WorkspaceWorktreeResponse `json:"worktrees"`
}

// Lines renders one working tree per line.
func (r WorkspaceWorktreeListResponse) Lines() []string {
	lines := []string{}
	for _, worktree := range r.Worktrees {
		lines = append(lines, worktree.Lines()...)
	}
	return lines
}

// WorkspaceStatusResponse is the state of the repository and of the register.
type WorkspaceStatusResponse struct {
	Repository bool                           `json:"repository"`
	Root       string                         `json:"root"`
	Branch     string                         `json:"branch"`
	Head       string                         `json:"head"`
	Upstream   string                         `json:"upstream"`
	Ahead      int                            `json:"ahead"`
	Behind     int                            `json:"behind"`
	Dirty      bool                           `json:"dirty"`
	Changed    []string                       `json:"changed"`
	Remote     string                         `json:"remote"`
	Worktrees  []WorkspaceWorktreeResponse    `json:"worktrees"`
	Branches   []WorkspaceLocalBranchResponse `json:"branches"`
	Resources  []WorkspaceResourceResponse    `json:"open_resources"`
	Missing    []WorkspaceResourceResponse    `json:"missing_resources"`
}

// WorkspaceLocalBranchResponse is one local branch with the remote branch it follows.
type WorkspaceLocalBranchResponse struct {
	Name         string `json:"name"`
	Head         string `json:"head"`
	Upstream     string `json:"upstream"`
	Ahead        int    `json:"ahead"`
	Behind       int    `json:"behind"`
	UpstreamGone bool   `json:"upstream_gone"`
	Worktree     string `json:"worktree,omitempty"`
}

// Lines renders the branch as text.
func (r WorkspaceLocalBranchResponse) Lines() []string {
	if r.UpstreamGone {
		return []string{fmt.Sprintf("%s at %s, upstream %s is gone", r.Name, workspaceShort(r.Head), r.Upstream)}
	}
	if r.Upstream == "" {
		return []string{fmt.Sprintf("%s at %s, not published", r.Name, workspaceShort(r.Head))}
	}
	return []string{fmt.Sprintf("%s at %s, upstream %s, %d ahead, %d behind", r.Name, workspaceShort(r.Head), workspaceOr(r.Upstream), r.Ahead, r.Behind)}
}

// Lines renders the status as text.
func (r WorkspaceStatusResponse) Lines() []string {
	if !r.Repository {
		return []string{r.Root + " is not a Git repository"}
	}
	lines := []string{
		"root " + r.Root,
		fmt.Sprintf("branch %s at %s", r.Branch, workspaceShort(r.Head)),
		fmt.Sprintf("upstream %s, %d ahead, %d behind", workspaceOr(r.Upstream), r.Ahead, r.Behind),
		"remote " + workspaceOr(r.Remote),
		fmt.Sprintf("uncommitted changes: %d", len(r.Changed)),
	}
	for _, path := range r.Changed {
		lines = append(lines, "  "+path)
	}
	lines = append(lines, fmt.Sprintf("worktrees: %d", len(r.Worktrees)))
	for _, worktree := range r.Worktrees {
		lines = append(lines, "  "+worktree.Lines()[0])
	}
	lines = append(lines, fmt.Sprintf("branches: %d", len(r.Branches)))
	for _, branch := range r.Branches {
		lines = append(lines, "  "+branch.Lines()[0])
	}
	lines = append(lines, fmt.Sprintf("open resources: %d", len(r.Resources)))
	for _, resource := range r.Resources {
		lines = append(lines, "  "+resource.Lines()[0])
	}
	for _, resource := range r.Missing {
		lines = append(lines, "  missing: "+resource.ID+" "+resource.Location+" no longer exists; release it with asdd resource release "+resource.ID+" --removed")
	}
	return lines
}

// WorkspaceBranchResultResponse is what synchronization did with one branch.
type WorkspaceBranchResultResponse struct {
	Branch string `json:"branch"`
	Action string `json:"action"`
	Detail string `json:"detail"`
}

// WorkspaceSynchronizationResponse is the result of a synchronization.
type WorkspaceSynchronizationResponse struct {
	Remote     string                          `json:"remote"`
	Fetched    bool                            `json:"fetched"`
	Conflicted bool                            `json:"conflicted"`
	Branches   []WorkspaceBranchResultResponse `json:"branches"`
}

// Lines renders the synchronization as text.
func (r WorkspaceSynchronizationResponse) Lines() []string {
	lines := []string{"the repository has no remote: nothing was fetched"}
	if r.Remote != "" && r.Fetched {
		lines = []string{"fetched " + r.Remote + " and pruned stale references"}
	}
	if r.Remote != "" && !r.Fetched {
		lines = []string{"the remote " + r.Remote + " could not be fetched: branches are compared with the last known state"}
	}
	for _, branch := range r.Branches {
		lines = append(lines, "  "+branch.Branch+" "+branch.Action+": "+branch.Detail)
	}
	if r.Conflicted {
		lines = append(lines, "a conflict stopped the synchronization and nothing was changed")
	}
	return lines
}

// WorkspaceCheckResponse is one check of the safe cleanup.
type WorkspaceCheckResponse struct {
	ID      string `json:"id"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

// WorkspaceVerdictResponse is what the safe cleanup decided for one resource.
type WorkspaceVerdictResponse struct {
	Resource WorkspaceResourceResponse `json:"resource"`
	Outcome  string                    `json:"outcome"`
	Reason   string                    `json:"reason"`
	Checks   []WorkspaceCheckResponse  `json:"checks"`
}

// WorkspaceCleanupResponse is the result of a cleanup.
type WorkspaceCleanupResponse struct {
	Demand   string                     `json:"demand"`
	DryRun   bool                       `json:"dry_run"`
	Refusal  string                     `json:"refusal,omitempty"`
	Removed  int                        `json:"removed"`
	Held     int                        `json:"held"`
	Verdicts []WorkspaceVerdictResponse `json:"verdicts"`
}

// Lines renders the cleanup as text.
func (r WorkspaceCleanupResponse) Lines() []string {
	if r.Refusal != "" {
		return []string{"cleanup refused: " + r.Refusal}
	}
	heading := fmt.Sprintf("%d removed, %d held", r.Removed, r.Held)
	if r.DryRun {
		heading = "dry run, nothing was changed"
	}
	lines := []string{heading}
	for _, verdict := range r.Verdicts {
		outcome := verdict.Outcome
		if planned, known := workspaceDryRunOutcomes[outcome]; r.DryRun && known {
			outcome = planned
		}
		lines = append(lines, strings.TrimSuffix(fmt.Sprintf("  %s %s %s %s: %s", verdict.Resource.ID, verdict.Resource.Kind, verdict.Resource.Location, outcome, verdict.Reason), ": "))
		for _, check := range verdict.Checks {
			if !check.Passed {
				lines = append(lines, "    failed "+check.ID+": "+check.Message)
			}
		}
	}
	return lines
}

// WorkspaceProvisionResponse is the worktree a demand received.
type WorkspaceProvisionResponse struct {
	Path     string                    `json:"path"`
	Branch   string                    `json:"branch"`
	Base     string                    `json:"base"`
	Created  bool                      `json:"created"`
	Reused   bool                      `json:"reused"`
	Resource WorkspaceResourceResponse `json:"resource"`
	Notes    []string                  `json:"notes"`
}

// Lines renders the worktree as text.
func (r WorkspaceProvisionResponse) Lines() []string {
	heading := "created the worktree " + r.Path + " on " + r.Branch + " from " + r.Base
	if r.Reused {
		heading = "reused the worktree " + r.Path + " on " + r.Branch
	}
	lines := append([]string{heading}, r.Resource.Lines()...)
	for _, note := range r.Notes {
		lines = append(lines, "  "+note)
	}
	return lines
}

// WorkspaceBranchResponse is the branch a demand received.
type WorkspaceBranchResponse struct {
	Branch     string                    `json:"branch"`
	Base       string                    `json:"base"`
	StartPoint string                    `json:"start_point"`
	Switched   bool                      `json:"switched"`
	Resource   WorkspaceResourceResponse `json:"resource"`
}

// Lines renders the branch as text.
func (r WorkspaceBranchResponse) Lines() []string {
	lines := []string{"created the branch " + r.Branch + " from " + r.Base + " at " + workspaceShort(r.StartPoint)}
	if r.Switched {
		lines = append(lines, "the working tree is now on "+r.Branch)
	}
	return append(lines, r.Resource.Lines()...)
}

// WorkspaceHookResponse is what hook synchronization did with one hook.
type WorkspaceHookResponse struct {
	Hook    string `json:"hook"`
	Event   string `json:"event"`
	Path    string `json:"path"`
	Action  string `json:"action"`
	Manager string `json:"manager,omitempty"`
	Changed bool   `json:"changed"`
	Detail  string `json:"detail"`
}

// WorkspaceHookSynchronizationResponse is the result of hook synchronization.
type WorkspaceHookSynchronizationResponse struct {
	Directory  string                  `json:"directory"`
	Configured string                  `json:"configured_hooks_path,omitempty"`
	Scope      string                  `json:"configuration_scope,omitempty"`
	Managers   []string                `json:"managers"`
	DryRun     bool                    `json:"dry_run"`
	Hooks      []WorkspaceHookResponse `json:"hooks"`
}

// Lines renders the hooks as text.
func (r WorkspaceHookSynchronizationResponse) Lines() []string {
	lines := []string{"hooks directory " + r.Directory}
	if r.Configured != "" {
		lines = append(lines, "core.hooksPath "+r.Configured+" ("+r.Scope+")")
	}
	lines = append(lines, "hook managers: "+workspaceOr(strings.Join(r.Managers, ", ")))
	if r.DryRun {
		lines = append(lines, "dry run, nothing was written")
	}
	for _, hook := range r.Hooks {
		lines = append(lines, "  "+hook.Hook+" -> "+hook.Event+" "+hook.Action+": "+hook.Detail)
	}
	return lines
}

// WorkspaceDeliveryMoveResponse is one transition of the delivery.
type WorkspaceDeliveryMoveResponse struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// WorkspaceDeliveryResponse is where the delivery of a demand stands.
type WorkspaceDeliveryResponse struct {
	Demand        string                          `json:"demand"`
	Initial       string                          `json:"initial"`
	State         string                          `json:"state"`
	Target        string                          `json:"target"`
	Reached       bool                            `json:"reached"`
	Reason        string                          `json:"reason"`
	Moves         []WorkspaceDeliveryMoveResponse `json:"moves"`
	Branch        string                          `json:"branch"`
	Head          string                          `json:"head"`
	Committed     bool                            `json:"committed"`
	Pushed        bool                            `json:"pushed"`
	Integrated    bool                            `json:"integrated"`
	PullRequest   string                          `json:"pull_request,omitempty"`
	Checks        string                          `json:"checks,omitempty"`
	Review        string                          `json:"review,omitempty"`
	ProviderIssue string                          `json:"provider_issue,omitempty"`
}

// Lines renders the delivery as text.
func (r WorkspaceDeliveryResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%s delivery %s, target %s, reached=%t", r.Demand, r.State, workspaceOr(r.Target), r.Reached)}
	for _, move := range r.Moves {
		lines = append(lines, "  moved "+move.From+" -> "+move.To)
	}
	lines = append(lines, fmt.Sprintf("  branch %s at %s: committed=%t pushed=%t integrated=%t", r.Branch, workspaceShort(r.Head), r.Committed, r.Pushed, r.Integrated))
	if r.PullRequest != "" {
		lines = append(lines, "  pull request "+r.PullRequest+", checks "+workspaceOr(r.Checks)+", review "+workspaceOr(r.Review))
	}
	if r.Reason != "" {
		lines = append(lines, "  "+r.Reason)
	}
	return lines
}

// WorkspaceMapper maps the results of the workspace context to responses.
type WorkspaceMapper struct{}

// ToResource maps one resource.
func (WorkspaceMapper) ToResource(resource entities.WorkspaceResource) WorkspaceResourceResponse {
	return WorkspaceResourceResponse{
		ID: resource.ID, Kind: resource.Kind, State: resource.State, Origin: resource.Origin, Owner: resource.Owner(), Demand: resource.Demand,
		Task: resource.Task, Location: resource.Location, Branch: resource.Branch, BaseBranch: resource.BaseBranch, ProcessID: resource.ProcessID,
		Reason: resource.Reason, CreatedAt: resource.CreatedAt, UpdatedAt: resource.UpdatedAt,
	}
}

// ToResources maps a list of resources.
func (m WorkspaceMapper) ToResources(resources []entities.WorkspaceResource) WorkspaceResourceListResponse {
	return WorkspaceResourceListResponse{Resources: m.resources(resources)}
}

// ToWorktrees maps the working trees of the repository.
func (m WorkspaceMapper) ToWorktrees(worktrees []entities.WorkspaceWorktree) WorkspaceWorktreeListResponse {
	return WorkspaceWorktreeListResponse{Worktrees: m.worktrees(worktrees)}
}

// ToStatus maps the state of the workspace.
func (m WorkspaceMapper) ToStatus(status entities.WorkspaceStatus) WorkspaceStatusResponse {
	current := status.Current
	return WorkspaceStatusResponse{
		Repository: status.Repository, Root: status.Root, Branch: workspaceBranch(current), Head: current.Head, Upstream: current.Upstream,
		Ahead: current.Ahead, Behind: current.Behind, Dirty: current.Dirty(), Changed: append([]string{}, current.Changed...), Remote: status.Remote,
		Worktrees: m.worktrees(status.Worktrees), Branches: m.branches(status.Branches), Resources: m.resources(status.Resources), Missing: m.resources(status.Missing),
	}
}

func (WorkspaceMapper) branches(branches []entities.BranchTracking) []WorkspaceLocalBranchResponse {
	mapped := make([]WorkspaceLocalBranchResponse, 0, len(branches))
	for _, branch := range branches {
		mapped = append(mapped, WorkspaceLocalBranchResponse{Name: branch.Name, Head: branch.Head, Upstream: branch.Upstream, Ahead: branch.Ahead, Behind: branch.Behind, UpstreamGone: branch.UpstreamGone, Worktree: branch.CheckedOutAt})
	}
	return mapped
}

// ToSynchronization maps a synchronization report.
func (WorkspaceMapper) ToSynchronization(report entities.SynchronizationReport) WorkspaceSynchronizationResponse {
	response := WorkspaceSynchronizationResponse{Remote: report.Remote, Fetched: report.Fetched, Conflicted: report.Conflicted(), Branches: []WorkspaceBranchResultResponse{}}
	for _, branch := range report.Branches {
		response.Branches = append(response.Branches, WorkspaceBranchResultResponse{Branch: branch.Branch, Action: branch.Action, Detail: branch.Detail})
	}
	return response
}

// ToCleanup maps a cleanup report.
func (m WorkspaceMapper) ToCleanup(report workspace.CleanupReport) WorkspaceCleanupResponse {
	response := WorkspaceCleanupResponse{
		Demand: report.Demand, DryRun: report.DryRun, Refusal: report.Refusal, Removed: report.Removed(), Held: report.Held(), Verdicts: []WorkspaceVerdictResponse{},
	}
	for _, verdict := range report.Verdicts {
		mapped := WorkspaceVerdictResponse{Resource: m.ToResource(verdict.Resource), Outcome: verdict.Outcome, Reason: verdict.Reason, Checks: []WorkspaceCheckResponse{}}
		for _, check := range verdict.Checks {
			mapped.Checks = append(mapped.Checks, WorkspaceCheckResponse{ID: check.ID, Passed: check.Passed, Message: check.Message})
		}
		response.Verdicts = append(response.Verdicts, mapped)
	}
	return response
}

// ToProvision maps the worktree a demand received.
func (m WorkspaceMapper) ToProvision(provision workspace.WorktreeProvision) WorkspaceProvisionResponse {
	return WorkspaceProvisionResponse{
		Path: provision.Path, Branch: provision.Branch, Base: provision.Base, Created: provision.Created, Reused: provision.Reused,
		Resource: m.ToResource(provision.Resource), Notes: append([]string{}, provision.Notes...),
	}
}

// ToBranch maps the branch a demand received.
func (m WorkspaceMapper) ToBranch(creation workspace.BranchCreation) WorkspaceBranchResponse {
	return WorkspaceBranchResponse{Branch: creation.Branch, Base: creation.Base, StartPoint: creation.StartPoint, Switched: creation.Switched, Resource: m.ToResource(creation.Resource)}
}

// ToHooks maps the result of hook synchronization.
func (WorkspaceMapper) ToHooks(synchronization workspace.HookSynchronization) WorkspaceHookSynchronizationResponse {
	response := WorkspaceHookSynchronizationResponse{
		Directory: synchronization.Directory, Configured: synchronization.Configured, Scope: synchronization.Scope,
		Managers: append([]string{}, synchronization.Managers...), DryRun: synchronization.DryRun, Hooks: []WorkspaceHookResponse{},
	}
	for _, installation := range synchronization.Installations {
		response.Hooks = append(response.Hooks, WorkspaceHookResponse{
			Hook: installation.Hook, Event: installation.Event, Path: installation.Path, Action: installation.Action, Manager: installation.Manager,
			Changed: installation.Write && !synchronization.DryRun, Detail: installation.Detail,
		})
	}
	return response
}

// ToDelivery maps where the delivery of a demand stands.
func (WorkspaceMapper) ToDelivery(progress workspace.DeliveryProgress) WorkspaceDeliveryResponse {
	observation := progress.Observation
	response := WorkspaceDeliveryResponse{
		Demand: progress.Demand, Initial: progress.Initial, State: progress.State, Target: progress.Requirements.Target, Reached: progress.Reached,
		Reason: progress.Reason, Moves: []WorkspaceDeliveryMoveResponse{}, Branch: observation.Branch, Head: observation.Head,
		Committed: observation.Committed, Pushed: observation.Pushed, Integrated: observation.Integrated,
	}
	for _, move := range progress.Moves {
		response.Moves = append(response.Moves, WorkspaceDeliveryMoveResponse{From: move.From, To: move.To})
	}
	if !progress.Requirements.PullRequestRequired {
		return response
	}
	request := observation.ChangeRequest
	response.ProviderIssue = request.Problem
	if request.Found {
		response.PullRequest, response.Checks, response.Review = request.Number+" "+request.State, request.Checks, request.Review
	}
	return response
}

func (m WorkspaceMapper) resources(resources []entities.WorkspaceResource) []WorkspaceResourceResponse {
	mapped := []WorkspaceResourceResponse{}
	for _, resource := range resources {
		mapped = append(mapped, m.ToResource(resource))
	}
	return mapped
}

func (WorkspaceMapper) worktrees(worktrees []entities.WorkspaceWorktree) []WorkspaceWorktreeResponse {
	mapped := []WorkspaceWorktreeResponse{}
	for _, entry := range worktrees {
		branch := entry.Worktree.Branch
		if branch == "" {
			branch = workspaceDetachedLabel
		}
		mapped = append(mapped, WorkspaceWorktreeResponse{
			Path: entry.Worktree.Path, Branch: branch, Head: entry.Worktree.Head, Main: entry.Worktree.Main, Registered: entry.Registered,
			Resource: entry.Resource.ID, Owner: entry.Resource.Owner(), State: entry.Resource.State, Dirty: entry.Dirty, ChangedFiles: entry.ChangedFiles,
			Locked: entry.Worktree.Locked, Prunable: entry.Worktree.Prunable, Stale: entry.Stale,
		})
	}
	return mapped
}

func workspaceBranch(status entities.WorkingCopyStatus) string {
	if status.Detached || status.Branch == "" {
		return workspaceDetachedLabel
	}
	return status.Branch
}

func workspaceShort(revision string) string {
	if len(revision) <= workspaceShortLength {
		return revision
	}
	return revision[:workspaceShortLength]
}

func workspaceOr(value string) string {
	if value == "" {
		return workspaceNoneLabel
	}
	return value
}
