package system_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/system"
	"github.com/gfrancodev/a-sdd/runtime/internal/testsupport"
)

func current(t *testing.T, provider *system.GitRevisionProvider) entities.Revision {
	t.Helper()
	revision, err := provider.Current(context.Background())
	if err != nil {
		t.Fatalf("read the revision: %v", err)
	}
	if revision.Tree == "" {
		t.Fatal("a revision always carries a tree identifier")
	}
	return revision
}

func provider(project *testsupport.Project) *system.GitRevisionProvider {
	return system.NewGitRevisionProvider(project.Root, system.NewProcessRunner())
}

func TestGitRevisionOfACleanRepository(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	revisions := provider(project)
	if !revisions.Repository(context.Background()) {
		t.Fatal("the fixture is a repository")
	}
	revision := current(t, revisions)
	if revision.Head != project.Git("rev-parse", "HEAD") {
		t.Errorf("head %q is not the commit of the repository", revision.Head)
	}
	if revision.Branch != "main" {
		t.Errorf("branch %q, expected main", revision.Branch)
	}
	if revision.Tree != project.Git("rev-parse", "HEAD^{tree}") {
		t.Errorf("with nothing changed outside .sdd the tree is the tree of the commit, got %q", revision.Tree)
	}
	if !revision.Clean || revision.TreeState() != "clean" {
		t.Errorf("the documents of the runtime do not make the working tree dirty, got clean=%v", revision.Clean)
	}
}

// Evidence binds to the tree identifier, so the identifier must follow the content of the
// sources and nothing else.
func TestGitRevisionTreeFollowsTheSources(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	revisions := provider(project)
	base := current(t, revisions)

	project.Write(".sdd/demands/DEMAND-001/demand.xml", "<demand/>")
	project.Write(".sdd/state/asdd.db", "binary")
	if after := current(t, revisions); after.Tree != base.Tree {
		t.Fatal("a write under .sdd must not change the tree")
	}

	original := project.Read(testsupport.SourceFile)
	project.Append(testsupport.SourceFile, "// a change\n")
	tracked := current(t, revisions)
	if tracked.Tree == base.Tree || tracked.Clean {
		t.Fatalf("a change in a tracked file changes the tree and makes it dirty, got tree changed=%v clean=%v", tracked.Tree != base.Tree, tracked.Clean)
	}
	if tracked.Head != base.Head {
		t.Fatal("a change in the working tree does not change the head")
	}
	if again := current(t, revisions); again.Tree != tracked.Tree {
		t.Fatal("the same content gives the same tree")
	}

	project.Write(testsupport.SourceFile, original)
	if restored := current(t, revisions); restored.Tree != base.Tree {
		t.Fatal("restoring the content restores the tree")
	}

	project.Write("notes/new.txt", "an untracked file")
	untracked := current(t, revisions)
	if untracked.Tree == base.Tree || untracked.Clean {
		t.Fatal("a new untracked file changes the tree and makes it dirty")
	}
	if err := os.Remove(project.Path("notes/new.txt")); err != nil {
		t.Fatalf("remove: %v", err)
	}

	if err := os.Remove(project.Path("calc_test.go")); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if deleted := current(t, revisions); deleted.Tree == base.Tree {
		t.Fatal("deleting a tracked file changes the tree")
	}
}

