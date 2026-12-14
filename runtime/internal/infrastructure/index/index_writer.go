package index

import (
	"context"
	"path/filepath"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/resources"
)

// DirectoryWriter stores the generated index file in a plugin root on disk. With an empty
// root the plugin is embedded in the binary and nothing can be written.
type DirectoryWriter struct {
	root string
}

// NewDirectoryWriter creates the writer for a plugin root, empty when the plugin is embedded.
func NewDirectoryWriter(root string) *DirectoryWriter {
	return &DirectoryWriter{root: root}
}

// Writable reports whether the plugin sources are a directory that can be written.
func (w *DirectoryWriter) Writable() bool { return w.root != "" }

// Write replaces the index file atomically and returns where it was written.
func (w *DirectoryWriter) Write(ctx context.Context, path string, content []byte) (string, error) {
	if !w.Writable() {
		return "", domainerrors.New(domainerrors.ArgumentInvalid, "the plugin is embedded in the binary: pass --plugin-root with the directory of the plugin sources")
	}
	if err := resources.NewDirectoryWorkspace(w.root).Write(ctx, path, content); err != nil {
		return "", err
	}
	return filepath.Join(w.root, path), nil
}
