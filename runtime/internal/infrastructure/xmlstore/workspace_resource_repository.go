package xmlstore

import (
	"context"
	"encoding/xml"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const workspaceResourceRegisterPath = "workspace/resources.xml"

type workspaceResourceModel struct {
	ID         string `xml:"id,attr"`
	Kind       string `xml:"kind,attr"`
	State      string `xml:"state,attr"`
	Origin     string `xml:"origin,attr"`
	Demand     string `xml:"demand,attr,omitempty"`
	Task       string `xml:"task,attr,omitempty"`
	Location   string `xml:"location,attr"`
	Branch     string `xml:"branch,attr,omitempty"`
	BaseBranch string `xml:"base-branch,attr,omitempty"`
	ProcessID  int    `xml:"process-id,attr,omitempty"`
	Reason     string `xml:"reason,attr,omitempty"`
	CreatedAt  string `xml:"created-at,attr"`
	UpdatedAt  string `xml:"updated-at,attr"`
}

type workspaceResourceRegisterModel struct {
	modelMarker
	XMLName   xml.Name                 `xml:"resource-register"`
	Version   string                   `xml:"version,attr"`
	UpdatedAt string                   `xml:"updated-at,attr"`
	Items     []workspaceResourceModel `xml:"tracked-resource"`
}

// WorkspaceResourceRepository persists the register of temporary resources in the state
// directory of the project.
type WorkspaceResourceRepository struct {
	project interfaces.WorkspaceStore
}

// NewWorkspaceResourceRepository creates the repository over the state directory of a project.
func NewWorkspaceResourceRepository(project interfaces.WorkspaceStore) *WorkspaceResourceRepository {
	return &WorkspaceResourceRepository{project: project}
}

// Load returns every registered resource. A project without a register has none.
func (r *WorkspaceResourceRepository) Load(ctx context.Context) ([]entities.WorkspaceResource, error) {
	if !r.project.Exists(ctx, workspaceResourceRegisterPath) {
		return []entities.WorkspaceResource{}, nil
	}
	content, err := r.project.Read(ctx, workspaceResourceRegisterPath)
	if err != nil {
		return nil, err
	}
	model := workspaceResourceRegisterModel{}
	if err := decodeContent(workspaceResourceRegisterPath, content, &model); err != nil {
		return nil, err
	}
	resources := []entities.WorkspaceResource{}
	for _, item := range model.Items {
		resources = append(resources, entities.WorkspaceResource(item))
	}
	return resources, nil
}

// Save writes the register.
func (r *WorkspaceResourceRepository) Save(ctx context.Context, resources []entities.WorkspaceResource, updatedAt string) error {
	model := workspaceResourceRegisterModel{Version: documentVersion, UpdatedAt: updatedAt}
	for _, resource := range resources {
		model.Items = append(model.Items, workspaceResourceModel(resource))
	}
	content, err := encodeDocument(workspaceResourceRegisterPath, &model)
	if err != nil {
		return err
	}
	return r.project.Write(ctx, workspaceResourceRegisterPath, content)
}
