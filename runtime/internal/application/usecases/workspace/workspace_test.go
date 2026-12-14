package workspace_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/testsupport"
)

const (
	exitSuccess      = 0
	exitBlocked      = 10
	exitNoPermission = 77
	exitUsage        = 64
	demandIdentifier = "DEMAND-001"
	taskIdentifier   = "TASK-001"
	demandWorktree   = ".worktrees/demand-001"
	demandBranch     = "feature/demand-001-fixture-demand"
	fakeProvider     = `#!/bin/sh
if [ "$1 $2" = "pr view" ] && [ -n "$FAKE_PROVIDER_VIEW" ]; then cat "$FAKE_PROVIDER_VIEW"; exit 0; fi
if [ "$1 $2" = "pr checks" ]; then echo '[]'; exit 0; fi
echo "no pull requests found for branch" >&2
exit 1
`
	existingHook = "#!/bin/sh\necho kept by the project > \"$(git rev-parse --git-dir)/existing-hook-ran\"\n"
)

// workspaceFixture is a project with a bare repository on the disk as its remote and a fake
// provider command line first on the search path, so that no test reaches the network.
type workspaceFixture struct {
	project *testsupport.Project
	remote  string
	test    *testing.T
}

func newWorkspaceFixture(t *testing.T) *workspaceFixture {
	t.Helper()
	project := testsupport.NewProject(t, testsupport.Options{})
	providers := t.TempDir()
	for _, name := range []string{"gh", "glab"} {
		if err := os.WriteFile(filepath.Join(providers, name), []byte(fakeProvider), 0o755); err != nil {
			t.Fatalf("write the fake provider: %v", err)
		}
	}
	t.Setenv("PATH", providers+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_PROVIDER_VIEW", "")
	fixture := &workspaceFixture{project: project, remote: filepath.Join(t.TempDir(), "remote.git"), test: t}
	runGit(t, "", "init", "--quiet", "--bare", "--initial-branch", "main", fixture.remote)
	project.Git("config", "user.name", "Fixture")
	project.Git("config", "user.email", "fixture@example.com")
	project.Git("config", "commit.gpgsign", "false")
	project.Git("remote", "add", "origin", fixture.remote)
	project.Git("push", "--quiet", "--set-upstream", "origin", "main")
	return fixture
}

// demand takes a demand to execution with its task started, under the governance given.
func (f *workspaceFixture) demand(policies ...string) {
	f.test.Helper()
	f.project.FastPathDemand("C1")
	for index := 0; index+1 < len(policies); index += 2 {
		f.project.Must("governance", "set", policies[index], policies[index+1])
	}
	f.project.Must("task", "start", taskIdentifier)
}

// pushFromClone commits a change of the source file in another clone and pushes it to main.
func (f *workspaceFixture) pushFromClone(content string) {
	f.test.Helper()
	clone := filepath.Join(f.test.TempDir(), "clone")
	runGit(f.test, "", "clone", "--quiet", f.remote, clone)
	if err := os.WriteFile(filepath.Join(clone, testsupport.SourceFile), []byte(content), 0o644); err != nil {
		f.test.Fatalf("write the clone: %v", err)
	}
	runGit(f.test, clone, "commit", "--quiet", "--all", "--message", "change from another clone")
	runGit(f.test, clone, "push", "--quiet", "origin", "main")
}

func runGit(t *testing.T, directory string, arguments ...string) string {
	t.Helper()
	identity := []string{"-c", "user.name=Fixture", "-c", "user.email=fixture@example.com", "-c", "commit.gpgsign=false"}
	command := exec.Command("git", append(identity, arguments...)...)
	command.Dir = directory
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(arguments, " "), err, output)
	}
	return strings.TrimSpace(string(output))
}

