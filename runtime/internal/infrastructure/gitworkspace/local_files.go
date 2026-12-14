package gitworkspace

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"syscall"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	hookPermission      = 0o755
	temporaryHookSuffix = ".asdd-new"
	windowsSystem       = "windows"
	fallbackRuntimeName = "asdd"
)

// HookFiles reads and writes the hook files of Git and knows where the runtime executable is.
type HookFiles struct{}

// NewHookFiles creates the adapter.
func NewHookFiles() *HookFiles { return &HookFiles{} }

// Read returns the content of a hook file and whether it exists.
func (HookFiles) Read(_ context.Context, path string) (string, bool, error) {
	content, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, domainerrors.Wrap(domainerrors.GitFailed, err, path)
	}
	return string(content), true, nil
}

// Write replaces a hook file through a temporary file in the same directory and makes it executable.
func (HookFiles) Write(_ context.Context, path string, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), directoryPermission); err != nil {
		return domainerrors.Wrap(domainerrors.GitFailed, err, path)
	}
	temporary := path + temporaryHookSuffix
	if err := os.WriteFile(temporary, []byte(content), hookPermission); err != nil {
		return domainerrors.Wrap(domainerrors.GitFailed, err, path)
	}
	if err := os.Chmod(temporary, hookPermission); err != nil {
		return domainerrors.Wrap(domainerrors.GitFailed, err, path)
	}
	if err := os.Rename(temporary, path); err != nil {
		return domainerrors.Wrap(domainerrors.GitFailed, err, path)
	}
	return nil
}

// Runtime returns the absolute path of the running executable, which the hooks call.
func (HookFiles) Runtime() string {
	executable, err := os.Executable()
	if err != nil {
		return fallbackRuntimeName
	}
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return executable
	}
	return resolved
}

// LocalInspector tells whether a local resource still exists. It never changes one.
type LocalInspector struct{}

// NewLocalInspector creates the adapter.
func NewLocalInspector() *LocalInspector { return &LocalInspector{} }

// PathExists reports whether a file or directory exists.
func (LocalInspector) PathExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// Canonical returns the absolute path with symbolic links resolved. A path that does not
// exist yet is resolved up to its closest existing ancestor.
func (i LocalInspector) Canonical(path string) string {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err == nil {
		return resolved
	}
	parent := filepath.Dir(absolute)
	if parent == absolute {
		return absolute
	}
	return filepath.Join(i.Canonical(parent), filepath.Base(absolute))
}

// ProcessAlive reports whether a process identifier is running. The process is not signalled:
// the null signal only asks the system whether it exists.
func (LocalInspector) ProcessAlive(processID int) bool {
	if processID <= 0 {
		return false
	}
	process, err := os.FindProcess(processID)
	if err != nil {
		return false
	}
	if runtime.GOOS == windowsSystem {
		_ = process.Release()
		return true
	}
	err = process.Signal(syscall.Signal(0))
	return err == nil || errors.Is(err, syscall.EPERM)
}
