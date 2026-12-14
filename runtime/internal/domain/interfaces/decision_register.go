package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// DecisionRegisterRepository reads and writes the decision register of a demand, of the
// project or of the machine.
type DecisionRegisterRepository interface {
	// Load reads a register. A register that was never written is empty.
	Load(ctx context.Context, scope entities.DecisionRegisterScope) (entities.DecisionRegister, error)
	// Save writes a register.
	Save(ctx context.Context, register entities.DecisionRegister) error
	// Location returns where a register is stored, for messages.
	Location(scope entities.DecisionRegisterScope) string
}

// DecisionOpenCounter keeps the number of open critical decisions of a demand, which the
// gates read, equal to what the register and the questions say.
type DecisionOpenCounter interface {
	// CountOpenDecisions recounts, stores and returns the number for a demand.
	CountOpenDecisions(ctx context.Context, demand string) (int, error)
}
