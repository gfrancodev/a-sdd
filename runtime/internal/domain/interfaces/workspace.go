package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// WorkingCopyReader observes the repository of a project without changing it.
// A directory names one working tree; empty means the main one.
type WorkingCopyReader interface {
	// Repository reports whether the project root is inside a repository.
	Repository(ctx context.Context) bool
	// Root returns the root of the main working tree.
	Root(ctx context.Context) (string, error)
	// Status returns branch, upstream distance and changed files of a working tree.
	Status(ctx context.Context, directory string) (entities.WorkingCopyStatus, error)
	// Worktrees lists every working tree of the repository.
	Worktrees(ctx context.Context) ([]entities.Worktree, error)
	// Branches lists the local branches with what they follow.
	Branches(ctx context.Context) ([]entities.BranchTracking, error)
	// Resolve returns the commit a revision names and whether it exists.
	Resolve(ctx context.Context, revision string) (string, bool)
	// IsAncestor reports whether every commit of the first revision is in the second one.
	IsAncestor(ctx context.Context, ancestor string, descendant string) (bool, error)
	// CountCommits counts the commits of the second revision that the first one lacks.
	CountCommits(ctx context.Context, from string, to string) (int, error)
	// ValidBranchName reports whether a name is an acceptable branch name.
	ValidBranchName(ctx context.Context, name string) bool
	// Remote returns the name and the address of the remote the project delivers to.
	Remote(ctx context.Context) (string, string, bool)
	// RemoteBranchHead asks the remote for the head of a branch.
	RemoteBranchHead(ctx context.Context, remote string, branch string) (string, bool, error)
	// ConflictingFiles predicts the files that would conflict when the second revision is merged
	// into the first one. The last result is false when the prediction is not supported.
	ConflictingFiles(ctx context.Context, ours string, theirs string) ([]string, bool, error)
	// CommitTime returns when a revision was committed, in RFC 3339.
	CommitTime(ctx context.Context, revision string) (string, bool)
	// HooksLocation returns where the version control looks for its hooks.
	HooksLocation(ctx context.Context) (entities.HooksLocation, error)
}

// WorkingCopyWriter changes the repository of a project. No operation is ever forced.
type WorkingCopyWriter interface {
	// Fetch updates the remote references and prunes the stale ones.
	Fetch(ctx context.Context, remote string) (string, error)
	// FastForward moves a checked out branch to a revision that contains it.
	FastForward(ctx context.Context, directory string, revision string) (string, error)
	// FastForwardBranch moves a branch that is not checked out to its upstream.
	FastForwardBranch(ctx context.Context, branch string, upstream string) (string, error)
	// Merge merges a revision into a working tree. On conflict it restores the tree and reports it.
	Merge(ctx context.Context, directory string, revision string) (string, bool, error)
	// Rebase replays the branch of a working tree onto a revision. On conflict it restores the tree and reports it.
	Rebase(ctx context.Context, directory string, revision string) (string, bool, error)
	// CreateBranch creates a branch at a start point, without tracking.
	CreateBranch(ctx context.Context, name string, startPoint string) (string, error)
	// SwitchBranch checks out a branch in a working tree. It fails when changes would be overwritten.
	SwitchBranch(ctx context.Context, directory string, name string) (string, error)
	// AddWorktree creates a working tree for a branch, creating the branch when a start point is given.
	AddWorktree(ctx context.Context, path string, branch string, startPoint string) (string, error)
	// RemoveWorktree removes a clean working tree.
	RemoveWorktree(ctx context.Context, path string) (string, error)
	// PruneWorktrees forgets working trees whose directory no longer exists.
	PruneWorktrees(ctx context.Context) (string, error)
	// DeleteBranch deletes a branch that the version control considers merged.
	DeleteBranch(ctx context.Context, name string) (string, error)
	// Commit stages the given paths of a working tree and commits only them. Hooks always run.
	Commit(ctx context.Context, request CommitRequest) (string, string, error)
	// Exclude keeps a path of the repository out of version control without touching tracked files.
	Exclude(ctx context.Context, pattern string) error
}

// CommitRequest describes a commit of chosen paths.
type CommitRequest struct {
	Directory string
	Message   string
	Paths     []string
	Sign      bool
}

// ChangeRequestProvider reads pull requests and merge requests from the provider of the remote.
type ChangeRequestProvider interface {
	// Status returns the change request of a branch. When the provider cannot be asked,
	// the result is not observable and says what is missing.
	Status(ctx context.Context, query entities.ChangeRequestQuery) entities.ChangeRequest
}

// WorkspaceResourceRepository persists the register of temporary resources of a project.
type WorkspaceResourceRepository interface {
	// Load returns every registered resource.
	Load(ctx context.Context) ([]entities.WorkspaceResource, error)
	// Save writes the register.
	Save(ctx context.Context, resources []entities.WorkspaceResource, updatedAt string) error
}

// HookFiles reads and writes the hook files of the version control.
type HookFiles interface {
	// Read returns the content of a hook file and whether it exists.
	Read(ctx context.Context, path string) (string, bool, error)
	// Write replaces a hook file and makes it executable.
	Write(ctx context.Context, path string, content string) error
	// Runtime returns the absolute path of the runtime executable the hooks call.
	Runtime() string
}

// LocalResourceInspector tells whether a local resource still exists.
type LocalResourceInspector interface {
	// ProcessAlive reports whether a process identifier is running.
	ProcessAlive(processID int) bool
	// PathExists reports whether a file or directory exists.
	PathExists(path string) bool
	// Canonical returns the absolute path with symbolic links resolved as far as the path exists.
	Canonical(path string) string
}
