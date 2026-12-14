package system

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	evaluationFixtureRoot    = "evals/fixtures/"
	evaluationFixtureSuffix  = ".fixture"
	evaluationTemporaryName  = "asdd-eval-"
	evaluationProjectName    = "project"
	evaluationHomeName       = "home"
	evaluationToolsName      = "bin"
	evaluationPathVariable   = "PATH"
	evaluationRuntimeCommand = "asdd"
	evaluationGitCommand     = "git"
	evaluationAgentName      = "evaluator"
	evaluationDirectoryMode  = 0o755
	evaluationFileMode       = 0o644
	evaluationGitIdentity    = "A-SDD evaluation"
	evaluationGitAddress     = "evaluation@asdd.invalid"
)

// evaluationRepositorySetup turns the copy of a fixture into a repository with one commit.
var evaluationRepositorySetup = [][]string{
	{evaluationGitCommand, "init", "--quiet", "--initial-branch", "main"},
	{evaluationGitCommand, "add", "--all"},
	{evaluationGitCommand, "commit", "--quiet", "--message", "fixture"},
}

// EvaluationSandbox copies fixtures of the plugin into disposable directories.
type EvaluationSandbox struct {
	resources  interfaces.ResourceStore
	runner     interfaces.ProcessRunner
	executable string
	pluginRoot string
}

// NewEvaluationSandbox creates the sandbox. The plugin root is empty when the sources are embedded.
func NewEvaluationSandbox(resources interfaces.ResourceStore, runner interfaces.ProcessRunner, executable string, pluginRoot string) *EvaluationSandbox {
	return &EvaluationSandbox{resources: resources, runner: runner, executable: executable, pluginRoot: pluginRoot}
}

// Open copies a fixture into a new directory and commits it to a new repository.
func (s *EvaluationSandbox) Open(ctx context.Context, fixture string) (interfaces.EvaluationWorkspace, error) {
	source := evaluationFixtureRoot + fixture
	if _, err := fs.Stat(s.resources.FileSystem(), source); err != nil {
		return nil, domainerrors.New(domainerrors.EvalFixtureMissing, fixture)
	}
	root, err := os.MkdirTemp("", evaluationTemporaryName)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.ResourceUnreadable, err, "the evaluation directory cannot be created")
	}
	workspace := &evaluationWorkspace{sandbox: s, root: root, project: filepath.Join(root, evaluationProjectName), home: filepath.Join(root, evaluationHomeName), tools: filepath.Join(root, evaluationToolsName)}
	if err := workspace.materialize(ctx, source); err != nil {
		_ = workspace.Close()
		return nil, err
	}
	return workspace, nil
}

type evaluationWorkspace struct {
	sandbox *EvaluationSandbox
	root    string
	project string
	home    string
	tools   string
}

// Run executes one command of a scenario. Only the runtime itself and Git are allowed.
func (w *evaluationWorkspace) Run(ctx context.Context, command []string, input string) (int, string, error) {
	resolved, err := w.resolve(command)
	if err != nil {
		return 0, "", err
	}
	result, err := w.sandbox.runner.Run(ctx, interfaces.ProcessRequest{Command: resolved, Directory: w.project, Environment: w.environment(), Input: []byte(input)})
	if err != nil && !result.Started {
		return result.ExitCode, string(result.Output), err
	}
	return result.ExitCode, string(result.Output), nil
}

// Hand runs a harness command in the copy, with the same isolation. The agent finds this same
// binary as asdd first on its search path.
func (w *evaluationWorkspace) Hand(ctx context.Context, command []string) (int, string, error) {
	environment := append(w.environment(), evaluationPathVariable+"="+w.tools+string(os.PathListSeparator)+os.Getenv(evaluationPathVariable))
	result, err := w.sandbox.runner.Run(ctx, interfaces.ProcessRequest{Command: command, Directory: w.project, Environment: environment})
	if err != nil && !result.Started {
		return result.ExitCode, string(result.Output), err
	}
	return result.ExitCode, string(result.Output), nil
}

// Close removes the copy.
func (w *evaluationWorkspace) Close() error {
	return os.RemoveAll(w.root)
}

func (w *evaluationWorkspace) resolve(command []string) ([]string, error) {
	if len(command) == 0 {
		return nil, domainerrors.New(domainerrors.EvalCommandRefused, "the step has no command")
	}
	if command[0] == evaluationRuntimeCommand {
		return append([]string{w.sandbox.executable}, command[1:]...), nil
	}
	if command[0] == evaluationGitCommand {
		return command, nil
	}
	return nil, domainerrors.New(domainerrors.EvalCommandRefused, command[0]+": a scenario runs only asdd and git")
}

func (w *evaluationWorkspace) environment() []string {
	environment := []string{
		"ASDD_HOME=" + w.home,
		"ASDD_PROJECT_ROOT=" + w.project,
		"ASDD_AGENT=" + evaluationAgentName,
		"ASDD_EVALUATION_RUNTIME=" + w.sandbox.executable,
		"GIT_CONFIG_GLOBAL=" + filepath.Join(w.home, "gitconfig"),
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=" + evaluationGitIdentity,
		"GIT_AUTHOR_EMAIL=" + evaluationGitAddress,
		"GIT_COMMITTER_NAME=" + evaluationGitIdentity,
		"GIT_COMMITTER_EMAIL=" + evaluationGitAddress,
		"GIT_AUTHOR_DATE=2026-01-01T00:00:00Z",
		"GIT_COMMITTER_DATE=2026-01-01T00:00:00Z",
	}
	if w.sandbox.pluginRoot != "" {
		environment = append(environment, "ASDD_PLUGIN_ROOT="+w.sandbox.pluginRoot)
	}
	return environment
}

func (w *evaluationWorkspace) materialize(ctx context.Context, source string) error {
	for _, directory := range []string{w.project, w.home, w.tools} {
		if err := os.MkdirAll(directory, evaluationDirectoryMode); err != nil {
			return domainerrors.Wrap(domainerrors.ResourceUnreadable, err, directory)
		}
	}
	// A system that refuses the link still plays the scenarios: the variable names the binary.
	_ = os.Symlink(w.sandbox.executable, filepath.Join(w.tools, evaluationRuntimeCommand))
	if err := w.copy(source); err != nil {
		return err
	}
	for _, command := range evaluationRepositorySetup {
		result, err := w.sandbox.runner.Run(ctx, interfaces.ProcessRequest{Command: command, Directory: w.project, Environment: w.environment()})
		if err != nil || result.ExitCode != 0 {
			return domainerrors.New(domainerrors.EvalFixtureMissing, strings.Join(command, " ")+": "+string(result.Output))
		}
	}
	return nil
}

// copy writes the files of the fixture. A file stored as name.fixture is written as name, so that
// the fixture can hold files the plugin must not treat as its own sources.
func (w *evaluationWorkspace) copy(source string) error {
	files := w.sandbox.resources.FileSystem()
	return fs.WalkDir(files, source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return domainerrors.Wrap(domainerrors.ResourceUnreadable, err, path)
		}
		relative := strings.TrimPrefix(strings.TrimPrefix(path, source), "/")
		target := filepath.Join(w.project, filepath.FromSlash(strings.TrimSuffix(relative, evaluationFixtureSuffix)))
		if entry.IsDir() {
			return os.MkdirAll(target, evaluationDirectoryMode)
		}
		content, err := fs.ReadFile(files, path)
		if err != nil {
			return domainerrors.Wrap(domainerrors.ResourceUnreadable, err, path)
		}
		return os.WriteFile(target, content, evaluationFileMode)
	})
}
