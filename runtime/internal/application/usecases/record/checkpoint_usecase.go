package record

import (
	"context"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	noCheckpoint = "record one with asdd checkpoint save"
)

// SaveCheckpointInput selects the demand and carries what the agent wants to remember.
type SaveCheckpointInput struct {
	Demand  string
	Note    string
	Harness string
}

// CheckpointSaved is a recorded checkpoint and where it was written.
type CheckpointSaved struct {
	Checkpoint entities.Checkpoint
	Path       string
}

// SaveCheckpointUseCase records a point from which the execution of a demand can resume:
// its position in the workflow, the state of every task, the leases held, the newest
// evidence, what is still open, the exact next command and a note.
type SaveCheckpointUseCase struct {
	flow        *services.DemandFlowService
	tasks       *services.TaskStateService
	evidence    *services.EvidenceService
	store       interfaces.StateStore
	revisions   interfaces.RevisionProvider
	clock       interfaces.Clock
	checkpoints interfaces.CheckpointRepository
	advisor     *NextStepAdvisor
	rules       policies.TaskRules
}

// NewSaveCheckpointUseCase creates the use case.
func NewSaveCheckpointUseCase(flow *services.DemandFlowService, tasks *services.TaskStateService, evidence *services.EvidenceService, store interfaces.StateStore, revisions interfaces.RevisionProvider, clock interfaces.Clock, checkpoints interfaces.CheckpointRepository, advisor *NextStepAdvisor) *SaveCheckpointUseCase {
	return &SaveCheckpointUseCase{flow: flow, tasks: tasks, evidence: evidence, store: store, revisions: revisions, clock: clock, checkpoints: checkpoints, advisor: advisor}
}

// Execute records the checkpoint.
func (u *SaveCheckpointUseCase) Execute(ctx context.Context, input SaveCheckpointInput) (CheckpointSaved, error) {
	checkpoint, err := u.locate(ctx, input)
	if err != nil {
		return CheckpointSaved{}, err
	}
	checkpoint, err = u.observeTasks(ctx, checkpoint)
	if err != nil {
		return CheckpointSaved{}, err
	}
	checkpoint, err = u.observeRecords(ctx, checkpoint)
	if err != nil {
		return CheckpointSaved{}, err
	}
	checkpoint, err = u.annotate(ctx, checkpoint, input)
	if err != nil {
		return CheckpointSaved{}, err
	}
	location, err := u.checkpoints.Save(ctx, checkpoint)
	return CheckpointSaved{Checkpoint: checkpoint, Path: location}, err
}

func (u *SaveCheckpointUseCase) locate(ctx context.Context, input SaveCheckpointInput) (entities.Checkpoint, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return entities.Checkpoint{}, err
	}
	step, err := u.advisor.Advise(ctx, id)
	if err != nil {
		return entities.Checkpoint{}, err
	}
	next := step.Command
	if next == "" {
		next = step.Reason
	}
	return entities.Checkpoint{Demand: id, State: step.State, Workflow: step.Workflow, Phase: step.Phase, NextAction: next}, nil
}

func (u *SaveCheckpointUseCase) observeTasks(ctx context.Context, checkpoint entities.Checkpoint) (entities.Checkpoint, error) {
	graph, states, err := u.tasks.Snapshot(ctx, checkpoint.Demand)
	if err != nil {
		return entities.Checkpoint{}, err
	}
	leases, err := u.store.Leases(ctx, checkpoint.Demand)
	if err != nil {
		return entities.Checkpoint{}, err
	}
	for _, task := range graph.Tasks {
		checkpoint.Tasks = append(checkpoint.Tasks, entities.CheckpointTask{ID: task.ID, State: states[task.ID]})
	}
	for _, lease := range leases {
		checkpoint.Leases = append(checkpoint.Leases, entities.CheckpointLease{Task: lease.Task, Owner: lease.Owner, ExpiresAt: lease.ExpiresAt})
	}
	checkpoint.OpenTasks = len(u.rules.Open(graph, states))
	return checkpoint, nil
}

func (u *SaveCheckpointUseCase) observeRecords(ctx context.Context, checkpoint entities.Checkpoint) (entities.Checkpoint, error) {
	records, err := u.store.Evidence(ctx, entities.EvidenceQuery{Demand: checkpoint.Demand})
	if err != nil {
		return entities.Checkpoint{}, err
	}
	if len(records) > 0 {
		checkpoint.LastEvidence = records[0].ID
	}
	decisions, _, err := u.store.Setting(ctx, services.SettingOpenDecisions+checkpoint.Demand)
	if err != nil {
		return entities.Checkpoint{}, err
	}
	questions, _, err := u.store.Setting(ctx, services.SettingOpenQuestions)
	if err != nil {
		return entities.Checkpoint{}, err
	}
	checkpoint.OpenDecisions, checkpoint.OpenQuestions = count(decisions), count(questions)
	return checkpoint, nil
}

