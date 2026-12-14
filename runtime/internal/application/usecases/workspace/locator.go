package workspace

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	parentDirectory  = ".."
	currentDirectory = "."
)

// Locator answers where the work of a demand happens: its record, its working tree, its
// branch and the branch it is integrated into.
type Locator struct {
	documents interfaces.ProjectRepository
	reader    interfaces.WorkingCopyReader
	inspector interfaces.LocalResourceInspector
	root      string
	branches  policies.WorkspaceBranchRules
}

// NewLocator creates the locator for a project root. Paths are compared in their canonical
// form, so a root reached through a symbolic link equals the path Git reports.
func NewLocator(documents interfaces.ProjectRepository, reader interfaces.WorkingCopyReader, inspector interfaces.LocalResourceInspector, root string) *Locator {
	return &Locator{documents: documents, reader: reader, inspector: inspector, root: inspector.Canonical(root)}
}

// Root returns the project root, where the state of the runtime lives.
func (l *Locator) Root() string { return l.root }

// Demand returns the record of a demand, or nothing when the demand has none.
func (l *Locator) Demand(ctx context.Context, id string) (entities.Demand, bool) {
	if id == "" || !l.documents.Initialized(ctx) {
		return entities.Demand{}, false
	}
	demand, err := l.documents.Demand(ctx, id)
	return demand, err == nil
}

// Directory returns the working tree of a demand: its worktree when it has one, the project
// root otherwise.
func (l *Locator) Directory(demand entities.Demand) string {
	if demand.Workspace.Worktree == "" {
		return l.root
	}
	return l.Absolute(demand.Workspace.Worktree)
}

// BaseBranch returns the branch a demand is integrated into.
func (l *Locator) BaseBranch(demand entities.Demand, governance entities.EffectiveGovernance) string {
	if demand.Workspace.BaseBranch != "" {
		return demand.Workspace.BaseBranch
	}
	return settings{governance}.text(PolicyBranchBase, defaultBaseBranch)
}

// BaseRevision returns the most recent known revision of a base branch: the one of the
// remote when it was fetched, the local one otherwise.
func (l *Locator) BaseRevision(ctx context.Context, base string) (string, bool) {
	remote, _, configured := l.reader.Remote(ctx)
	if _, known := l.reader.Resolve(ctx, remote+"/"+base); configured && known {
		return remote + "/" + base, true
	}
	_, known := l.reader.Resolve(ctx, base)
	return base, known
}

// Protected reports whether governance protects a branch.
func (l *Locator) Protected(branch string, governance entities.EffectiveGovernance) bool {
	return l.branches.Protected(branch, settings{governance}.list(PolicyProtectedBranches))
}

// Absolute resolves a location of the register against the project root.
func (l *Locator) Absolute(location string) string {
	if filepath.IsAbs(location) {
		return l.inspector.Canonical(location)
	}
	return l.inspector.Canonical(filepath.Join(l.root, filepath.FromSlash(location)))
}

// Relative returns a path as the register stores it: relative to the project root when it
// is inside it, absolute otherwise.
func (l *Locator) Relative(path string) string {
	canonical := l.inspector.Canonical(path)
	relative, err := filepath.Rel(l.root, canonical)
	if err != nil || relative == currentDirectory || outside(relative) {
		return canonical
	}
	return filepath.ToSlash(relative)
}

// Inside reports whether a path is a directory or is inside it.
func (l *Locator) Inside(path string, directory string) bool {
	relative, err := filepath.Rel(l.inspector.Canonical(directory), l.inspector.Canonical(path))
	return err == nil && !outside(relative)
}

func outside(relative string) bool {
	return relative == parentDirectory || strings.HasPrefix(relative, parentDirectory+string(filepath.Separator))
}
