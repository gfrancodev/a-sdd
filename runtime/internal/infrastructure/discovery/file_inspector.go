// Package discovery observes the machine and the project for the detectors. It only reads.
package discovery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/gfrancodev/a-sdd/runtime/internal/utilities"
)

const (
	maximumGlobEntries = 20000
	maximumGlobDepth   = 16
	recursiveSegment   = "**"
	anySegment         = "*"
	globMeta           = "*?["
	pathSeparator      = "/"
	homeMarker         = "~"
	homePrefix         = "~/"
	currentDirectory   = "."
	gitDirectoryName   = ".git"
	gitDirectoryPrefix = ".git/"
	fileSystemRoot     = "/"
)

// FileInspector implements the inspector port over one base directory. A project is read
// through os.Root, so no path leaves it, not even through a symbolic link. The home of the
// user is read as it is, and absolute paths are accepted there and nowhere else.
type FileInspector struct {
	base      string
	absolute  bool
	common    func(ctx context.Context) string
	glob      utilities.Glob
	baseOnce  sync.Once
	baseTree  fs.FS
	gitOnce   sync.Once
	gitTree   fs.FS
	outerOnce sync.Once
	outerTree fs.FS
}

// NewProjectInspector creates the inspector of a project. The common function returns the
// shared Git directory when the project is a linked worktree, so that paths under .git
// resolve there; it returns an empty text when .git is a plain directory.
func NewProjectInspector(root string, common func(ctx context.Context) string) *FileInspector {
	return &FileInspector{base: root, common: common}
}

// NewHomeInspector creates the inspector of the machine and harness scopes. Relative paths
// resolve against the home directory and absolute paths are used as they are.
func NewHomeInspector(home string) *FileInspector {
	return &FileInspector{base: home, absolute: true}
}

// globWalk carries the limits of one glob expansion.
type globWalk struct {
	limit  int
	budget int
	found  []string
}

func (w *globWalk) done() bool { return len(w.found) >= w.limit || w.budget <= 0 }

// File reports whether a path is an existing file.
func (i *FileInspector) File(ctx context.Context, location string) bool {
	info, found := i.stat(ctx, location)
	return found && !info.IsDir()
}

// Directory reports whether a path is an existing directory.
func (i *FileInspector) Directory(ctx context.Context, location string) bool {
	info, found := i.stat(ctx, location)
	return found && info.IsDir()
}

// Matches returns the files that match a glob pattern, sorted, at most the limit. A single
// asterisk stays inside one segment, two asterisks cross zero or more directories and a
// brace group lists alternatives. The walk follows the pattern and stops after a budget.
func (i *FileInspector) Matches(ctx context.Context, pattern string, limit int) []string {
	walk := &globWalk{limit: limit, budget: maximumGlobEntries}
	for _, alternative := range i.glob.Expand(filepath.ToSlash(pattern)) {
		tree, display, segments, located := i.anchor(ctx, alternative)
		if located {
			i.descend(tree, currentDirectory, display, segments, 0, walk)
		}
	}
	sort.Strings(walk.found)
	distinct := []string{}
	for index, found := range walk.found {
		if index == 0 || walk.found[index-1] != found {
			distinct = append(distinct, found)
		}
	}
	return distinct
}

// Content returns the first bytes of a file and whether it could be read.
func (i *FileInspector) Content(ctx context.Context, location string, limit int) ([]byte, bool) {
	file, opened := i.open(ctx, location)
	if !opened {
		return nil, false
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, int64(limit)))
	return content, err == nil
}

// Digest returns the SHA-256 hash of a file and whether it could be read.
func (i *FileInspector) Digest(ctx context.Context, location string) (string, bool) {
	file, opened := i.open(ctx, location)
	if !opened {
		return "", false
	}
	defer file.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return "", false
	}
	return hex.EncodeToString(digest.Sum(nil)), true
}

func (i *FileInspector) stat(ctx context.Context, location string) (fs.FileInfo, bool) {
	tree, name, located := i.locate(ctx, location)
	if !located {
		return nil, false
	}
	info, err := fs.Stat(tree, name)
	return info, err == nil
}

func (i *FileInspector) open(ctx context.Context, location string) (fs.File, bool) {
	tree, name, located := i.locate(ctx, location)
	if !located {
		return nil, false
	}
	file, err := tree.Open(name)
	if err != nil {
		return nil, false
	}
	info, err := file.Stat()
	if err != nil || info.IsDir() {
		_ = file.Close()
		return nil, false
	}
	return file, true
}

// locate returns the tree a path belongs to and its name inside that tree.
func (i *FileInspector) locate(ctx context.Context, location string) (fs.FS, string, bool) {
	slashed := filepath.ToSlash(location)
	if path.IsAbs(slashed) {
		return i.outside(slashed)
	}
	relative, inside := i.relative(slashed)
	if !inside {
		return nil, "", false
	}
	if tree, name, mapped := i.repository(ctx, relative); mapped {
		return tree, name, true
	}
	tree := i.tree()
	return tree, relative, tree != nil
}

