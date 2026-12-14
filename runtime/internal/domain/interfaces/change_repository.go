package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// ChangeRegisterRepository keeps the change control register of a demand.
type ChangeRegisterRepository interface {
	// Register reads the register. A demand without one has an empty register.
	Register(ctx context.Context, demand string) (entities.ChangeRegister, error)
	// Save writes the register and returns where.
	Save(ctx context.Context, register entities.ChangeRegister) (string, error)
}
