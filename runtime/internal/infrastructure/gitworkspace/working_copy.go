// Package gitworkspace observes and changes the Git repository of a project, reads pull
// requests from the command line of the provider and writes the hook files of Git.
// It never forces an operation and never starts a shell.
package gitworkspace

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	gitExecutable        = "git"
	localTimeout         = 2 * time.Minute
	remoteTimeout        = 3 * time.Minute
	excludeStatePath     = ":(exclude).sdd"
	branchReference      = "refs/heads/"
	remoteReference      = "refs/remotes/"
	preferredRemote      = "origin"
	statusHeaderPrefix   = "# "
	statusBranchHead     = "# branch.head "
	statusBranchObject   = "# branch.oid "
	statusBranchUpstream = "# branch.upstream "
	statusBranchDistance = "# branch.ab "
	statusDetached       = "(detached)"
	statusInitial        = "(initial)"
	trackingGone         = "gone"
	trackingAhead        = "ahead "
	trackingBehind       = "behind "
	fieldSeparator       = "\t"
	branchFormat         = "%(refname:short)%09%(objectname)%09%(upstream:short)%09%(upstream:track,nobracket)%09%(worktreepath)"
	excludeFile          = "info/exclude"
	excludePermission    = 0o644
	directoryPermission  = 0o755
	failureLines         = 6
	conflictExitCode     = 1
)

// gitEnvironment keeps Git from prompting, from opening an editor and from translating its output.
var gitEnvironment = []string{"LC_ALL=C", "GIT_TERMINAL_PROMPT=0", "GIT_EDITOR=true", "GIT_SEQUENCE_EDITOR=true", "GIT_MERGE_AUTOEDIT=no"}

// statusPathFields is the number of fields before the path in each kind of status line.
var statusPathFields = map[string]int{"1": 9, "2": 10, "u": 11}

// WorkingCopy runs Git for one project. It implements the reader and the writer of the
// working copy on top of the process runner.
type WorkingCopy struct {
	root   string
	runner interfaces.ProcessRunner
}

// NewWorkingCopy creates the adapter for a project root.
func NewWorkingCopy(root string, runner interfaces.ProcessRunner) *WorkingCopy {
	return &WorkingCopy{root: root, runner: runner}
}

// Repository reports whether the project root is inside a Git working tree.
func (w *WorkingCopy) Repository(ctx context.Context) bool {
	if !w.runner.Available(gitExecutable) {
		return false
	}
	output, code := w.git(ctx, w.root, nil, localTimeout, "rev-parse", "--is-inside-work-tree")
	return code == 0 && strings.TrimSpace(output) == "true"
}

// Root returns the root of the main working tree, which holds the state of the project.
func (w *WorkingCopy) Root(ctx context.Context) (string, error) {
	worktrees, err := w.Worktrees(ctx)
	if err != nil {
		return "", err
	}
	if len(worktrees) == 0 || worktrees[0].Bare {
		return "", domainerrors.New(domainerrors.NotARepository, w.root+" has no main working tree")
	}
	return worktrees[0].Path, nil
}

// Status returns branch, upstream distance and changed files of a working tree. The state
// directory of the runtime is not counted as a change.
func (w *WorkingCopy) Status(ctx context.Context, directory string) (entities.WorkingCopyStatus, error) {
	output, code := w.git(ctx, w.directory(directory), nil, localTimeout, "-c", "core.quotePath=false", "status", "--porcelain=v2", "--branch", "--untracked-files=all", "--", ".", excludeStatePath)
	if code != 0 {
		return entities.WorkingCopyStatus{}, failure([]string{"status"}, output)
	}
	prefix, _ := w.git(ctx, w.directory(directory), nil, localTimeout, "rev-parse", "--show-prefix")
	status := entities.WorkingCopyStatus{Changed: []string{}, Prefix: strings.TrimSpace(prefix)}
	for _, line := range strings.Split(output, "\n") {
		status = parseStatusLine(status, line)
	}
	return status, nil
}

