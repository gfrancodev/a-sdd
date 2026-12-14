package resources

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/utilities"
)

const (
	directoryMode = 0o755
	fileMode      = 0o644
)

// DirectoryWorkspace implements the workspace store port over one directory.
// Every operation goes through os.Root, so no path can leave the directory,
// not even through symbolic links.
type DirectoryWorkspace struct {
	root string
	glob utilities.Glob
}

// NewDirectoryWorkspace creates a workspace store. The directory is created on the first write.
func NewDirectoryWorkspace(root string) *DirectoryWorkspace {
	return &DirectoryWorkspace{root: root}
}

// Root returns the absolute path of the root directory.
func (w *DirectoryWorkspace) Root() string { return w.root }

// Read returns the content of one file.
func (w *DirectoryWorkspace) Read(_ context.Context, relativePath string) ([]byte, error) {
	root, err := os.OpenRoot(w.root)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.ResourceNotFound, err, relativePath)
	}
	defer root.Close()
	content, err := root.ReadFile(filepath.FromSlash(relativePath))
	if err == nil {
		return content, nil
	}
	if os.IsNotExist(err) {
		return nil, domainerrors.Wrap(domainerrors.ResourceNotFound, err, relativePath)
	}
	return nil, domainerrors.Wrap(domainerrors.ResourceUnreadable, err, relativePath)
}

// Write replaces a file atomically and creates missing directories.
func (w *DirectoryWorkspace) Write(_ context.Context, relativePath string, content []byte) error {
	if err := os.MkdirAll(w.root, directoryMode); err != nil {
		return domainerrors.Wrap(domainerrors.ResourceWriteFailed, err, w.root)
	}
	root, err := os.OpenRoot(w.root)
	if err != nil {
		return domainerrors.Wrap(domainerrors.ResourceWriteFailed, err, w.root)
	}
	defer root.Close()
	target := filepath.FromSlash(relativePath)
	if err := root.MkdirAll(filepath.Dir(target), directoryMode); err != nil {
		return domainerrors.Wrap(domainerrors.ResourcePathForbidden, err, relativePath)
	}
	temporary := target + ".tmp-" + randomSuffix()
	if err := root.WriteFile(temporary, content, fileMode); err != nil {
		return domainerrors.Wrap(domainerrors.ResourceWriteFailed, err, relativePath)
	}
	if err := root.Rename(temporary, target); err != nil {
		_ = root.Remove(temporary)
		return domainerrors.Wrap(domainerrors.ResourceWriteFailed, err, relativePath)
	}
	return nil
}

// Exists reports whether a file or directory exists.
func (w *DirectoryWorkspace) Exists(_ context.Context, relativePath string) bool {
	root, err := os.OpenRoot(w.root)
	if err != nil {
		return false
	}
	defer root.Close()
	_, err = root.Stat(filepath.FromSlash(relativePath))
	return err == nil
}

// List returns the files that match a glob pattern.
func (w *DirectoryWorkspace) List(_ context.Context, pattern string) ([]string, error) {
	root, err := os.OpenRoot(w.root)
	if err != nil {
		return []string{}, nil
	}
	defer root.Close()
	return listFiles(visibleFileSystem{inner: root.FS()}, w.glob, pattern)
}

// Remove deletes one file.
func (w *DirectoryWorkspace) Remove(_ context.Context, relativePath string) error {
	root, err := os.OpenRoot(w.root)
	if err != nil {
		return domainerrors.Wrap(domainerrors.ResourceNotFound, err, relativePath)
	}
	defer root.Close()
	if err := root.Remove(filepath.FromSlash(relativePath)); err != nil {
		return domainerrors.Wrap(domainerrors.ResourceWriteFailed, err, relativePath)
	}
	return nil
}

func randomSuffix() string {
	buffer := make([]byte, 6)
	_, _ = rand.Read(buffer)
	return hex.EncodeToString(buffer)
}

// visibleFileSystem lets the walker enter the root itself even when its name starts with a dot.
type visibleFileSystem struct {
	inner fs.FS
}

func (v visibleFileSystem) Open(name string) (fs.File, error) {
	return v.inner.Open(path.Clean(name))
}
