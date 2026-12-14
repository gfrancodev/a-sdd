package factories

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const workspaceResourceIdentifierFormat = "RES-%03d"

// WorkspaceResourceFactory builds the records of the resource register.
type WorkspaceResourceFactory struct{}

// Identifier returns the identifier of the resource with a sequence number.
func (WorkspaceResourceFactory) Identifier(sequence int) string {
	return fmt.Sprintf(workspaceResourceIdentifierFormat, sequence)
}

// Create builds a resource in its initial state. The origin says whether the runtime created
// the resource or took over one that already existed.
func (WorkspaceResourceFactory) Create(id string, draft entities.WorkspaceResource, origin string, at string) entities.WorkspaceResource {
	resource := draft
	resource.ID = id
	resource.Origin = origin
	resource.State = entities.ResourcePlanned
	resource.Location = strings.TrimSpace(draft.Location)
	resource.Reason = strings.TrimSpace(draft.Reason)
	resource.CreatedAt = at
	resource.UpdatedAt = at
	return resource
}

// KnownKind reports whether the register accepts a kind of resource.
func (WorkspaceResourceFactory) KnownKind(kind string) bool {
	for _, known := range entities.WorkspaceResourceKinds {
		if known == kind {
			return true
		}
	}
	return false
}
