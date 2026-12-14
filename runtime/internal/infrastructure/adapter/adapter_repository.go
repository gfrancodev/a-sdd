// Package adapter implements the ports of the compatibility layer: the adapter documents,
// the templates, the hook protocols of the harnesses and the deployment of packages.
package adapter

import (
	"bytes"
	"context"
	"encoding/xml"
	"regexp"
	"sort"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	adapterDirectory = "adapters/"
	adapterDocument  = "/adapter.xml"
	adapterPattern   = "adapters/*/adapter.xml"
)

var (
	doctypeMarker  = []byte("<!DOCTYPE")
	harnessPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
)

type adapterStepModel struct {
	XMLName    xml.Name
	Template   string `xml:"template,attr"`
	Source     string `xml:"source,attr"`
	Target     string `xml:"target,attr"`
	Executable bool   `xml:"executable,attr"`
	Repository bool   `xml:"repository,attr"`
}

type adapterModel struct {
	ID       string `xml:"id,attr"`
	Version  string `xml:"version,attr"`
	Identity struct {
		Harness string `xml:"harness"`
		Name    string `xml:"name"`
	} `xml:"identity"`
	Compatibility struct {
		Level           string `xml:"level,attr"`
		Verification    string `xml:"verification,attr"`
		VerifiedVersion string `xml:"verified-version,attr"`
	} `xml:"compatibility"`
	Distribution struct {
		Steps []adapterStepModel `xml:",any"`
	} `xml:"distribution"`
	Installation struct {
		Targets []struct {
			Scope string `xml:"scope,attr"`
			Path  string `xml:"path,attr"`
			Note  string `xml:",chardata"`
		} `xml:"target"`
		Instructions []string `xml:"instruction"`
	} `xml:"installation"`
	Events struct {
		Protocol string `xml:"protocol,attr"`
		Events   []struct {
			Native    string `xml:"native,attr"`
			Canonical string `xml:"canonical,attr"`
			Blocking  bool   `xml:"blocking,attr"`
			Note      string `xml:",chardata"`
		} `xml:"event"`
		Unsupported []struct {
			Canonical string `xml:"canonical,attr"`
			Reason    string `xml:",chardata"`
		} `xml:"unsupported"`
	} `xml:"events"`
	Capabilities struct {
		Capabilities []struct {
			ID        string `xml:"id,attr"`
			Supported bool   `xml:"supported,attr"`
			Note      string `xml:",chardata"`
		} `xml:"capability"`
	} `xml:"capabilities"`
	Limitations struct {
		Limitations []string `xml:"limitation"`
	} `xml:"limitations"`
}

// XMLAdapterRepository reads the adapters from adapters/<harness>/adapter.xml.
type XMLAdapterRepository struct {
	resources interfaces.ResourceStore
}

// NewXMLAdapterRepository creates the repository over the plugin resources.
func NewXMLAdapterRepository(resources interfaces.ResourceStore) *XMLAdapterRepository {
	return &XMLAdapterRepository{resources: resources}
}

// Load returns the adapter of one harness. The identifier is checked before it becomes a path.
func (r *XMLAdapterRepository) Load(ctx context.Context, harness string) (entities.Adapter, error) {
	if !harnessPattern.MatchString(harness) {
		return entities.Adapter{}, domainerrors.New(domainerrors.HarnessUnknown, "the harness identifier is not valid")
	}
	path := adapterDirectory + harness + adapterDocument
	if !r.resources.Exists(ctx, path) {
		return entities.Adapter{}, domainerrors.New(domainerrors.HarnessUnknown, harness)
	}
	return r.read(ctx, path)
}

// List returns every adapter, ordered by harness.
func (r *XMLAdapterRepository) List(ctx context.Context) ([]entities.Adapter, error) {
	paths, err := r.resources.List(ctx, adapterPattern)
	if err != nil {
		return nil, err
	}
	adapters := make([]entities.Adapter, 0, len(paths))
	for _, path := range paths {
		adapter, err := r.read(ctx, path)
		if err != nil {
			return nil, err
		}
		adapters = append(adapters, adapter)
	}
	sort.Slice(adapters, func(left int, right int) bool { return adapters[left].Harness < adapters[right].Harness })
	return adapters, nil
}

func (r *XMLAdapterRepository) read(ctx context.Context, path string) (entities.Adapter, error) {
	content, err := r.resources.Read(ctx, path)
	if err != nil {
		return entities.Adapter{}, err
	}
	if bytes.Contains(content, doctypeMarker) {
		return entities.Adapter{}, domainerrors.New(domainerrors.XMLDoctypeForbidden, path)
	}
	model := adapterModel{}
	decoder := xml.NewDecoder(bytes.NewReader(content))
	decoder.Strict = true
	if err := decoder.Decode(&model); err != nil {
		return entities.Adapter{}, domainerrors.Wrap(domainerrors.XMLMalformed, err, path+": "+err.Error())
	}
	return model.toEntity(), nil
}

func (m adapterModel) toEntity() entities.Adapter {
	adapter := entities.Adapter{
		ID: m.ID, Version: m.Version, Harness: m.Identity.Harness, Name: m.Identity.Name,
		Level: m.Compatibility.Level, Verification: m.Compatibility.Verification, VerifiedVersion: m.Compatibility.VerifiedVersion,
		Protocol: m.Events.Protocol,
	}
	for _, step := range m.Distribution.Steps {
		adapter.Steps = append(adapter.Steps, entities.AdapterStep{Kind: step.XMLName.Local, Source: step.Template + step.Source, Target: step.Target, Executable: step.Executable, Repository: step.Repository})
	}
	for _, target := range m.Installation.Targets {
		adapter.Targets = append(adapter.Targets, entities.AdapterTarget{Scope: target.Scope, Path: target.Path, Note: plainText(target.Note)})
	}
	for _, event := range m.Events.Events {
		adapter.Events = append(adapter.Events, entities.AdapterEvent{Native: event.Native, Canonical: event.Canonical, Blocking: event.Blocking, Note: plainText(event.Note)})
	}
	for _, unsupported := range m.Events.Unsupported {
		adapter.Unsupported = append(adapter.Unsupported, entities.AdapterUnsupportedEvent{Canonical: unsupported.Canonical, Reason: plainText(unsupported.Reason)})
	}
	for _, capability := range m.Capabilities.Capabilities {
		adapter.Capabilities = append(adapter.Capabilities, entities.AdapterCapability{ID: capability.ID, Supported: capability.Supported, Note: plainText(capability.Note)})
	}
	adapter.Instructions = plainTexts(m.Installation.Instructions)
	adapter.Limitations = plainTexts(m.Limitations.Limitations)
	return adapter
}

func plainTexts(values []string) []string {
	texts := make([]string, 0, len(values))
	for _, value := range values {
		texts = append(texts, plainText(value))
	}
	return texts
}

// plainText folds the line breaks and the indentation of an XML text into single spaces.
func plainText(value string) string {
	return strings.Join(strings.Fields(value), " ")
}
