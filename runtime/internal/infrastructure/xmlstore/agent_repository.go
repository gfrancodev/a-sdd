package xmlstore

import (
	"context"
	"encoding/xml"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	agentPluginRegistryPath  = "registries/agents.xml"
	agentProjectRegistryPath = "agents.xml"
	agentPluginRegistry      = "plugin"
	agentProjectRegistry     = "project"
)

type agentEntryModel struct {
	ID           string   `xml:"id,attr"`
	Type         string   `xml:"type,attr"`
	Harness      string   `xml:"harness,attr"`
	Path         string   `xml:"path,attr"`
	Origin       string   `xml:"origin,attr"`
	Description  string   `xml:"description"`
	Capabilities []string `xml:"capabilities>capability"`
}

type agentRegistryModel struct {
	modelMarker
	XMLName xml.Name          `xml:"agent-registry"`
	Agents  []agentEntryModel `xml:"agent"`
}

// AgentRegistryRepository reads the agent registry of the plugin and the one of the project.
type AgentRegistryRepository struct {
	resources interfaces.ResourceStore
	project   interfaces.WorkspaceStore
}

// NewAgentRegistryRepository creates the repository over the plugin resources and the
// state directory of a project.
func NewAgentRegistryRepository(resources interfaces.ResourceStore, project interfaces.WorkspaceStore) *AgentRegistryRepository {
	return &AgentRegistryRepository{resources: resources, project: project}
}

// Plugin reads the registry of the plugin.
func (r *AgentRegistryRepository) Plugin(ctx context.Context) (entities.AgentRegistry, error) {
	model := agentRegistryModel{}
	if err := decodeResource(ctx, r.resources, agentPluginRegistryPath, &model); err != nil {
		return entities.AgentRegistry{}, err
	}
	return agentRegistryFromModel(model, agentPluginRegistry), nil
}

// Project reads the registry of the project. A project without one has no agents of its own.
func (r *AgentRegistryRepository) Project(ctx context.Context) (entities.AgentRegistry, error) {
	if !r.project.Exists(ctx, agentProjectRegistryPath) {
		return entities.AgentRegistry{}, nil
	}
	content, err := r.project.Read(ctx, agentProjectRegistryPath)
	if err != nil {
		return entities.AgentRegistry{}, err
	}
	model := agentRegistryModel{}
	if err := decodeContent(agentProjectRegistryPath, content, &model); err != nil {
		return entities.AgentRegistry{}, err
	}
	return agentRegistryFromModel(model, agentProjectRegistry), nil
}

func agentRegistryFromModel(model agentRegistryModel, registry string) entities.AgentRegistry {
	agents := entities.AgentRegistry{}
	for _, entry := range model.Agents {
		agents.Agents = append(agents.Agents, entities.AgentProfile{
			ID: entry.ID, Type: entry.Type, Harness: entry.Harness, Path: entry.Path, Origin: entry.Origin,
			Description: strings.Join(strings.Fields(entry.Description), " "), Capabilities: entry.Capabilities, Registry: registry,
		})
	}
	return agents
}
