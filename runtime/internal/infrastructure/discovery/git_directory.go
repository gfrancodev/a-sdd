package discovery

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	gitExecutable       = "git"
	gitDirectoryTimeout = 5 * time.Second
	gitDirectoryMarker  = "gitdir:"
	gitCommonFile       = "commondir"
)

// GitDirectory finds the shared Git directory of a linked worktree or a submodule, where
// .git is a file. Detectors read the configuration and the references of the repository there.
type GitDirectory struct {
	root   string
	runner interfaces.ProcessRunner
}

// NewGitDirectory creates the resolver for a project root.
func NewGitDirectory(root string, runner interfaces.ProcessRunner) *GitDirectory {
	return &GitDirectory{root: root, runner: runner}
}

// Common returns the shared Git directory, or an empty text when .git is a plain directory
// or the project is not a repository.
func (g *GitDirectory) Common(ctx context.Context) string {
	info, err := os.Lstat(filepath.Join(g.root, gitDirectoryName))
	if err != nil || info.IsDir() {
		return ""
	}
	if directory := g.asked(ctx); directory != "" {
		return directory
	}
	return g.declared()
}

func (g *GitDirectory) asked(ctx context.Context) string {
	if !g.runner.Available(gitExecutable) {
		return ""
	}
	result, err := g.runner.Run(ctx, interfaces.ProcessRequest{Command: []string{gitExecutable, "-C", g.root, "rev-parse", "--git-common-dir"}, Timeout: gitDirectoryTimeout})
	if err != nil || result.ExitCode != 0 {
		return ""
	}
	return existingDirectory(g.root, strings.TrimSpace(string(result.Output)))
}

// declared reads the pointer file itself, for a machine where Git cannot be run.
func (g *GitDirectory) declared() string {
	content, err := os.ReadFile(filepath.Join(g.root, gitDirectoryName))
	if err != nil {
		return ""
	}
	pointer := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(content)), gitDirectoryMarker))
	private := existingDirectory(g.root, pointer)
	if private == "" {
		return ""
	}
	shared, err := os.ReadFile(filepath.Join(private, gitCommonFile))
	if err != nil {
		return private
	}
	if common := existingDirectory(private, strings.TrimSpace(string(shared))); common != "" {
		return common
	}
	return private
}

func existingDirectory(base string, location string) string {
	if location == "" {
		return ""
	}
	if !filepath.IsAbs(location) {
		location = filepath.Join(base, location)
	}
	info, err := os.Stat(location)
	if err != nil || !info.IsDir() {
		return ""
	}
	return filepath.Clean(location)
}