// Worktrees lists every working tree of the repository. The main one comes first.
func (w *WorkingCopy) Worktrees(ctx context.Context) ([]entities.Worktree, error) {
	output, err := w.run(ctx, w.root, nil, localTimeout, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	worktrees := []entities.Worktree{}
	for _, block := range strings.Split(strings.TrimSpace(output), "\n\n") {
		worktree, valid := parseWorktree(block)
		if valid {
			worktrees = append(worktrees, worktree)
		}
	}
	if len(worktrees) > 0 {
		worktrees[0].Main = true
	}
	return worktrees, nil
}

// Branches lists the local branches with the remote branch each one follows.
func (w *WorkingCopy) Branches(ctx context.Context) ([]entities.BranchTracking, error) {
	output, err := w.run(ctx, w.root, nil, localTimeout, "for-each-ref", "--format="+branchFormat, branchReference)
	if err != nil {
		return nil, err
	}
	branches := []entities.BranchTracking{}
	for _, line := range nonEmptyLines(output) {
		branches = append(branches, parseBranch(line))
	}
	return branches, nil
}

// Resolve returns the commit a revision names and whether it exists.
func (w *WorkingCopy) Resolve(ctx context.Context, revision string) (string, bool) {
	output, code := w.git(ctx, w.root, nil, localTimeout, "rev-parse", "--verify", "--quiet", revision+"^{commit}")
	return strings.TrimSpace(output), code == 0
}

// IsAncestor reports whether every commit of the first revision is in the second one.
func (w *WorkingCopy) IsAncestor(ctx context.Context, ancestor string, descendant string) (bool, error) {
	output, code := w.git(ctx, w.root, nil, localTimeout, "merge-base", "--is-ancestor", ancestor, descendant)
	if code > conflictExitCode || code < 0 {
		return false, failure([]string{"merge-base"}, output)
	}
	return code == 0, nil
}

// CountCommits counts the commits of the second revision that the first one lacks.
func (w *WorkingCopy) CountCommits(ctx context.Context, from string, to string) (int, error) {
	output, err := w.run(ctx, w.root, nil, localTimeout, "rev-list", "--count", from+".."+to)
	if err != nil {
		return 0, err
	}
	count, err := strconv.Atoi(strings.TrimSpace(output))
	if err != nil {
		return 0, domainerrors.Wrap(domainerrors.GitFailed, err, "rev-list --count returned "+strings.TrimSpace(output))
	}
	return count, nil
}

// ValidBranchName reports whether Git accepts a name as a branch name.
func (w *WorkingCopy) ValidBranchName(ctx context.Context, name string) bool {
	if name == "" || strings.HasPrefix(name, "-") {
		return false
	}
	_, code := w.git(ctx, w.root, nil, localTimeout, "check-ref-format", "--branch", name)
	return code == 0
}

// Remote returns the remote the project delivers to: origin, or the only other one.
func (w *WorkingCopy) Remote(ctx context.Context) (string, string, bool) {
	output, code := w.git(ctx, w.root, nil, localTimeout, "remote")
	names := nonEmptyLines(output)
	if code != 0 || len(names) == 0 {
		return "", "", false
	}
	chosen := names[0]
	for _, name := range names {
		if name == preferredRemote {
			chosen = name
		}
	}
	address, code := w.git(ctx, w.root, nil, localTimeout, "remote", "get-url", chosen)
	return chosen, strings.TrimSpace(address), code == 0
}

// RemoteBranchHead asks the remote itself for the head of a branch.
func (w *WorkingCopy) RemoteBranchHead(ctx context.Context, remote string, branch string) (string, bool, error) {
	output, err := w.run(ctx, w.root, nil, remoteTimeout, "ls-remote", "--heads", remote, branchReference+branch)
	if err != nil {
		return "", false, err
	}
	for _, line := range nonEmptyLines(output) {
		head, reference, found := strings.Cut(line, fieldSeparator)
		if found && reference == branchReference+branch {
			return head, true, nil
		}
	}
	return "", false, nil
}

// ConflictingFiles predicts the conflicts of a merge without touching any working tree.
func (w *WorkingCopy) ConflictingFiles(ctx context.Context, ours string, theirs string) ([]string, bool, error) {
	output, code := w.git(ctx, w.root, nil, localTimeout, "merge-tree", "--write-tree", "--name-only", "--no-messages", ours, theirs)
	if code == 0 {
		return []string{}, true, nil
	}
	if code != conflictExitCode {
		return nil, false, nil
	}
	lines := nonEmptyLines(output)
	if len(lines) == 0 {
		return nil, false, nil
	}
	return lines[1:], true, nil
}

// CommitTime returns when a revision was committed.
func (w *WorkingCopy) CommitTime(ctx context.Context, revision string) (string, bool) {
	output, code := w.git(ctx, w.root, nil, localTimeout, "log", "-1", "--format=%cI", revision)
	return strings.TrimSpace(output), code == 0 && strings.TrimSpace(output) != ""
}

// HooksLocation returns the directory Git reads hooks from and who configured it.
func (w *WorkingCopy) HooksLocation(ctx context.Context) (entities.HooksLocation, error) {
	hooks, err := w.run(ctx, w.root, nil, localTimeout, "rev-parse", "--path-format=absolute", "--git-path", "hooks")
	if err != nil {
		return entities.HooksLocation{}, err
	}
	common, err := w.run(ctx, w.root, nil, localTimeout, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return entities.HooksLocation{}, err
	}
	location := entities.HooksLocation{Directory: strings.TrimSpace(hooks), CommonDirectory: strings.TrimSpace(common)}
	configured, code := w.git(ctx, w.root, nil, localTimeout, "config", "--show-scope", "--get", "core.hooksPath")
	if code != 0 {
		return location, nil
	}
	location.Scope, location.Configured, _ = strings.Cut(strings.TrimSpace(configured), fieldSeparator)
	return location, nil
}

// Fetch updates the remote references and prunes the ones whose branch is gone.
func (w *WorkingCopy) Fetch(ctx context.Context, remote string) (string, error) {
	return w.run(ctx, w.root, nil, remoteTimeout, "fetch", "--prune", remote)
}

// FastForward moves the branch checked out in a working tree to a revision that contains it.
func (w *WorkingCopy) FastForward(ctx context.Context, directory string, revision string) (string, error) {
	return w.run(ctx, w.directory(directory), nil, localTimeout, "merge", "--ff-only", revision)
}

// FastForwardBranch moves a branch that is not checked out to its upstream. The reference
// update is refused by Git when it is not a fast forward.
func (w *WorkingCopy) FastForwardBranch(ctx context.Context, branch string, upstream string) (string, error) {
	return w.run(ctx, w.root, nil, localTimeout, "fetch", ".", remoteReference+upstream+":"+branchReference+branch)
}

// Merge merges a revision into a working tree. On conflict the merge is undone, the tree is
// as it was and the conflict is reported.
func (w *WorkingCopy) Merge(ctx context.Context, directory string, revision string) (string, bool, error) {
	target := w.directory(directory)
	output, code := w.git(ctx, target, nil, localTimeout, "merge", "--no-edit", revision)
	if code == 0 {
		return output, false, nil
	}
	if _, pending := w.git(ctx, target, nil, localTimeout, "rev-parse", "--verify", "--quiet", "MERGE_HEAD"); pending != 0 {
		return output, false, failure([]string{"merge"}, output)
	}
	if _, err := w.run(ctx, target, nil, localTimeout, "merge", "--abort"); err != nil {
		return output, true, err
	}
	return output, true, nil
}

// Rebase replays the commits of a working tree onto a revision. On conflict the rebase is
// undone, the branch is as it was and the conflict is reported.
func (w *WorkingCopy) Rebase(ctx context.Context, directory string, revision string) (string, bool, error) {
	target := w.directory(directory)
	output, code := w.git(ctx, target, nil, localTimeout, "rebase", revision)
	if code == 0 {
		return output, false, nil
	}
	if _, aborted := w.git(ctx, target, nil, localTimeout, "rebase", "--abort"); aborted != 0 {
		return output, false, failure([]string{"rebase"}, output)
	}
	return output, true, nil
}

// CreateBranch creates a branch at a start point. The branch follows nothing until it is pushed.
func (w *WorkingCopy) CreateBranch(ctx context.Context, name string, startPoint string) (string, error) {
	return w.run(ctx, w.root, nil, localTimeout, "branch", "--no-track", name, startPoint)
}

// SwitchBranch checks out a branch in a working tree. Git refuses when it would overwrite changes.
func (w *WorkingCopy) SwitchBranch(ctx context.Context, directory string, name string) (string, error) {
	return w.run(ctx, w.directory(directory), nil, localTimeout, "switch", name)
}

// AddWorktree creates a working tree for a branch. With a start point the branch is created too.
func (w *WorkingCopy) AddWorktree(ctx context.Context, path string, branch string, startPoint string) (string, error) {
	if startPoint == "" {
		return w.run(ctx, w.root, nil, localTimeout, "worktree", "add", path, branch)
	}
	return w.run(ctx, w.root, nil, localTimeout, "worktree", "add", "--no-track", "-b", branch, path, startPoint)
}

// RemoveWorktree removes a working tree. Git refuses when it has changes or is locked, and
// the refusal is returned as it is.
func (w *WorkingCopy) RemoveWorktree(ctx context.Context, path string) (string, error) {
	return w.run(ctx, w.root, nil, localTimeout, "worktree", "remove", path)
}

// PruneWorktrees forgets working trees whose directory no longer exists.
func (w *WorkingCopy) PruneWorktrees(ctx context.Context) (string, error) {
	return w.run(ctx, w.root, nil, localTimeout, "worktree", "prune")
}

// DeleteBranch deletes a branch only when Git considers it merged.
func (w *WorkingCopy) DeleteBranch(ctx context.Context, name string) (string, error) {
	return w.run(ctx, w.root, nil, localTimeout, "branch", "-d", name)
}

// Commit stages the given paths and commits only them, with the message on standard input.
// The hooks of the repository run; nothing bypasses them.
func (w *WorkingCopy) Commit(ctx context.Context, request interfaces.CommitRequest) (string, string, error) {
	target := w.directory(request.Directory)
	staged, err := w.run(ctx, target, nil, localTimeout, append([]string{"add", "--"}, request.Paths...)...)
	if err != nil {
		return staged, "", err
	}
	arguments := []string{"commit", "--file=-"}
	if request.Sign {
		arguments = append(arguments, "--gpg-sign")
	}
	output, err := w.run(ctx, target, []byte(request.Message), localTimeout, append(append(arguments, "--"), request.Paths...)...)
	if err != nil {
		return output, "", err
	}
	head, err := w.run(ctx, target, nil, localTimeout, "rev-parse", "HEAD")
	return output, strings.TrimSpace(head), err
}

// Exclude adds a pattern to the exclude file of the repository, which is never versioned.
func (w *WorkingCopy) Exclude(ctx context.Context, pattern string) error {
	location, err := w.HooksLocation(ctx)
	if err != nil {
		return err
	}
	path := filepath.Join(location.CommonDirectory, filepath.FromSlash(excludeFile))
	current, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return domainerrors.Wrap(domainerrors.GitFailed, err, path)
	}
	for _, line := range strings.Split(string(current), "\n") {
		if strings.TrimSpace(line) == pattern {
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), directoryPermission); err != nil {
		return domainerrors.Wrap(domainerrors.GitFailed, err, path)
	}
	content := strings.TrimRight(string(current), "\n") + "\n" + pattern + "\n"
	if err := os.WriteFile(path, []byte(strings.TrimLeft(content, "\n")), excludePermission); err != nil {
		return domainerrors.Wrap(domainerrors.GitFailed, err, path)
	}
	return nil
}

