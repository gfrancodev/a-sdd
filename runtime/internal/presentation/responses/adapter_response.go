package responses

import (
	"fmt"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// AdapterActionResponse is what a deployment does to one file.
type AdapterActionResponse struct {
	Path   string `json:"path"`
	Action string `json:"action"`
}

// AdapterDeploymentResponse is the output contract of a package, an installation or a removal.
type AdapterDeploymentResponse struct {
	Harness      string                  `json:"harness"`
	Scope        string                  `json:"scope"`
	Directory    string                  `json:"directory"`
	Location     string                  `json:"location"`
	DryRun       bool                    `json:"dry_run"`
	Counts       map[string]int          `json:"counts"`
	Actions      []AdapterActionResponse `json:"actions"`
	Instructions []string                `json:"instructions,omitempty"`
}

// Lines renders the deployment as text: one summary line, then the files that are not
// plain creations or updates, then what the user runs next.
func (r AdapterDeploymentResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%s (%s): %s  files: %d  dry run: %t", r.Harness, r.Scope, r.Location, len(r.Actions), r.DryRun)}
	lines = append(lines, fmt.Sprintf("  create: %d  update: %d  replace: %d  remove: %d  restore: %d",
		r.Counts[entities.AdapterActionCreate], r.Counts[entities.AdapterActionUpdate], r.Counts[entities.AdapterActionReplace],
		r.Counts[entities.AdapterActionRemove], r.Counts[entities.AdapterActionRestore]))
	for _, action := range r.Actions {
		if adapterQuietActions[action.Action] {
			continue
		}
		lines = append(lines, "  "+action.Action+": "+action.Path)
	}
	for _, instruction := range r.Instructions {
		lines = append(lines, "  next: "+instruction)
	}
	return lines
}

// AdapterDeploymentListResponse is the output contract of several packages.
type AdapterDeploymentListResponse struct {
	Deployments []AdapterDeploymentResponse `json:"deployments"`
}

// Lines renders every deployment.
func (r AdapterDeploymentListResponse) Lines() []string {
	if len(r.Deployments) == 0 {
		return []string{"no A-SDD package is installed there"}
	}
	lines := []string{}
	for _, deployment := range r.Deployments {
		lines = append(lines, deployment.Lines()[:2]...)
	}
	return lines
}

var adapterQuietActions = map[string]bool{entities.AdapterActionCreate: true, entities.AdapterActionUpdate: true}

// AdapterDeploymentMapper builds the output contract of a deployment.
type AdapterDeploymentMapper struct{}

// ToResponse maps one deployment.
func (AdapterDeploymentMapper) ToResponse(deployment entities.AdapterDeployment) AdapterDeploymentResponse {
	response := AdapterDeploymentResponse{
		Harness: deployment.Harness, Scope: deployment.Scope, Directory: deployment.Directory, Location: deployment.Location,
		DryRun: deployment.DryRun, Counts: map[string]int{}, Actions: []AdapterActionResponse{}, Instructions: deployment.Instructions,
	}
	for _, action := range deployment.Actions {
		response.Counts[action.Action]++
		response.Actions = append(response.Actions, AdapterActionResponse{Path: action.Path, Action: action.Action})
	}
	return response
}

// ToListResponse maps several deployments.
func (m AdapterDeploymentMapper) ToListResponse(deployments []entities.AdapterDeployment) AdapterDeploymentListResponse {
	response := AdapterDeploymentListResponse{Deployments: []AdapterDeploymentResponse{}}
	for _, deployment := range deployments {
		response.Deployments = append(response.Deployments, m.ToResponse(deployment))
	}
	return response
}
