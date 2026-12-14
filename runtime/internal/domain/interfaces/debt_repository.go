package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// DebtRegisterRepository keeps the technical debt register of a demand.
type DebtRegisterRepository interface {
	// Register reads the register. A demand without one has an empty register.
	Register(ctx context.Context, demand string) (entities.DebtRegister, error)
	// Save writes the register and returns where.
	Save(ctx context.Context, register entities.DebtRegister) (string, error)
}
