package entities

const (
	ResourceKindBranch             = "branch"
	ResourceKindWorktree           = "worktree"
	ResourceKindTemporaryDirectory = "temporary-directory"
	ResourceKindTemporaryFile      = "temporary-file"
	ResourceKindProcess            = "process"
	ResourceKindContainer          = "container"
	ResourceKindPort               = "port"
	ResourceKindDatabase           = "database"
	ResourceKindCredential         = "credential"

	ResourceOriginRuntime = "runtime"
	ResourceOriginAdopted = "adopted"

	ResourcePlanned   = "planned"
	ResourceActive    = "active"
	ResourceIdle      = "idle"
	ResourcePreserved = "preserved"
	ResourceRemoved   = "removed"

	ChangeRequestOpen   = "open"
	ChangeRequestMerged = "merged"
	ChangeRequestClosed = "closed"

	RemoteChecksPassed  = "passed"
	RemoteChecksFailed  = "failed"
	RemoteChecksPending = "pending"
	RemoteChecksNone    = "none"

	ReviewApproved         = "approved"
	ReviewChangesRequested = "changes-requested"
	ReviewPending          = "pending"

	CleanupRemove   = "remove"
	CleanupRemoved  = "removed"
	CleanupPreserve = "preserved"
	CleanupKeep     = "kept"
	CleanupEligible = "eligible"
	CleanupGone     = "gone"

	SynchronizationCurrent       = "current"
	SynchronizationFastForwarded = "fast-forwarded"
	SynchronizationPreserved     = "preserved"
	SynchronizationSkipped       = "skipped"
	SynchronizationBehind        = "behind"
	SynchronizationMerged        = "merged"
	SynchronizationRebased       = "rebased"
	SynchronizationConflict      = "conflict"

	HookInstalled = "installed"
	HookUpdated   = "updated"
	HookCurrent   = "current"
	HookChained   = "chained"
	HookOccupied  = "occupied"
	HookModified  = "modified"
	HookExternal  = "external"
)

// WorkspaceResourceKinds are the kinds of temporary resources the register accepts.
var WorkspaceResourceKinds = []string{
	ResourceKindBranch, ResourceKindWorktree, ResourceKindTemporaryDirectory, ResourceKindTemporaryFile, ResourceKindProcess,
	ResourceKindContainer, ResourceKindPort, ResourceKindDatabase, ResourceKindCredential,
}

// WorkspaceResource is one temporary resource the runtime created or adopted for a demand.
type WorkspaceResource struct {
	ID         string
	Kind       string
	State      string
	Origin     string
	Demand     string
	Task       string
	Location   string
	Branch     string
	BaseBranch string
	ProcessID  int
	Reason     string
	CreatedAt  string
	UpdatedAt  string
}

// Open reports whether the resource still waits for an end: it is planned, active or idle.
func (r WorkspaceResource) Open() bool {
	return r.State == ResourcePlanned || r.State == ResourceActive || r.State == ResourceIdle
}

// Removable reports whether the resource is a candidate of the safe cleanup gate.
func (r WorkspaceResource) Removable() bool {
	return r.State == ResourceActive || r.State == ResourceIdle
}

// Owner names who the resource belongs to, for reports.
func (r WorkspaceResource) Owner() string {
	if r.Demand == "" {
		return "project"
	}
	if r.Task == "" {
		return r.Demand
	}
	return r.Demand + "/" + r.Task
}

// Worktree is one working tree of the repository, as the version control reports it.
type Worktree struct {
	Path       string
	Head       string
	Branch     string
	Main       bool
	Detached   bool
	Bare       bool
	Locked     bool
	LockReason string
	Prunable   bool
}

// BranchTracking is a local branch compared with the branch it follows.
type BranchTracking struct {
	Name         string
	Head         string
	Upstream     string
	Ahead        int
	Behind       int
	UpstreamGone bool
	CheckedOutAt string
}

