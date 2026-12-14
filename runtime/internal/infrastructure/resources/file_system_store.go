// Package resources reads the plugin sources from the embedded assets or from a plugin root.
package resources

import (
	"context"
	"io/fs"
	"os"
	"sort"
	"strings"

	asdd "github.com/gfrancodev/a-sdd"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/utilities"
)

const (
	originEmbedded = "embedded"
)

// FileSystemStore implements the resource store port over any confined file system.
type FileSystemStore struct {
	origin     string
	fileSystem fs.FS
	glob       utilities.Glob
}

// NewEmbeddedStore serves the sources compiled into the binary.
func NewEmbeddedStore() *FileSystemStore {
	return &FileSystemStore{origin: originEmbedded, fileSystem: asdd.Assets}
}

// NewDirectoryStore serves the sources of a plugin root on disk.
func NewDirectoryStore(root string) *FileSystemStore {
	return &FileSystemStore{origin: root, fileSystem: os.DirFS(root)}
}

// Origin tells where the resources come from.
func (s *FileSystemStore) Origin() string { return s.origin }

// FileSystem exposes the confined file system.
func (s *FileSystemStore) FileSystem() fs.FS { return s.fileSystem }

// Read returns the content of one file.
func (s *FileSystemStore) Read(_ context.Context, path string) ([]byte, error) {
	if !fs.ValidPath(path) {
		return nil, domainerrors.New(domainerrors.ResourcePathForbidden, path)
	}
	content, err := fs.ReadFile(s.fileSystem, path)
	if err == nil {
		return content, nil
	}
	if os.IsNotExist(err) {
		return nil, domainerrors.Wrap(domainerrors.ResourceNotFound, err, path)
	}
	return nil, domainerrors.Wrap(domainerrors.ResourceUnreadable, err, path)
}

// Exists reports whether a file exists.
func (s *FileSystemStore) Exists(_ context.Context, path string) bool {
	if !fs.ValidPath(path) {
		return false
	}
	_, err := fs.Stat(s.fileSystem, path)
	return err == nil
}

// List returns the files that match a glob pattern, sorted by path.
func (s *FileSystemStore) List(_ context.Context, pattern string) ([]string, error) {
	return listFiles(s.fileSystem, s.glob, pattern)
}

// listFiles walks a confined file system and returns the files that match a glob pattern.
func listFiles(fileSystem fs.FS, glob utilities.Glob, pattern string) ([]string, error) {
	found := map[string]bool{}
	for _, alternative := range glob.Expand(pattern) {
		matcher, err := glob.Compile(alternative)
		if err != nil {
			return nil, domainerrors.Wrap(domainerrors.ArgumentInvalid, err, pattern)
		}
		root := glob.StaticPrefix(alternative)
		if _, err := fs.Stat(fileSystem, root); err != nil {
			continue
		}
		walkError := fs.WalkDir(fileSystem, root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() && strings.HasPrefix(entry.Name(), ".") && path != "." {
				return fs.SkipDir
			}
			if entry.IsDir() || !matcher.MatchString(path) {
				return nil
			}
			found[path] = true
			return nil
		})
		if walkError != nil {
			return nil, domainerrors.Wrap(domainerrors.ResourceUnreadable, walkError, pattern)
		}
	}
	matches := make([]string, 0, len(found))
	for path := range found {
		matches = append(matches, path)
	}
	sort.Strings(matches)
	return matches, nil
}
