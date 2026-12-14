package xmlstore

import (
	"context"
	"encoding/xml"
	"regexp"
	"sort"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	studioProjectPattern   = "**/*.xml"
	studioGlossaryPattern  = "glossary/*.xml"
	studioRenderersPath    = "registries/renderers.xml"
	studioArtifactsPath    = "registries/artifacts.xml"
	studioStateDirectory   = ".sdd/"
	studioFallbackRenderer = "generic-xml-tree"
	studioStatePrefix      = "state/"
	studioDemandsPrefix    = "demands/"
	studioMarkdownSuffix   = ".md"
)

// studioPluginPatterns list the plugin sources the studio opens. Fixtures and schemas are not documents.
var studioPluginPatterns = []string{
	"{protocol,governance,policies,questionnaires,discovery,registries,glossary,hooks,gates,semantic}/**/*.xml",
	"evals/{datasets,harness-matrix,model-matrix,baselines}/*.xml",
	"skills/*/SKILL.md",
	"agents/*/AGENT.md",
}

type studioHeaderModel struct {
	modelMarker
	XMLName xml.Name
	ID      string `xml:"id,attr"`
	Title   string `xml:"title"`
	Name    string `xml:"name"`
}

type studioArtifactsModel struct {
	modelMarker
	Artifacts []struct {
		ID       string `xml:"id,attr"`
		Root     string `xml:"root,attr"`
		Location string `xml:"location,attr"`
	} `xml:"artifact"`
}

// studioArtifact recognizes the documents of one kind of record by their root and location.
type studioArtifact struct {
	id       string
	root     string
	location *regexp.Regexp
}

var studioLocationPlaceholder = regexp.MustCompile(`\\\{[a-z-]+\\\}`)

type studioGlossaryEntryModel struct {
	Name       string `xml:"name,attr"`
	ID         string `xml:"id,attr"`
	Category   string `xml:"category,attr"`
	Context    string `xml:"context,attr"`
	Definition string `xml:"definition"`
	Semantics  string `xml:"semantics"`
	Evaluation string `xml:"evaluation"`
	Attributes []struct {
		Name        string `xml:"name,attr"`
		Type        string `xml:"type,attr"`
		Required    bool   `xml:"required,attr"`
		Description string `xml:",chardata"`
	} `xml:"attributes>attribute"`
}

type studioGlossaryModel struct {
	modelMarker
	Elements []studioGlossaryEntryModel `xml:"element"`
	Concepts []studioGlossaryEntryModel `xml:"concept"`
}

type studioRenderersModel struct {
	modelMarker
	Fallback  string `xml:"fallback,attr"`
	Renderers []struct {
		Element   string `xml:"element,attr"`
		Component string `xml:"component,attr"`
		View      string `xml:"view,attr"`
	} `xml:"renderer"`
}

// StudioRepository reads the documents of the project and of the plugin for the studio.
type StudioRepository struct {
	resources   interfaces.ResourceStore
	project     interfaces.WorkspaceStore
	frontmatter interfaces.FrontmatterReader
}

// NewStudioRepository creates the repository.
func NewStudioRepository(resources interfaces.ResourceStore, project interfaces.WorkspaceStore, frontmatter interfaces.FrontmatterReader) *StudioRepository {
	return &StudioRepository{resources: resources, project: project, frontmatter: frontmatter}
}

// Documents lists the documents of a scope, ordered by path. A document that cannot be read as
// XML is left out: the studio lists what it can show.
func (r *StudioRepository) Documents(ctx context.Context, scope string) ([]entities.StudioDocument, error) {
	paths, err := r.paths(ctx, scope)
	if err != nil {
		return nil, err
	}
	artifacts, err := r.artifacts(ctx, scope)
	if err != nil {
		return nil, err
	}
	documents := make([]entities.StudioDocument, 0, len(paths))
	for _, path := range paths {
		document := entities.StudioDocument{Scope: scope, Path: path, Demand: studioDemand(scope, path)}
		content, err := r.Content(ctx, document)
		if err != nil {
			continue
		}
		header := &studioHeaderModel{}
		if decodeContent(path, content, header) != nil {
			continue
		}
		document.Root, document.ID, document.Title = header.XMLName.Local, header.ID, clean(header.Title+header.Name)
		document.Artifact = studioArtifactOf(artifacts, document)
		documents = append(documents, document)
	}
	return documents, nil
}

// artifacts reads the artifact registry, whose locations are relative to the project root. The
// documents of the plugin are not records of a project and have none.
func (r *StudioRepository) artifacts(ctx context.Context, scope string) ([]studioArtifact, error) {
	if scope != entities.StudioScopeProject || !r.resources.Exists(ctx, studioArtifactsPath) {
		return nil, nil
	}
	model := &studioArtifactsModel{}
	if err := decodeResource(ctx, r.resources, studioArtifactsPath, model); err != nil {
		return nil, err
	}
	return studioArtifactsFrom(model), nil
}

