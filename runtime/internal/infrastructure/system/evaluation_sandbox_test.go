package system_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/resources"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/system"
)

func evaluationPlugin(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"evals/fixtures/sample/README.md":                "# Sample\n",
		"evals/fixtures/sample/greet/greeting.txt":       "Hello\n",
		"evals/fixtures/sample/.sdd/project.xml.fixture": "<project/>\n",
		"evals/fixtures/sample/go.mod.fixture":           "module sample\n",
	}
	for path, content := range files {
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestEvaluationSandboxOpenCommitsACopyOfTheFixture(t *testing.T) {
	root := evaluationPlugin(t)
	sandbox := system.NewEvaluationSandbox(resources.NewDirectoryStore(root), system.NewProcessRunner(), "asdd-under-test", root)

	workspace, err := sandbox.Open(context.Background(), "sample")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = workspace.Close() })

	exitCode, tracked, err := workspace.Run(context.Background(), []string{"git", "ls-files"}, "")
	if err != nil || exitCode != 0 {
		t.Fatalf("git ls-files: exit %d, %v, %s", exitCode, err, tracked)
	}
	for _, expected := range []string{".sdd/project.xml", "go.mod", "greet/greeting.txt", "README.md"} {
		if !strings.Contains(tracked, expected+"\n") {
			t.Errorf("expected %s to be tracked, got:\n%s", expected, tracked)
		}
	}
	if strings.Contains(tracked, ".fixture") {
		t.Errorf("the fixture suffix must be removed, got:\n%s", tracked)
	}
	exitCode, status, _ := workspace.Run(context.Background(), []string{"git", "status", "--porcelain"}, "")
	if exitCode != 0 || strings.TrimSpace(status) != "" {
		t.Errorf("expected a clean repository with one commit, got exit %d and %q", exitCode, status)
	}
	exitCode, author, _ := workspace.Run(context.Background(), []string{"git", "log", "--format=%an <%ae>"}, "")
	if exitCode != 0 || strings.TrimSpace(author) != "A-SDD evaluation <evaluation@asdd.invalid>" {
		t.Errorf("expected the commit of the evaluation identity, got exit %d and %q", exitCode, author)
	}
}

func TestEvaluationSandboxRunRefusesOtherCommands(t *testing.T) {
	root := evaluationPlugin(t)
	sandbox := system.NewEvaluationSandbox(resources.NewDirectoryStore(root), system.NewProcessRunner(), "asdd-under-test", root)
	workspace, err := sandbox.Open(context.Background(), "sample")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = workspace.Close() })

	for _, command := range [][]string{{"sh", "-c", "echo escaped"}, {"rm", "-rf", "."}, {}} {
		_, output, err := workspace.Run(context.Background(), command, "")
		if !domainerrors.Is(err, domainerrors.EvalCommandRefused) {
			t.Errorf("expected %v to be refused, got %v with output %q", command, err, output)
		}
	}
}

func TestEvaluationSandboxOpenRefusesAnUnknownFixture(t *testing.T) {
	root := evaluationPlugin(t)
	sandbox := system.NewEvaluationSandbox(resources.NewDirectoryStore(root), system.NewProcessRunner(), "asdd-under-test", root)

	_, err := sandbox.Open(context.Background(), "missing")

	if !domainerrors.Is(err, domainerrors.EvalFixtureMissing) {
		t.Fatalf("expected the missing fixture to be refused, got %v", err)
	}
}

func TestEvaluationSandboxIsolatesTheRuntimeAndRemovesTheCopy(t *testing.T) {
	root := evaluationPlugin(t)
	sandbox := system.NewEvaluationSandbox(resources.NewDirectoryStore(root), system.NewProcessRunner(), "git", root)
	workspace, err := sandbox.Open(context.Background(), "sample")
	if err != nil {
		t.Fatalf("open: %v", err)
	}

	// The executable under test is git here, so that asdd resolves to a real program.
	exitCode, top, err := workspace.Run(context.Background(), []string{"asdd", "rev-parse", "--show-toplevel"}, "")
	if err != nil || exitCode != 0 {
		t.Fatalf("run: exit %d, %v, %s", exitCode, err, top)
	}
	project := strings.TrimSpace(top)
	if filepath.Base(project) != "project" || strings.HasPrefix(project, root) {
		t.Errorf("expected the command to run inside the disposable copy, got %s", project)
	}
	exitCode, home, _ := workspace.Hand(context.Background(), []string{"git", "config", "--global", "--list", "--show-origin"})
	if exitCode == 0 && strings.TrimSpace(home) != "" {
		t.Errorf("expected no global Git configuration of the machine, got %q", home)
	}
	if err := workspace.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if _, err := os.Stat(project); !os.IsNotExist(err) {
		t.Errorf("expected the copy to be removed, stat says %v", err)
	}
}
