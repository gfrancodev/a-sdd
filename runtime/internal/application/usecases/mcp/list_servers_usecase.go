// Package mcp holds the use cases over the MCP servers that the harnesses and the project
// configure. They only read, and what they return keeps nothing of a server entry beyond an
// allow-list of fields: no environment, header, argument, working directory or credential.
package mcp

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	policyOutputTrusted         = "tools.mcp.output-trusted"
	policyCredentialInheritance = "tools.mcp.credential-inheritance"
	policyEnabled               = "true"
)

// ListServersDependencies are the collaborators of ListServersUseCase. Home reads the files of
// the harnesses under the home of the user and the absolute paths of the managed lists; Project
// reads the files of the project root without leaving it.
type ListServersDependencies struct {
	Home        interfaces.DiscoveryInspector
	Project     interfaces.DiscoveryInspector
	Tools       interfaces.ToolRepository
	Governance  *services.GovernanceService
	Evidence    *services.EvidenceService
	ProjectRoot string
}

// ListServersUseCase lists the MCP servers each harness declares at the locations of the
// detectors, where it looked, the managed lists that exist, the trust governance grants to MCP
// output and credentials, and how many tools A-SDD serves. A missing file is not an error, and a
// file that cannot be read or parsed is reported as not readable without failing the use case.
type ListServersUseCase struct {
	inspectors map[entities.McpServerScope]interfaces.DiscoveryInspector
	home       interfaces.DiscoveryInspector
	registry   interfaces.ToolRepository
	governance *services.GovernanceService
	evidence   *services.EvidenceService
	reader     configurationReader
}

// NewListServersUseCase creates the use case.
func NewListServersUseCase(dependencies ListServersDependencies) *ListServersUseCase {
	return &ListServersUseCase{
		inspectors: map[entities.McpServerScope]interfaces.DiscoveryInspector{
			entities.McpServerScopeUser:    dependencies.Home,
			entities.McpServerScopeLocal:   dependencies.Home,
			entities.McpServerScopeProject: dependencies.Project,
		},
		home:       dependencies.Home,
		registry:   dependencies.Tools,
		governance: dependencies.Governance,
		evidence:   dependencies.Evidence,
		reader:     newConfigurationReader(dependencies.ProjectRoot),
	}
}

// Execute examines every location, then the managed lists, the trust and the tool registry.
func (u *ListServersUseCase) Execute(ctx context.Context) (entities.McpServerInventory, error) {
	firewall, err := u.firewall(ctx)
	if err != nil {
		return entities.McpServerInventory{}, err
	}
	inventory := entities.McpServerInventory{}
	inventory.Servers, inventory.Sources = u.servers(ctx, firewall)
	inventory.Managed = u.managed(ctx)
	inventory.Trust, err = u.trust(ctx)
	if err != nil {
		return entities.McpServerInventory{}, err
	}
	inventory.AsddTools, err = u.served(ctx)
	if err != nil {
		return entities.McpServerInventory{}, err
	}
	return inventory, nil
}

func (u *ListServersUseCase) firewall(ctx context.Context) (policies.SecretFirewall, error) {
	return u.evidence.Firewall(ctx)
}

// servers reads each location in order and keeps one source for each, found or not.
func (u *ListServersUseCase) servers(ctx context.Context, firewall policies.SecretFirewall) ([]entities.McpServer, []entities.McpServerSource) {
	servers, sources := []entities.McpServer{}, []entities.McpServerSource{}
	for _, location := range serverLocations {
		source, found := u.examine(ctx, location, firewall)
		sources = append(sources, source)
		servers = append(servers, found...)
	}
	return servers, sources
}

// examine reads one location within the content limit of discovery and applies the allow-list.
func (u *ListServersUseCase) examine(ctx context.Context, location serverLocation, firewall policies.SecretFirewall) (entities.McpServerSource, []entities.McpServer) {
	source := entities.McpServerSource{Harness: location.harness, Scope: location.scope, Path: location.display()}
	inspector, known := u.inspectors[location.scope]
	source.Found = known && inspector.File(ctx, location.path)
	if !source.Found {
		return source, []entities.McpServer{}
	}
	content, read := inspector.Content(ctx, location.path, entities.DiscoveryContentLimit)
	if !read {
		return source, []entities.McpServer{}
	}
	entries, parsed := u.reader.Entries(content, location)
	if !parsed {
		return source, []entities.McpServer{}
	}
	found := u.reader.Servers(entries, location, firewall)
	source.Readable, source.Servers = true, len(found)
	return source, found
}

// managed returns the managed lists that exist on the machine.
func (u *ListServersUseCase) managed(ctx context.Context) []entities.McpManagedList {
	managed := []entities.McpManagedList{}
	for _, list := range managedLists {
		if u.home.File(ctx, list.Path) {
			managed = append(managed, list)
		}
	}
	return managed
}

func (u *ListServersUseCase) trust(ctx context.Context) (entities.McpServerTrust, error) {
	governance, err := u.governance.Effective(ctx, "")
	if err != nil {
		return entities.McpServerTrust{}, err
	}
	return entities.McpServerTrust{
		OutputTrusted:         governance.Is(policyOutputTrusted, policyEnabled),
		CredentialInheritance: governance.Is(policyCredentialInheritance, policyEnabled),
	}, nil
}

// served counts the tools of the registry, the ones asdd mcp tools lists.
func (u *ListServersUseCase) served(ctx context.Context) (int, error) {
	tools, err := u.registry.Tools(ctx)
	return len(tools), err
}
