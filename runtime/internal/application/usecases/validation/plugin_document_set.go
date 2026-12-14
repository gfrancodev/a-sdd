// Package validation holds the use cases that validate documents and the plugin itself.
package validation

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/utilities"
)

// PluginFile is one source file of the plugin and the format it must be read with.
type PluginFile struct {
	Path   string
	Format string
}

// PluginDocumentSet is everything a checker may inspect: the files and the parsed documents.
type PluginDocumentSet struct {
	Files     []PluginFile
	Documents []interfaces.PluginDocument
	glob      utilities.Glob
}

// InCollection returns the documents whose path belongs to a collection.
func (s PluginDocumentSet) InCollection(collection entities.Collection) []interfaces.PluginDocument {
	selected := []interfaces.PluginDocument{}
	for _, document := range s.Documents {
		if s.glob.Matches(collection.Pattern, document.Path) {
			selected = append(selected, document)
		}
	}
	return selected
}

// WithRoot returns the documents with the given root element.
func (s PluginDocumentSet) WithRoot(root string) []interfaces.PluginDocument {
	selected := []interfaces.PluginDocument{}
	for _, document := range s.Documents {
		if document.Document.RootName() == root && document.Document.RootNamespace() == "" {
			selected = append(selected, document)
		}
	}
	return selected
}

// FilesWithFormat returns the files of one format.
func (s PluginDocumentSet) FilesWithFormat(format string) []PluginFile {
	selected := []PluginFile{}
	for _, file := range s.Files {
		if file.Format == format {
			selected = append(selected, file)
		}
	}
	return selected
}

// HasFile reports whether a path is part of the plugin sources.
func (s PluginDocumentSet) HasFile(path string) bool {
	for _, file := range s.Files {
		if file.Path == path {
			return true
		}
	}
	return false
}

// PluginChecker is one named self validation of the semantic base.
type PluginChecker interface {
	// Name identifies the check in reports.
	Name() string
	// Check inspects the plugin sources and returns the issues found.
	Check(ctx context.Context, set PluginDocumentSet, collections entities.CollectionSet) ([]entities.ValidationIssue, error)
}

func directoryOf(path string) string {
	segments := strings.Split(path, "/")
	if len(segments) < 2 {
		return ""
	}
	return segments[len(segments)-2]
}