func (u *SaveCheckpointUseCase) annotate(ctx context.Context, checkpoint entities.Checkpoint, input SaveCheckpointInput) (entities.Checkpoint, error) {
	revision, err := u.revisions.Current(ctx)
	if err != nil {
		return entities.Checkpoint{}, err
	}
	previous, _, err := u.checkpoints.Latest(ctx, checkpoint.Demand)
	if err != nil {
		return entities.Checkpoint{}, err
	}
	firewall, err := u.evidence.Firewall(ctx)
	if err != nil {
		return entities.Checkpoint{}, err
	}
	checkpoint.Sequence, checkpoint.Revision, checkpoint.CreatedAt, checkpoint.Harness = previous.Sequence+1, revision.Tree, u.clock.Now().Format(services.TimeFormat), strings.TrimSpace(input.Harness)
	if note := strings.TrimSpace(input.Note); note != "" {
		checkpoint.Notes = []string{firewall.Redact(note)}
	}
	return checkpoint, nil
}

// count reads a number the runtime keeps as a setting. A setting never written is zero.
func count(setting string) int {
	number, err := strconv.Atoi(strings.TrimSpace(setting))
	if err != nil || number < 0 {
		return 0
	}
	return number
}

// RestoreCheckpointInput selects the demand to resume.
type RestoreCheckpointInput struct {
	Demand string
}

// CheckpointOrientation is the latest checkpoint of a demand next to what is true now.
type CheckpointOrientation struct {
	Checkpoint      entities.Checkpoint
	Current         entities.NextStep
	Revision        string
	RevisionChanged bool
	StateChanged    bool
	MovedTasks      []entities.CheckpointTask
}

// RestoreCheckpointUseCase reads the latest checkpoint of a demand and compares it with the
// state the runtime holds now, which is what an agent needs after its context was compacted
// or its session restarted. It changes nothing.
type RestoreCheckpointUseCase struct {
	flow        *services.DemandFlowService
	tasks       *services.TaskStateService
	revisions   interfaces.RevisionProvider
	checkpoints interfaces.CheckpointRepository
	advisor     *NextStepAdvisor
}

// NewRestoreCheckpointUseCase creates the use case.
func NewRestoreCheckpointUseCase(flow *services.DemandFlowService, tasks *services.TaskStateService, revisions interfaces.RevisionProvider, checkpoints interfaces.CheckpointRepository, advisor *NextStepAdvisor) *RestoreCheckpointUseCase {
	return &RestoreCheckpointUseCase{flow: flow, tasks: tasks, revisions: revisions, checkpoints: checkpoints, advisor: advisor}
}

// Execute returns the orientation.
func (u *RestoreCheckpointUseCase) Execute(ctx context.Context, input RestoreCheckpointInput) (CheckpointOrientation, error) {
	checkpoint, err := u.read(ctx, input)
	if err != nil {
		return CheckpointOrientation{}, err
	}
	orientation, err := u.orient(ctx, checkpoint)
	if err != nil {
		return CheckpointOrientation{}, err
	}
	return u.compareTasks(ctx, orientation)
}

func (u *RestoreCheckpointUseCase) read(ctx context.Context, input RestoreCheckpointInput) (entities.Checkpoint, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return entities.Checkpoint{}, err
	}
	checkpoint, recorded, err := u.checkpoints.Latest(ctx, id)
	if err != nil {
		return entities.Checkpoint{}, err
	}
	if !recorded {
		return entities.Checkpoint{}, domainerrors.New(domainerrors.CheckpointMissing, noCheckpoint)
	}
	return checkpoint, nil
}

func (u *RestoreCheckpointUseCase) orient(ctx context.Context, checkpoint entities.Checkpoint) (CheckpointOrientation, error) {
	current, err := u.advisor.Advise(ctx, checkpoint.Demand)
	if err != nil {
		return CheckpointOrientation{}, err
	}
	revision, err := u.revisions.Current(ctx)
	if err != nil {
		return CheckpointOrientation{}, err
	}
	return CheckpointOrientation{Checkpoint: checkpoint, Current: current, Revision: revision.Tree, RevisionChanged: revision.Tree != checkpoint.Revision, StateChanged: current.State != checkpoint.State}, nil
}

func (u *RestoreCheckpointUseCase) compareTasks(ctx context.Context, orientation CheckpointOrientation) (CheckpointOrientation, error) {
	graph, states, err := u.tasks.Snapshot(ctx, orientation.Checkpoint.Demand)
	if err != nil {
		return CheckpointOrientation{}, err
	}
	recorded := map[string]string{}
	for _, task := range orientation.Checkpoint.Tasks {
		recorded[task.ID] = task.State
	}
	orientation.MovedTasks = []entities.CheckpointTask{}
	for _, task := range graph.Tasks {
		if recorded[task.ID] != states[task.ID] {
			orientation.MovedTasks = append(orientation.MovedTasks, entities.CheckpointTask{ID: task.ID, State: states[task.ID]})
		}
	}
	return orientation, nil
}