func TestWorktreeCreateListAndRefusedRemovals(t *testing.T) {
	fixture := newWorkspaceFixture(t)
	project := fixture.project
	project.Run("workspace", "worktree", "create").Expect(t, exitBlocked, "WORKSPACE_OPERATION_REFUSED", "a worktree belongs to a demand")
	fixture.demand("worktrees.strategy", "per-demand")

	project.Run("workspace", "worktree", "create").Expect(t, exitSuccess, "created the worktree", demandBranch, "RES-001 worktree "+demandWorktree)
	project.Run("workspace", "worktree", "create").Expect(t, exitSuccess, "reused the worktree")
	project.Run("workspace", "worktree", "list").Expect(t, exitSuccess, demandWorktree+" "+demandBranch+" [RES-001 DEMAND-001 active]", "[main working tree]")
	project.Run("workspace", "resources").Expect(t, exitSuccess, "RES-001 worktree", "RES-002 branch "+demandBranch)
	project.Run("workspace", "status").Expect(t, exitSuccess, "branch main", "upstream origin/main, 0 ahead, 0 behind", "open resources: 2",
		"branches: 2", demandBranch+" at ", "not published", ", upstream origin/main, 0 ahead, 0 behind")

	foreign := filepath.Join(t.TempDir(), "foreign")
	project.Git("worktree", "add", "--quiet", "-b", "foreign", foreign)
	project.Run("workspace", "worktree", "list").Expect(t, exitSuccess, foreign+" foreign [unregistered]")
	project.Run("workspace", "worktree", "remove", foreign).Expect(t, exitNoPermission, "RESOURCE_NOT_OWNED")
	if _, err := os.Stat(foreign); err != nil {
		t.Fatalf("the foreign worktree was touched: %v", err)
	}

	project.Run("workspace", "worktree", "remove", "RES-001").Expect(t, exitBlocked, "WORKSPACE_UNSAFE", "the delivery of DEMAND-001 still needs its resources")
	if !project.Exists(demandWorktree) {
		t.Fatal("the worktree was removed before the delivery target was reached")
	}
}

func TestSafeCleanupRefusesDirtyAndUnmergedWorkAndDeliveryWalksToPushed(t *testing.T) {
	fixture := newWorkspaceFixture(t)
	project := fixture.project
	fixture.demand("worktrees.strategy", "per-demand", "pull-request.required", "false")
	project.Must("workspace", "worktree", "create")
	worktree := project.Path(demandWorktree)
	if err := os.WriteFile(filepath.Join(worktree, testsupport.SourceFile), []byte("package fixture\n\n// Add returns the sum.\nfunc Add(first int, second int) int { return second + first }\n"), 0o644); err != nil {
		t.Fatalf("change the worktree: %v", err)
	}
	project.Run("capability", "run", "task.commit", "--task", taskIdentifier, "--payload", "message=feat: swap the operands").Expect(t, exitSuccess, "committed", "1 files")
	project.Must("evidence", "attest", "AC-001", "--task", taskIdentifier, "--observation", "read the code")
	project.Must("task", "verify", taskIdentifier)
	project.Must("task", "complete", taskIdentifier)
	project.Must("demand", "advance")
	project.Must("demand", "verify")
	project.Must("demand", "advance")

	project.Run("workspace", "delivery").Expect(t, exitBlocked, "DELIVERY_WAITING", "delivery verified", "is not on origin")
	runGit(t, worktree, "push", "--quiet", "--set-upstream", "origin", demandBranch)
	project.Run("workspace", "delivery").Expect(t, exitSuccess, "moved verified -> ready-for-review", "reached=true", "pushed=true")
	project.Run("workspace", "delivery").Expect(t, exitSuccess, "delivery ready-for-review", "the delivery target ready-for-review is reached")

	if err := os.WriteFile(filepath.Join(worktree, "notes.txt"), []byte("unsaved work\n"), 0o644); err != nil {
		t.Fatalf("write the untracked file: %v", err)
	}
	project.Run("workspace", "cleanup", "--dry-run").Expect(t, exitSuccess, "RES-001 worktree "+demandWorktree+" would be preserved", "uncommitted", "RES-002 branch "+demandBranch+" would be preserved", "not in main")
	if err := os.Remove(filepath.Join(worktree, "notes.txt")); err != nil {
		t.Fatalf("remove the untracked file: %v", err)
	}
	// The gate judges the resource being removed: the clean, published worktree goes even though
	// the branch of the same demand still holds commits that are not in main.
	project.Run("workspace", "worktree", "remove", "RES-001").Expect(t, exitSuccess, "RES-001 worktree "+demandWorktree+" removed")
	project.Run("workspace", "cleanup").Expect(t, exitSuccess, "RES-002 branch "+demandBranch+" preserved", "not in main")
	if project.Exists(demandWorktree) {
		t.Fatal("the clean and published worktree was not removed")
	}
	if !strings.Contains(project.Git("branch", "--list", demandBranch), demandBranch) {
		t.Fatal("the unmerged branch was deleted")
	}
}