func (i *FileInspector) relative(slashed string) (string, bool) {
	if slashed == homeMarker || strings.HasPrefix(slashed, homePrefix) {
		slashed = currentDirectory + strings.TrimPrefix(slashed, homeMarker)
		if !i.absolute {
			return "", false
		}
	}
	cleaned := path.Clean(slashed)
	return cleaned, fs.ValidPath(cleaned)
}

func (i *FileInspector) outside(slashed string) (fs.FS, string, bool) {
	if !i.absolute {
		return nil, "", false
	}
	i.outerOnce.Do(func() { i.outerTree = os.DirFS(fileSystemRoot) })
	name := strings.TrimPrefix(path.Clean(slashed), fileSystemRoot)
	if name == "" {
		name = currentDirectory
	}
	return i.outerTree, name, fs.ValidPath(name)
}

func (i *FileInspector) repository(ctx context.Context, relative string) (fs.FS, string, bool) {
	if i.common == nil || (relative != gitDirectoryName && !strings.HasPrefix(relative, gitDirectoryPrefix)) {
		return nil, "", false
	}
	i.gitOnce.Do(func() {
		directory := i.common(ctx)
		if directory == "" {
			return
		}
		if root, err := os.OpenRoot(directory); err == nil {
			i.gitTree = root.FS()
		}
	})
	if i.gitTree == nil {
		return nil, "", false
	}
	name := strings.TrimPrefix(strings.TrimPrefix(relative, gitDirectoryName), pathSeparator)
	if name == "" {
		name = currentDirectory
	}
	return i.gitTree, name, true
}

func (i *FileInspector) tree() fs.FS {
	i.baseOnce.Do(func() {
		if i.absolute {
			i.baseTree = os.DirFS(i.base)
			return
		}
		if root, err := os.OpenRoot(i.base); err == nil {
			i.baseTree = root.FS()
		}
	})
	return i.baseTree
}

// anchor returns where the walk of one pattern starts and the segments left to match.
func (i *FileInspector) anchor(ctx context.Context, pattern string) (fs.FS, string, []string, bool) {
	if path.IsAbs(pattern) {
		tree, _, located := i.outside(fileSystemRoot)
		return tree, fileSystemRoot, strings.Split(strings.TrimPrefix(pattern, fileSystemRoot), pathSeparator), located
	}
	if strings.HasPrefix(pattern, gitDirectoryPrefix) {
		if tree, _, mapped := i.repository(ctx, gitDirectoryName); mapped {
			return tree, gitDirectoryName, strings.Split(strings.TrimPrefix(pattern, gitDirectoryPrefix), pathSeparator), true
		}
	}
	if strings.HasPrefix(pattern, homePrefix) && i.absolute {
		pattern = strings.TrimPrefix(pattern, homePrefix)
	}
	tree := i.tree()
	return tree, "", strings.Split(pattern, pathSeparator), tree != nil
}

func (i *FileInspector) descend(tree fs.FS, actual string, display string, segments []string, depth int, walk *globWalk) {
	if walk.done() || len(segments) == 0 || depth > maximumGlobDepth {
		return
	}
	segment, rest := segments[0], segments[1:]
	if segment == recursiveSegment {
		i.descendAnyDepth(tree, actual, display, rest, depth, walk)
		return
	}
	if !strings.ContainsAny(segment, globMeta) {
		i.visit(tree, path.Join(actual, segment), joinDisplay(display, segment), rest, depth, walk)
		return
	}
	for _, entry := range i.entries(tree, actual, walk) {
		matched, err := path.Match(segment, entry.Name())
		if err != nil || !matched {
			continue
		}
		i.visit(tree, path.Join(actual, entry.Name()), joinDisplay(display, entry.Name()), rest, depth, walk)
	}
}

func (i *FileInspector) descendAnyDepth(tree fs.FS, actual string, display string, rest []string, depth int, walk *globWalk) {
	if len(rest) == 0 {
		rest = []string{anySegment}
	}
	i.descend(tree, actual, display, rest, depth, walk)
	deeper := append([]string{recursiveSegment}, rest...)
	for _, entry := range i.entries(tree, actual, walk) {
		if entry.IsDir() {
			i.descend(tree, path.Join(actual, entry.Name()), joinDisplay(display, entry.Name()), deeper, depth+1, walk)
		}
	}
}

func (i *FileInspector) visit(tree fs.FS, actual string, display string, rest []string, depth int, walk *globWalk) {
	if walk.done() || !fs.ValidPath(actual) {
		return
	}
	info, err := fs.Stat(tree, actual)
	if err != nil {
		return
	}
	if len(rest) == 0 && !info.IsDir() {
		walk.found = append(walk.found, display)
	}
	if len(rest) > 0 && info.IsDir() {
		i.descend(tree, actual, display, rest, depth+1, walk)
	}
}

func (i *FileInspector) entries(tree fs.FS, actual string, walk *globWalk) []fs.DirEntry {
	entries, err := fs.ReadDir(tree, actual)
	if err != nil {
		return []fs.DirEntry{}
	}
	walk.budget -= len(entries)
	return entries
}

func joinDisplay(display string, name string) string {
	if display == "" {
		return name
	}
	if display == fileSystemRoot {
		return fileSystemRoot + name
	}
	return display + pathSeparator + name
}
