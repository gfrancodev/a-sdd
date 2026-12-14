package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/studio"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// StudioDocumentResponse is one document the studio can open.
type StudioDocumentResponse struct {
	Path   string `json:"path"`
	Root   string `json:"root"`
	ID     string `json:"id,omitempty"`
	Title  string `json:"title,omitempty"`
	Demand string `json:"demand,omitempty"`
	// Artifact is the kind of record of the artifact registry, for a document of the project.
	Artifact string `json:"artifact,omitempty"`
}

// StudioDocumentsResponse lists the documents of a scope.
type StudioDocumentsResponse struct {
	Scope     string                   `json:"scope"`
	Documents []StudioDocumentResponse `json:"documents"`
}

// Lines renders the list as text.
func (r StudioDocumentsResponse) Lines() []string {
	lines := make([]string, 0, len(r.Documents))
	for _, document := range r.Documents {
		lines = append(lines, fmt.Sprintf("%-26s %s", document.Root, document.Path))
	}
	return lines
}

// StudioContentResponse is one document with its redacted XML.
type StudioContentResponse struct {
	Path    string `json:"path"`
	Root    string `json:"root"`
	Content string `json:"content"`
}

// Lines renders the document as its XML.
func (r StudioContentResponse) Lines() []string { return []string{r.Content} }

// GlossaryAttributeResponse is one attribute of an element.
type GlossaryAttributeResponse struct {
	Name        string `json:"name"`
	Type        string `json:"type,omitempty"`
	Required    bool   `json:"required"`
	Description string `json:"description"`
}

// GlossaryEntryResponse is one element or concept of the vocabulary.
type GlossaryEntryResponse struct {
	Name       string                      `json:"name"`
	Category   string                      `json:"category,omitempty"`
	Context    []string                    `json:"context"`
	Definition string                      `json:"definition"`
	Semantics  string                      `json:"semantics,omitempty"`
	Evaluation string                      `json:"evaluation,omitempty"`
	Attributes []GlossaryAttributeResponse `json:"attributes"`
}

// GlossaryResponse is the vocabulary of the plugin.
type GlossaryResponse struct {
	Elements []GlossaryEntryResponse `json:"elements"`
	Concepts []GlossaryEntryResponse `json:"concepts"`
}

// Lines renders the glossary as text.
func (r GlossaryResponse) Lines() []string {
	lines := make([]string, 0, len(r.Elements)+len(r.Concepts))
	for _, entry := range r.Elements {
		lines = append(lines, fmt.Sprintf("%-28s %s", entry.Name, entry.Definition))
	}
	for _, entry := range r.Concepts {
		lines = append(lines, fmt.Sprintf("concept %-20s %s", entry.Name, entry.Definition))
	}
	return lines
}

// StudioRendererResponse maps an element to the component that shows it.
type StudioRendererResponse struct {
	Element   string `json:"element"`
	Component string `json:"component"`
	View      string `json:"view,omitempty"`
}

// StudioRenderersResponse is the renderer registry.
type StudioRenderersResponse struct {
	Renderers []StudioRendererResponse `json:"renderers"`
	Fallback  string                   `json:"fallback"`
}

// Lines renders the registry as text.
func (r StudioRenderersResponse) Lines() []string {
	lines := make([]string, 0, len(r.Renderers)+1)
	for _, renderer := range r.Renderers {
		lines = append(lines, fmt.Sprintf("%-28s %s", renderer.Element, renderer.Component))
	}
	return append(lines, "fallback: "+r.Fallback)
}

// StudioEventResponse is one lifecycle event.
type StudioEventResponse struct {
	Sequence int64  `json:"sequence"`
	Event    string `json:"event"`
	Demand   string `json:"demand,omitempty"`
	Task     string `json:"task,omitempty"`
	At       string `json:"at"`
}

// StudioEventsResponse lists lifecycle events, oldest first.
type StudioEventsResponse struct {
	Events []StudioEventResponse `json:"events"`
}

// Lines renders the events as text.
func (r StudioEventsResponse) Lines() []string {
	lines := make([]string, 0, len(r.Events))
	for _, event := range r.Events {
		lines = append(lines, strings.TrimSpace(fmt.Sprintf("%6d %s %-28s %s %s", event.Sequence, event.At, event.Event, event.Demand, event.Task)))
	}
	return lines
}

// StudioMapper builds the output contract of the studio data.
type StudioMapper struct{}

// ToDocuments maps the documents of a scope.
func (StudioMapper) ToDocuments(scope string, documents []entities.StudioDocument) StudioDocumentsResponse {
	response := StudioDocumentsResponse{Scope: scope, Documents: make([]StudioDocumentResponse, 0, len(documents))}
	for _, document := range documents {
		response.Documents = append(response.Documents, StudioDocumentResponse{Path: document.Path, Root: document.Root, ID: document.ID, Title: document.Title, Demand: document.Demand, Artifact: document.Artifact})
	}
	return response
}

// ToContent maps one document.
func (StudioMapper) ToContent(content studio.DocumentContent) StudioContentResponse {
	return StudioContentResponse{Path: content.Document.Path, Root: content.Document.Root, Content: content.Content}
}

// ToGlossary maps the vocabulary.
func (m StudioMapper) ToGlossary(glossary entities.Glossary) GlossaryResponse {
	return GlossaryResponse{Elements: m.entries(glossary.Elements), Concepts: m.entries(glossary.Concepts)}
}

// ToRenderers maps the renderer registry.
func (StudioMapper) ToRenderers(renderers entities.StudioRenderers) StudioRenderersResponse {
	response := StudioRenderersResponse{Fallback: renderers.Fallback, Renderers: make([]StudioRendererResponse, 0, len(renderers.Renderers))}
	for _, renderer := range renderers.Renderers {
		response.Renderers = append(response.Renderers, StudioRendererResponse{Element: renderer.Element, Component: renderer.Component, View: renderer.View})
	}
	return response
}

// ToEvents maps lifecycle events. The payload stays in the runtime: the studio reads what an
// event touched from the endpoints, never from the event.
func (StudioMapper) ToEvents(events []entities.EventRecord) StudioEventsResponse {
	response := StudioEventsResponse{Events: make([]StudioEventResponse, 0, len(events))}
	for _, event := range events {
		response.Events = append(response.Events, StudioEventResponse{Sequence: event.Sequence, Event: event.Event, Demand: event.Demand, Task: event.Task, At: event.At})
	}
	return response
}

func (StudioMapper) entries(entries []entities.GlossaryEntry) []GlossaryEntryResponse {
	mapped := make([]GlossaryEntryResponse, 0, len(entries))
	for _, entry := range entries {
		response := GlossaryEntryResponse{Name: entry.Name, Category: entry.Category, Context: entry.Context, Definition: entry.Definition, Semantics: entry.Semantics, Evaluation: entry.Evaluation, Attributes: make([]GlossaryAttributeResponse, 0, len(entry.Attributes))}
		if response.Context == nil {
			response.Context = []string{}
		}
		for _, attribute := range entry.Attributes {
			response.Attributes = append(response.Attributes, GlossaryAttributeResponse{Name: attribute.Name, Type: attribute.Type, Required: attribute.Required, Description: attribute.Description})
		}
		mapped = append(mapped, response)
	}
	return mapped
}