func TestWorktreeRemoveAfterTheBranchIsMerged(t *testing.T) {
	fixture := newWorkspaceFixture(t)
	project := fixture.project
	fixture.demand("worktrees.strategy", "per-demand", "pull-request.required", "false", "engineering.delivery-target", "verified")
	project.Must("workspace", "worktree", "create")
	project.Must("evidence", "attest", "AC-001", "--task", taskIdentifier, "--observation", "nothing to change")
	project.Must("task", "verify", taskIdentifier)
	project.Must("task", "complete", taskIdentifier)
	project.Must("demand", "advance")
	project.Must("demand", "verify")
	project.Must("demand", "advance")
	project.Run("workspace", "delivery").Expect(t, exitSuccess, "reached=true")

	project.Run("workspace", "worktree", "remove", demandWorktree, "--dry-run").Expect(t, exitSuccess, "dry run", "RES-001 worktree "+demandWorktree+" would be removed")
	project.Run("workspace", "worktree", "remove", demandWorktree).Expect(t, exitSuccess, "RES-001 worktree "+demandWorktree+" removed")
	if project.Exists(demandWorktree) {
		t.Fatal("the worktree is still there")
	}
	project.Run("workspace", "cleanup").Expect(t, exitSuccess, "RES-002 branch "+demandBranch+" removed")
	if strings.Contains(project.Git("branch", "--list", demandBranch), demandBranch) {
		t.Fatal("the merged branch of the runtime was not deleted")
	}
	project.Run("workspace", "resources", "--include-removed").Expect(t, exitSuccess, "RES-001 worktree "+demandWorktree+" [removed", "RES-002 branch "+demandBranch+" [removed")
}

func TestSynchronizationFastForwardsAndStopsOnConflict(t *testing.T) {
	fixture := newWorkspaceFixture(t)
	project := fixture.project
	original := project.Read(testsupport.SourceFile)
	fixture.pushFromClone(strings.Replace(original, "first + second", "first + second + 0", 1))
	project.Run("workspace", "sync").Expect(t, exitSuccess, "fetched origin", "main fast-forwarded")
	if project.Git("rev-parse", "main") != project.Git("rev-parse", "origin/main") {
		t.Fatal("main was not fast forwarded to origin/main")
	}

	fixture.demand()
	project.Run("workspace", "branch", "create").Expect(t, exitSuccess, "created the branch "+demandBranch, "RES-001 branch")
	project.Write(testsupport.SourceFile, strings.Replace(project.Read(testsupport.SourceFile), "first + second + 0", "first + second + 1", 1))
	project.Git("commit", "--quiet", "--all", "--message", "feat: local change")
	fixture.pushFromClone(strings.Replace(project.Read(testsupport.SourceFile), "first + second + 1", "first + second + 2", 1))
	before := project.Git("rev-parse", "HEAD")

	project.Run("workspace", "sync", "--update").Expect(t, exitBlocked, "SYNCHRONIZATION_CONFLICT", demandBranch+" conflict")
	if project.Git("rev-parse", "HEAD") != before {
		t.Fatal("the conflict changed the branch")
	}
	if project.Git("status", "--porcelain", "--untracked-files=no") != "" {
		t.Fatal("the conflict left the working tree changed")
	}
	if project.Git("rev-parse", "main") != project.Git("rev-parse", "origin/main") {
		t.Fatal("main, which is not checked out, was not fast forwarded")
	}
}