func (w *WorkingCopy) directory(directory string) string {
	if directory == "" {
		return w.root
	}
	if filepath.IsAbs(directory) {
		return directory
	}
	return filepath.Join(w.root, directory)
}

// run executes Git and turns a failure into a catalog error that carries the end of its output.
func (w *WorkingCopy) run(ctx context.Context, directory string, input []byte, timeout time.Duration, arguments ...string) (string, error) {
	output, code := w.git(ctx, directory, input, timeout, arguments...)
	if code != 0 {
		return output, failure(arguments, output)
	}
	return output, nil
}

func (w *WorkingCopy) git(ctx context.Context, directory string, input []byte, timeout time.Duration, arguments ...string) (string, int) {
	command := append([]string{gitExecutable, "-C", directory}, arguments...)
	result, err := w.runner.Run(ctx, interfaces.ProcessRequest{Command: command, Directory: directory, Environment: gitEnvironment, Timeout: timeout, Input: input})
	if err != nil || result.TimedOut {
		return string(result.Output), -1
	}
	return string(result.Output), result.ExitCode
}

func failure(arguments []string, output string) error {
	lines := nonEmptyLines(output)
	if len(lines) > failureLines {
		lines = lines[len(lines)-failureLines:]
	}
	return domainerrors.New(domainerrors.GitFailed, "git "+arguments[0]+": "+strings.Join(lines, "; "))
}