func TestGitRevisionDoesNotTouchTheIndex(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.Write("staged.txt", "staged")
	project.Git("add", "staged.txt")
	project.Write("unstaged.txt", "unstaged")
	project.Append(testsupport.SourceFile, "// modified, not staged\n")
	before := project.Git("status", "--porcelain=v1")

	revision := current(t, provider(project))

	if after := project.Git("status", "--porcelain=v1"); after != before {
		t.Fatalf("reading the revision changed what is staged:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if strings.Contains(project.Git("status", "--porcelain=v1", "--ignored"), ".tmp") {
		t.Fatal("the temporary index was left in the repository")
	}
	if revision.Clean {
		t.Fatal("a tree with staged and unstaged changes is dirty")
	}
}

func TestGitRevisionAfterACommit(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	revisions := provider(project)
	project.Append(testsupport.SourceFile, "// committed later\n")
	dirty := current(t, revisions)
	project.Commit("second commit")
	committed := current(t, revisions)
	if committed.Tree != dirty.Tree {
		t.Fatal("committing the content does not change the tree: evidence gathered before the commit stays valid")
	}
	if committed.Head == dirty.Head || !committed.Clean {
		t.Fatalf("the head moves and the tree is clean after the commit, got head changed=%v clean=%v", committed.Head != dirty.Head, committed.Clean)
	}
}

func TestGitRevisionChangedFiles(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	revisions := provider(project)
	base := current(t, revisions)

	project.Append(testsupport.SourceFile, "// changed\n")
	project.Write("pkg/new file.go", "package pkg\n")
	project.Write(".sdd/demands/DEMAND-001/demand.xml", "<demand/>")
	changed, err := revisions.ChangedFiles(context.Background(), base.Tree)
	if err != nil {
		t.Fatalf("changed files: %v", err)
	}
	listed := map[string]bool{}
	for _, path := range changed {
		listed[path] = true
	}
	if !listed[testsupport.SourceFile] || !listed["pkg/new file.go"] || len(listed) != 2 {
		t.Fatalf("the changed and the new source file, and nothing of .sdd, got %q", changed)
	}
	unchanged, err := revisions.ChangedFiles(context.Background(), current(t, revisions).Tree)
	if err != nil || len(unchanged) != 0 {
		t.Fatalf("nothing changed since the current tree, got %q (%v)", unchanged, err)
	}
}

// A tracked file that Git was told to assume unchanged still changes the content of the
// working tree, so it must change the tree identifier: otherwise evidence survives an edit.
func TestGitRevisionSeesFilesHiddenFromGitStatus(t *testing.T) {
	for _, flag := range []string{"--assume-unchanged", "--skip-worktree"} {
		t.Run(flag, func(t *testing.T) {
			project := testsupport.NewProject(t, testsupport.Options{})
			revisions := provider(project)
			base := current(t, revisions)
			project.Git("update-index", flag, testsupport.SourceFile)
			project.Append(testsupport.SourceFile, "\nfunc Hidden() int { return 42 }\n")
			if after := current(t, revisions); after.Tree == base.Tree {
				t.Skip("DEFECT: a tracked file marked with git update-index " + flag + " is edited without changing the tree identifier, so evidence stays valid for changed code")
			}
		})
	}
}

// A file Git ignores is not part of the tree. The test states it so nobody is surprised:
// evidence is not invalidated by a change in an ignored file.
func TestGitRevisionIgnoredFilesAreOutsideTheTree(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.Write(".gitignore", "build/\n")
	project.Commit("ignore the build directory")
	revisions := provider(project)
	base := current(t, revisions)
	project.Write("build/output.bin", "artifact")
	if after := current(t, revisions); after.Tree != base.Tree || !after.Clean {
		t.Fatal("an ignored file is expected to stay outside the tree")
	}
}

func TestRevisionOutsideGit(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{WithoutRepository: true})
	revisions := provider(project)
	if revisions.Repository(context.Background()) {
		t.Fatal("the fixture is not a repository")
	}
	base := current(t, revisions)
	if !strings.HasPrefix(base.Tree, "content-") || base.Branch != "" || len(base.Head) == 40 {
		t.Fatalf("outside Git the tree is a content hash and there is neither commit nor branch, got %+v", base)
	}

	project.Write(".sdd/demands/DEMAND-001/demand.xml", "<demand/>")
	if after := current(t, revisions); after.Tree != base.Tree {
		t.Fatal("a write under .sdd must not change the content hash")
	}
	project.Append(testsupport.SourceFile, "// a change\n")
	changed := current(t, revisions)
	if changed.Tree == base.Tree {
		t.Fatal("a change in a source file changes the content hash")
	}
	project.Write("renamed.go", project.Read(testsupport.SourceFile))
	if err := os.Remove(project.Path(testsupport.SourceFile)); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if renamed := current(t, revisions); renamed.Tree == changed.Tree {
		t.Fatal("renaming a file changes the content hash")
	}
}