func TestHookSyncCoexistsWithExistingHooks(t *testing.T) {
	fixture := newWorkspaceFixture(t)
	project := fixture.project
	hooks := project.Path(".git/hooks")
	writeHook(t, filepath.Join(hooks, "pre-commit"), existingHook)
	writeHook(t, filepath.Join(hooks, "pre-push"), "#!/usr/bin/env python3\nprint('pushed')\n")

	project.Run("hook", "sync", "--dry-run").Expect(t, exitSuccess, "dry run, nothing was written", "pre-commit -> git.pre-commit chained", "commit-msg -> git.commit-message installed")
	if _, err := os.Stat(filepath.Join(hooks, "commit-msg")); err == nil {
		t.Fatal("the dry run wrote a hook")
	}
	project.Run("hook", "sync").Expect(t, exitSuccess, "pre-commit -> git.pre-commit chained", "commit-msg -> git.commit-message installed", "pre-push -> git.pre-push occupied", "not a shell script")
	chained := readFile(t, filepath.Join(hooks, "pre-commit"))
	if !strings.Contains(chained, "kept by the project") || !strings.Contains(chained, "hook run git.pre-commit") {
		t.Fatalf("the existing hook was not kept and chained:\n%s", chained)
	}
	if readFile(t, filepath.Join(hooks, "pre-push")) != "#!/usr/bin/env python3\nprint('pushed')\n" {
		t.Fatal("a hook that is not a shell script was edited")
	}
	if !strings.Contains(readFile(t, filepath.Join(hooks, "commit-msg")), "hook run git.commit-message --payload \"message-file=$1\"") {
		t.Fatal("the commit message hook does not hand over the message file")
	}
	project.Run("hook", "sync").Expect(t, exitSuccess, "pre-commit -> git.pre-commit current", "commit-msg -> git.commit-message current")

	writeHook(t, filepath.Join(hooks, "commit-msg"), readFile(t, filepath.Join(hooks, "commit-msg"))+"echo edited by hand\n")
	project.Run("hook", "sync").Expect(t, exitSuccess, "commit-msg -> git.commit-message modified")
}

func TestHookSyncWithHuskyNeedsConsent(t *testing.T) {
	fixture := newWorkspaceFixture(t)
	project := fixture.project
	project.Write(".husky/_/husky.sh", "# generated by husky\n")
	project.Git("config", "core.hooksPath", ".husky/_")
	project.Run("hook", "sync").Expect(t, exitSuccess, "husky", "core.hooksPath", "pre-commit -> git.pre-commit occupied", "asdd hook sync --chain")
	if project.Exists(".husky/pre-commit") {
		t.Fatal("a hook of the project was created without consent")
	}
	project.Run("hook", "sync", "--chain").Expect(t, exitSuccess, "pre-commit -> git.pre-commit installed", "created for husky")
	if !strings.Contains(project.Read(".husky/pre-commit"), "hook run git.pre-commit") {
		t.Fatal("the husky hook does not call the runtime")
	}
}

func TestTaskCommitStaysInsideTheWriteScopeAndRunsHooks(t *testing.T) {
	fixture := newWorkspaceFixture(t)
	project := fixture.project
	project.FastPathDemand("C1")
	project.WriteTaskGraph(demandIdentifier, testsupport.TaskFixture{ID: taskIdentifier, WriteScope: []string{testsupport.SourceFile}})
	project.Must("task", "start", taskIdentifier)
	writeHook(t, project.Path(".git/hooks/pre-commit"), existingHook)
	project.Write(testsupport.SourceFile, strings.Replace(project.Read(testsupport.SourceFile), "first + second", "second + first", 1))
	project.Write(testsupport.VerdictFile, "ok, changed outside the scope\n")

	project.Run("capability", "run", "task.commit", "--task", taskIdentifier, "--payload", "message=fix: swap the operands").Expect(t, exitBlocked, "the branch main is protected")
	project.Run("workspace", "branch", "create").Expect(t, exitSuccess, "the working tree is now on "+demandBranch)
	project.Run("capability", "run", "task.commit", "--task", taskIdentifier, "--payload", "message=fix: swap the operands").Expect(t, exitSuccess, "committed", "1 files")
	if files := project.Git("show", "--name-only", "--format=", "HEAD"); files != testsupport.SourceFile {
		t.Fatalf("the commit holds %q, expected only the file of the write scope", files)
	}
	if subject := project.Git("log", "-1", "--format=%s"); !strings.Contains(subject, "swap the operands") {
		t.Fatalf("the commit message is %q", subject)
	}
	if !strings.Contains(project.Git("status", "--porcelain"), testsupport.VerdictFile) {
		t.Fatal("the file outside the write scope was committed")
	}
	if !project.Exists(".git/existing-hook-ran") {
		t.Fatal("the commit bypassed the hooks of the repository")
	}
}

func TestProtectedBranchGuard(t *testing.T) {
	fixture := newWorkspaceFixture(t)
	project := fixture.project
	fixture.demand()
	refused := project.Run("capability", "run", "guard.protected-branch", "--payload", "branch=main")
	if refused.ExitCode == exitSuccess || !strings.Contains(refused.Combined(), "the branch main is protected") {
		t.Fatalf("a push to main was not refused:\n%s", refused.Combined())
	}
	project.Run("capability", "run", "guard.protected-branch", "--payload", "branch=feature/x").Expect(t, exitSuccess, "not protected: feature/x")
	pushed := project.Run("capability", "run", "guard.protected-branch", "--payload", "refs=refs/heads/x 1111 refs/heads/main 2222")
	if pushed.ExitCode == exitSuccess {
		t.Fatalf("a push hook updating main was not refused:\n%s", pushed.Combined())
	}
}

