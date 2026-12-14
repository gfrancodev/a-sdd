package composition

import "github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/audit"

// Audit builds the use case that reads the audit trail.
func (c *Container) Audit() *audit.ShowAuditUseCase {
	return audit.NewShowAuditUseCase(c.Kernel.Store)
}
