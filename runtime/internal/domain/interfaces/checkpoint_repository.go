package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// CheckpointRepository keeps the checkpoints of a demand.
type CheckpointRepository interface {
	// Latest returns the checkpoint with the highest sequence of a demand.
	Latest(ctx context.Context, demand string) (entities.Checkpoint, bool, error)
	// Save writes a checkpoint and returns where.
	Save(ctx context.Context, checkpoint entities.Checkpoint) (string, error)
}