// studioArtifactsFrom turns each location of the registry into a pattern: a placeholder such as
// {demand} stands for one path segment and everything else is literal.
func studioArtifactsFrom(model *studioArtifactsModel) []studioArtifact {
	artifacts := make([]studioArtifact, 0, len(model.Artifacts))
	for _, artifact := range model.Artifacts {
		pattern := studioLocationPlaceholder.ReplaceAllString(regexp.QuoteMeta(artifact.Location), "[^/]+")
		artifacts = append(artifacts, studioArtifact{id: artifact.ID, root: artifact.Root, location: regexp.MustCompile("^" + pattern + "$")})
	}
	return artifacts
}

func studioArtifactOf(artifacts []studioArtifact, document entities.StudioDocument) string {
	located := studioStateDirectory + document.Path
	for _, artifact := range artifacts {
		if artifact.root == document.Root && artifact.location.MatchString(located) {
			return artifact.id
		}
	}
	return ""
}

// Content returns the XML of one document. For a skill or an agent it is the XML body.
func (r *StudioRepository) Content(ctx context.Context, document entities.StudioDocument) ([]byte, error) {
	if document.Scope == entities.StudioScopeProject {
		return r.project.Read(ctx, document.Path)
	}
	content, err := r.resources.Read(ctx, document.Path)
	if err != nil || !strings.HasSuffix(document.Path, studioMarkdownSuffix) {
		return content, err
	}
	_, source, err := r.frontmatter.Read(ctx, document.Path, content)
	return source.Content, err
}

// Glossary returns the vocabulary of the plugin, ordered by name.
func (r *StudioRepository) Glossary(ctx context.Context) (entities.Glossary, error) {
	paths, err := r.resources.List(ctx, studioGlossaryPattern)
	if err != nil {
		return entities.Glossary{}, err
	}
	glossary := entities.Glossary{}
	for _, path := range paths {
		model := &studioGlossaryModel{}
		if err := decodeResource(ctx, r.resources, path, model); err != nil {
			return entities.Glossary{}, err
		}
		glossary.Elements = append(glossary.Elements, studioGlossaryEntries(model.Elements)...)
		glossary.Concepts = append(glossary.Concepts, studioGlossaryEntries(model.Concepts)...)
	}
	sort.SliceStable(glossary.Elements, func(left, right int) bool { return glossary.Elements[left].Name < glossary.Elements[right].Name })
	sort.SliceStable(glossary.Concepts, func(left, right int) bool { return glossary.Concepts[left].Name < glossary.Concepts[right].Name })
	return glossary, nil
}

// Renderers returns the renderer registry. Without a registry every element uses the fallback.
func (r *StudioRepository) Renderers(ctx context.Context) (entities.StudioRenderers, error) {
	renderers := entities.StudioRenderers{Fallback: studioFallbackRenderer}
	if !r.resources.Exists(ctx, studioRenderersPath) {
		return renderers, nil
	}
	model := &studioRenderersModel{}
	if err := decodeResource(ctx, r.resources, studioRenderersPath, model); err != nil {
		return entities.StudioRenderers{}, err
	}
	if model.Fallback != "" {
		renderers.Fallback = model.Fallback
	}
	for _, renderer := range model.Renderers {
		renderers.Renderers = append(renderers.Renderers, entities.StudioRenderer{Element: renderer.Element, Component: renderer.Component, View: renderer.View})
	}
	return renderers, nil
}

func (r *StudioRepository) paths(ctx context.Context, scope string) ([]string, error) {
	paths := []string{}
	if scope == entities.StudioScopeProject {
		found, err := r.project.List(ctx, studioProjectPattern)
		if err != nil {
			return nil, err
		}
		for _, path := range found {
			if !strings.HasPrefix(path, studioStatePrefix) {
				paths = append(paths, path)
			}
		}
		sort.Strings(paths)
		return paths, nil
	}
	for _, pattern := range studioPluginPatterns {
		found, err := r.resources.List(ctx, pattern)
		if err != nil {
			return nil, err
		}
		paths = append(paths, found...)
	}
	sort.Strings(paths)
	return paths, nil
}

func studioDemand(scope string, path string) string {
	if scope != entities.StudioScopeProject || !strings.HasPrefix(path, studioDemandsPrefix) {
		return ""
	}
	demand, _, _ := strings.Cut(strings.TrimPrefix(path, studioDemandsPrefix), "/")
	return demand
}

func studioGlossaryEntries(models []studioGlossaryEntryModel) []entities.GlossaryEntry {
	entries := make([]entities.GlossaryEntry, 0, len(models))
	for _, model := range models {
		entry := entities.GlossaryEntry{Name: model.Name + model.ID, Category: model.Category, Context: strings.Fields(model.Context), Definition: clean(model.Definition), Semantics: clean(model.Semantics), Evaluation: clean(model.Evaluation)}
		for _, attribute := range model.Attributes {
			entry.Attributes = append(entry.Attributes, entities.GlossaryAttribute{Name: attribute.Name, Type: attribute.Type, Required: attribute.Required, Description: clean(attribute.Description)})
		}
		entries = append(entries, entry)
	}
	return entries
}