func TestDeliveryThroughAPullRequestOfTheProvider(t *testing.T) {
	fixture := newWorkspaceFixture(t)
	project := fixture.project
	fixture.demand("worktrees.strategy", "per-demand", "pull-request.required", "true", "engineering.delivery-target", "merged")
	project.Must("workspace", "worktree", "create")
	project.Must("evidence", "attest", "AC-001", "--task", taskIdentifier, "--observation", "nothing to change")
	project.Must("task", "verify", taskIdentifier)
	project.Must("task", "complete", taskIdentifier)
	project.Must("demand", "advance")
	project.Must("demand", "verify")
	project.Must("demand", "advance")
	worktree := project.Path(demandWorktree)
	runGit(t, worktree, "push", "--quiet", "--set-upstream", "origin", demandBranch)

	project.Run("workspace", "delivery").Expect(t, exitBlocked, "DELIVERY_WAITING", "no pull request exists for the branch "+demandBranch)
	view := filepath.Join(t.TempDir(), "view.json")
	head := runGit(t, worktree, "rev-parse", "HEAD")
	document := `{"number":7,"state":"OPEN","url":"https://example.invalid/7","headRefOid":"` + head + `","baseRefName":"main","isDraft":false,` +
		`"reviewDecision":"APPROVED","latestReviews":[{"state":"APPROVED"}],"statusCheckRollup":[{"__typename":"CheckRun","name":"ci","status":"COMPLETED","conclusion":"SUCCESS"}],"mergeCommit":null}`
	if err := os.WriteFile(view, []byte(document), 0o644); err != nil {
		t.Fatalf("write the pull request: %v", err)
	}
	t.Setenv("FAKE_PROVIDER_VIEW", view)
	project.Run("workspace", "delivery").Expect(t, exitBlocked, "moved verified -> ready-for-review", "moved ready-for-review -> awaiting-checks", "moved awaiting-checks -> merge-ready", "not merged into main")
	project.Run("capability", "run", "guard.merge-authorized").Expect(t, exitBlocked, "governance reserves the merge to the owner")
}

func writeHook(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create the hooks directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatalf("write the hook %s: %v", path, err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(content)
}

func TestResourceRegisterReleaseAndAdoption(t *testing.T) {
	fixture := newWorkspaceFixture(t)
	project := fixture.project
	project.FastPathDemand("C1")
	scratch := t.TempDir()
	project.Run("resource", "register", "--kind", "temporary-directory", "--location", scratch, "--reason", "benchmark output").Expect(t, exitSuccess, "RES-001 temporary-directory", "[active, adopted, owner DEMAND-001]")
	project.Run("resource", "register", "--kind", "spaceship", "--location", scratch).Expect(t, exitUsage, "unknown kind of resource")
	project.Run("resource", "release", "RES-001", "--removed").Expect(t, exitBlocked, "still exists")
	if err := os.Remove(scratch); err != nil {
		t.Fatalf("remove the directory: %v", err)
	}
	project.Must("task", "start", taskIdentifier)
	project.Run("resource", "release", "RES-001").Expect(t, exitBlocked, "WORKSPACE_UNSAFE", "no-active-lease")
	project.Must("task", "block", taskIdentifier, "--reason", "waiting")
	project.Run("resource", "release", "RES-001").Expect(t, exitSuccess, "RES-001 temporary-directory", "[removed")
	project.Run("workspace", "resources").Expect(t, exitSuccess, "no registered resources")

	adopted := filepath.Join(t.TempDir(), "adopted")
	project.Git("worktree", "add", "--quiet", "-b", "feature/adopted", adopted)
	project.Run("workspace", "worktree", "adopt", adopted, "--demand", demandIdentifier).Expect(t, exitSuccess, "worktree", "adopted, owner DEMAND-001")
	project.Run("workspace", "worktree", "adopt", adopted).Expect(t, exitBlocked)
	project.Run("workspace", "worktree", "list").Expect(t, exitSuccess, "feature/adopted [RES-002 DEMAND-001 active]")
}