// WorkingCopyStatus is the state of one working tree. Changed paths are relative to the top
// of the repository; Prefix is the path of the inspected directory below that top.
type WorkingCopyStatus struct {
	Prefix   string
	Branch   string
	Head     string
	Upstream string
	Detached bool
	Ahead    int
	Behind   int
	Changed  []string
}

// Dirty reports whether the working tree has uncommitted changes or untracked files.
func (s WorkingCopyStatus) Dirty() bool { return len(s.Changed) > 0 }

// HooksLocation is where the version control looks for its hooks.
type HooksLocation struct {
	Directory       string
	CommonDirectory string
	Configured      string
	Scope           string
}

// WorkspaceWorktree is a working tree joined with the register of the runtime.
type WorkspaceWorktree struct {
	Worktree     Worktree
	Resource     WorkspaceResource
	Registered   bool
	Dirty        bool
	ChangedFiles int
	Stale        bool
}

// WorkspaceStatus is what the runtime observes about the repository and its register.
type WorkspaceStatus struct {
	Repository bool
	Root       string
	Current    WorkingCopyStatus
	Remote     string
	Worktrees  []WorkspaceWorktree
	Branches   []BranchTracking
	Resources  []WorkspaceResource
	Missing    []WorkspaceResource
}

// BranchSynchronization is what synchronization did with one branch.
type BranchSynchronization struct {
	Branch string
	Action string
	Detail string
}

// SynchronizationReport is the result of synchronizing the local branches.
type SynchronizationReport struct {
	Remote   string
	Fetched  bool
	Branches []BranchSynchronization
}

// Conflicted reports whether a branch could not take in its base without a conflict.
func (r SynchronizationReport) Conflicted() bool {
	for _, branch := range r.Branches {
		if branch.Action == SynchronizationConflict {
			return true
		}
	}
	return false
}

// CleanupCheck is one check of the safe cleanup of one resource.
type CleanupCheck struct {
	ID      string
	Passed  bool
	Message string
}

// CleanupVerdict is what the safe cleanup decided for one resource.
type CleanupVerdict struct {
	Resource WorkspaceResource
	Checks   []CleanupCheck
	Outcome  string
	Reason   string
}

// ChangeRequest is the pull request or merge request of a branch, as the provider reports it.
type ChangeRequest struct {
	Provider      string
	Observable    bool
	Problem       string
	Found         bool
	Number        string
	State         string
	URL           string
	HeadRevision  string
	MergeRevision string
	BaseBranch    string
	Draft         bool
	Checks        string
	ChecksDetail  string
	Review        string
	Approvals     int
}

// ChangeRequestQuery selects the change request of a branch and which checks count.
type ChangeRequestQuery struct {
	Directory    string
	Branch       string
	RemoteURL    string
	RequiredOnly bool
}

// DeliveryObservation is what the repository and the provider show about a delivery.
type DeliveryObservation struct {
	Branch        string
	BaseBranch    string
	Head          string
	Protected     bool
	Committed     bool
	Pushed        bool
	PushProblem   string
	Integrated    bool
	ChangeRequest ChangeRequest
}

// DeliveryRequirements is what governance asks of a delivery.
type DeliveryRequirements struct {
	Target              string
	PullRequestRequired bool
	RequiredApprovals   int
}

// DeliveryStep is the next move of a delivery, or the reason it waits.
type DeliveryStep struct {
	Target string
	Event  string
	Reason string
}

// HookSlot is what occupies one hook of the version control before synchronization.
type HookSlot struct {
	Hook       string
	Event      string
	Path       string
	Exists     bool
	Content    string
	Manager    string
	Line       string
	External   bool
	Versioned  bool
	ChainAsked bool
}

// HookInstallation is what hook synchronization did, or would do, with one hook.
type HookInstallation struct {
	Hook    string
	Event   string
	Path    string
	Action  string
	Manager string
	Detail  string
	Content string
	Write   bool
}
