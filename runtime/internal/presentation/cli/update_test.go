package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/testsupport"
)

// TestUpdateWritesEveryInstalledPackageAgain installs two packages in two scopes, damages one
// file, and expects asdd update to restore it in the same scopes while a dry run writes nothing.
func TestUpdateWritesEveryInstalledPackageAgain(t *testing.T) {
	testsupport.Isolate(t)
	directory := t.TempDir()
	expectExit(t, testsupport.RunCommandLine("install", "--target", "grok-build", "--scope", "user", "--dir", directory), exitSuccess)
	expectExit(t, testsupport.RunCommandLine("install", "--target", "claude-code", "--scope", "project", "--dir", directory), exitSuccess)
	damaged := filepath.Join(directory, ".grok", "plugins", "a-sdd", "README.md")
	original, err := os.ReadFile(damaged)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(damaged, []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}

	dryRun := testsupport.RunCommandLine("update", "--dir", directory, "--dry-run")
	expectExit(t, dryRun, exitSuccess)
	expectText(t, dryRun.Stdout, "claude-code (project)", "grok-build (user)", "dry run: true")
	if content, _ := os.ReadFile(damaged); string(content) != "stale" {
		t.Fatalf("a dry run wrote the package")
	}

	updated := testsupport.RunCommandLine("update", "--dir", directory)
	expectExit(t, updated, exitSuccess)
	expectText(t, updated.Stdout, "claude-code (project)", "grok-build (user)", "dry run: false")
	if content, _ := os.ReadFile(damaged); string(content) != string(original) {
		t.Fatalf("the damaged file was not written again")
	}
}

func TestUpdateNeedsADirectoryAndSaysWhenNothingIsInstalled(t *testing.T) {
	testsupport.Isolate(t)
	expectExit(t, testsupport.RunCommandLine("update"), exitUsage)
	empty := testsupport.RunCommandLine("update", "--dir", t.TempDir())
	expectExit(t, empty, exitSuccess)
	expectText(t, empty.Stdout, "no A-SDD package is installed there")
}