func nonEmptyLines(output string) []string {
	lines := []string{}
	for _, line := range strings.Split(output, "\n") {
		if trimmed := strings.TrimRight(line, "\r"); strings.TrimSpace(trimmed) != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines
}

func parseStatusLine(status entities.WorkingCopyStatus, line string) entities.WorkingCopyStatus {
	if line == "" {
		return status
	}
	if strings.HasPrefix(line, statusHeaderPrefix) {
		return parseStatusHeader(status, line)
	}
	kind, rest, _ := strings.Cut(line, " ")
	if kind == "?" {
		status.Changed = append(status.Changed, rest)
		return status
	}
	fields, known := statusPathFields[kind]
	if !known {
		return status
	}
	parts := strings.SplitN(line, " ", fields)
	path, original, renamed := strings.Cut(parts[len(parts)-1], fieldSeparator)
	status.Changed = append(status.Changed, path)
	if renamed {
		status.Changed = append(status.Changed, original)
	}
	return status
}

func parseStatusHeader(status entities.WorkingCopyStatus, line string) entities.WorkingCopyStatus {
	if head, found := strings.CutPrefix(line, statusBranchHead); found {
		status.Branch = head
		status.Detached = head == statusDetached
	}
	if object, found := strings.CutPrefix(line, statusBranchObject); found && object != statusInitial {
		status.Head = object
	}
	if upstream, found := strings.CutPrefix(line, statusBranchUpstream); found {
		status.Upstream = upstream
	}
	if distance, found := strings.CutPrefix(line, statusBranchDistance); found {
		ahead, behind, _ := strings.Cut(distance, " ")
		status.Ahead, _ = strconv.Atoi(strings.TrimPrefix(ahead, "+"))
		status.Behind, _ = strconv.Atoi(strings.TrimPrefix(behind, "-"))
	}
	if status.Detached {
		status.Branch = ""
	}
	return status
}

func parseWorktree(block string) (entities.Worktree, bool) {
	worktree := entities.Worktree{}
	for _, line := range strings.Split(block, "\n") {
		key, value, _ := strings.Cut(strings.TrimRight(line, "\r"), " ")
		assign, known := worktreeFields[key]
		if known {
			worktree = assign(worktree, value)
		}
	}
	return worktree, worktree.Path != ""
}

// worktreeFields maps each line of the porcelain worktree list to the field it fills.
var worktreeFields = map[string]func(entities.Worktree, string) entities.Worktree{
	"worktree": func(worktree entities.Worktree, value string) entities.Worktree {
		worktree.Path = value
		return worktree
	},
	"HEAD": func(worktree entities.Worktree, value string) entities.Worktree {
		worktree.Head = value
		return worktree
	},
	"branch": func(worktree entities.Worktree, value string) entities.Worktree {
		worktree.Branch = strings.TrimPrefix(value, branchReference)
		return worktree
	},
	"detached": func(worktree entities.Worktree, _ string) entities.Worktree {
		worktree.Detached = true
		return worktree
	},
	"bare": func(worktree entities.Worktree, _ string) entities.Worktree { worktree.Bare = true; return worktree },
	"locked": func(worktree entities.Worktree, value string) entities.Worktree {
		worktree.Locked, worktree.LockReason = true, value
		return worktree
	},
	"prunable": func(worktree entities.Worktree, _ string) entities.Worktree {
		worktree.Prunable = true
		return worktree
	},
}

func parseBranch(line string) entities.BranchTracking {
	fields := append(strings.Split(line, fieldSeparator), "", "", "", "")
	tracking := entities.BranchTracking{Name: fields[0], Head: fields[1], Upstream: fields[2], CheckedOutAt: fields[4]}
	if fields[3] == trackingGone {
		tracking.UpstreamGone = true
		return tracking
	}
	for _, part := range strings.Split(fields[3], ", ") {
		if ahead, found := strings.CutPrefix(part, trackingAhead); found {
			tracking.Ahead, _ = strconv.Atoi(ahead)
		}
		if behind, found := strings.CutPrefix(part, trackingBehind); found {
			tracking.Behind, _ = strconv.Atoi(behind)
		}
	}
	return tracking
}
