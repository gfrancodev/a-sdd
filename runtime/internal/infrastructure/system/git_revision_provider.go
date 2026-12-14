package system

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	gitExecutable            = "git"
	gitTimeout               = 2 * time.Minute
	stateDirectory           = ".sdd"
	excludeStatePath         = ":(exclude).sdd"
	noHead                   = "none"
	indexEnvironment         = "GIT_INDEX_FILE"
	temporaryIndexName       = "asdd-index-*"
	temporaryIndexPermission = 0o600
	maximumHashedBytes       = 8 << 20
	fallbackTreeMarker       = "content-"
	detachedBranchLabel      = "detached"
)

// ignoredDirectories are skipped when the project is not a Git repository.
var ignoredDirectories = map[string]bool{".sdd": true, ".git": true, "node_modules": true, "vendor": true, "dist": true, "build": true, "target": true, ".venv": true, ".next": true, "__pycache__": true}

// GitRevisionProvider identifies the content of the working tree. With Git it writes the
// working tree into a temporary index and uses the tree identifier, so the identity depends
// only on content, never on whether it was committed. The state directory is excluded.
type GitRevisionProvider struct {
	root   string
	runner interfaces.ProcessRunner
}

// NewGitRevisionProvider creates the provider for a project root.
func NewGitRevisionProvider(root string, runner interfaces.ProcessRunner) *GitRevisionProvider {
	return &GitRevisionProvider{root: root, runner: runner}
}

// Repository reports whether the project root is inside a Git work tree.
func (p *GitRevisionProvider) Repository(ctx context.Context) bool {
	output, code := p.git(ctx, nil, "rev-parse", "--is-inside-work-tree")
	return code == 0 && strings.TrimSpace(output) == "true"
}

// Current returns the identity of the working tree.
func (p *GitRevisionProvider) Current(ctx context.Context) (entities.Revision, error) {
	if !p.runner.Available(gitExecutable) || !p.Repository(ctx) {
		return p.contentRevision()
	}
	head, code := p.git(ctx, nil, "rev-parse", "--verify", "--quiet", "HEAD")
	revision := entities.Revision{Head: strings.TrimSpace(head)}
	if code != 0 {
		revision.Head = noHead
	}
	branch, code := p.git(ctx, nil, "symbolic-ref", "--quiet", "--short", "HEAD")
	revision.Branch = strings.TrimSpace(branch)
	if code != 0 {
		revision.Branch = detachedBranchLabel
	}
	status, _ := p.git(ctx, nil, "status", "--porcelain", "--", ".", excludeStatePath)
	revision.Clean = strings.TrimSpace(status) == ""
	tree, err := p.workingTree(ctx, revision.Head)
	revision.Tree = tree
	return revision, err
}

// ChangedFiles lists the files whose content differs from a tree.
func (p *GitRevisionProvider) ChangedFiles(ctx context.Context, sinceTree string) ([]string, error) {
	current, err := p.Current(ctx)
	if err != nil {
		return nil, err
	}
	if sinceTree == "" || sinceTree == current.Tree || strings.HasPrefix(sinceTree, fallbackTreeMarker) {
		return []string{}, nil
	}
	output, code := p.git(ctx, nil, "diff", "--name-only", sinceTree, current.Tree)
	if code != 0 {
		return nil, domainerrors.New(domainerrors.GitFailed, strings.TrimSpace(output))
	}
	return nonEmptyLines(output), nil
}

func (p *GitRevisionProvider) workingTree(ctx context.Context, head string) (string, error) {
	index, err := os.CreateTemp("", temporaryIndexName)
	if err != nil {
		return "", domainerrors.Wrap(domainerrors.GitFailed, err, "temporary index")
	}
	_ = index.Close()
	defer os.Remove(index.Name())
	environment := []string{indexEnvironment + "=" + index.Name()}
	if !p.seedIndex(ctx, index.Name()) {
		_ = os.Remove(index.Name())
		p.readHead(ctx, environment, head)
	}
	if output, code := p.git(ctx, environment, "add", "--all", "--", ".", excludeStatePath); code != 0 {
		return "", domainerrors.New(domainerrors.GitFailed, strings.TrimSpace(output))
	}
	_, _ = p.git(ctx, environment, "rm", "--cached", "-r", "--quiet", "--ignore-unmatch", "--", stateDirectory)
	tree, code := p.git(ctx, environment, "write-tree")
	if code != 0 {
		return "", domainerrors.New(domainerrors.GitFailed, strings.TrimSpace(tree))
	}
	return strings.TrimSpace(tree), nil
}

// seedIndex copies the index of the repository so that unchanged files are not hashed again.
func (p *GitRevisionProvider) seedIndex(ctx context.Context, target string) bool {
	location, code := p.git(ctx, nil, "rev-parse", "--path-format=absolute", "--git-path", "index")
	if code != 0 {
		return false
	}
	content, err := os.ReadFile(strings.TrimSpace(location))
	if err != nil {
		return false
	}
	return os.WriteFile(target, content, temporaryIndexPermission) == nil
}

func (p *GitRevisionProvider) readHead(ctx context.Context, environment []string, head string) {
	if head == noHead {
		return
	}
	_, _ = p.git(ctx, environment, "read-tree", head)
}

func (p *GitRevisionProvider) git(ctx context.Context, environment []string, arguments ...string) (string, int) {
	result, err := p.runner.Run(ctx, interfaces.ProcessRequest{Command: append([]string{gitExecutable, "-C", p.root}, arguments...), Environment: environment, Timeout: gitTimeout})
	if err != nil {
		return err.Error(), result.ExitCode
	}
	return string(result.Output), result.ExitCode
}

func (p *GitRevisionProvider) contentRevision() (entities.Revision, error) {
	digest := sha256.New()
	paths := []string{}
	err := filepath.WalkDir(p.root, func(path string, entry fs.DirEntry, walkError error) error {
		if walkError != nil {
			return nil
		}
		if entry.IsDir() && ignoredDirectories[entry.Name()] {
			return filepath.SkipDir
		}
		if entry.Type().IsRegular() {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return entities.Revision{}, domainerrors.Wrap(domainerrors.ResourceUnreadable, err, p.root)
	}
	sort.Strings(paths)
	for _, path := range paths {
		relative, _ := filepath.Rel(p.root, path)
		digest.Write([]byte(filepath.ToSlash(relative) + "\x00"))
		info, err := os.Stat(path)
		if err != nil || info.Size() > maximumHashedBytes {
			continue
		}
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		digest.Write(content)
	}
	return entities.Revision{Head: noHead, Tree: fallbackTreeMarker + hex.EncodeToString(digest.Sum(nil))[:40], Branch: "", Clean: false}, nil
}

func nonEmptyLines(text string) []string {
	lines := []string{}
	for _, line := range strings.Split(text, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines
}
