package workspace

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// maximumDeliveryMoves bounds one walk: the delivery state machine has fewer states than this.
const maximumDeliveryMoves = 12

// AdvanceDeliveryInput names the demand whose delivery is observed and advanced.
type AdvanceDeliveryInput struct {
	Demand string
}

// DeliveryMove is one transition the walk performed.
type DeliveryMove struct {
	From string
	To   string
}

// DeliveryProgress is where the delivery of a demand stands after the walk.
type DeliveryProgress struct {
	Demand       string
	Initial      string
	State        string
	Reached      bool
	Reason       string
	Moves        []DeliveryMove
	Observation  entities.DeliveryObservation
	Requirements entities.DeliveryRequirements
}

// deliveryWalk carries what the steps of the walk share.
type deliveryWalk struct {
	scope      entities.ScopeContext
	governance entities.EffectiveGovernance
	progress   DeliveryProgress
}

// AdvanceDeliveryUseCase observes the repository and the provider (committed, pushed, pull
// request, checks, review, merged) and moves the delivery entity along its state machine, one
// legal transition at a time, until the target of governance is reached or a fact is missing.
// It never pushes, opens or merges anything and never emits the events the skills emit
// before they push, propose, merge or release.
type AdvanceDeliveryUseCase struct {
	scopes      *Scopes
	observer    *DeliveryObserver
	transitions *services.TransitionService
	hooks       *services.HookService
	store       interfaces.StateStore
	rules       policies.WorkspaceDeliveryRules
}

// NewAdvanceDeliveryUseCase creates the use case.
func NewAdvanceDeliveryUseCase(scopes *Scopes, observer *DeliveryObserver, transitions *services.TransitionService, hooks *services.HookService, store interfaces.StateStore) *AdvanceDeliveryUseCase {
	return &AdvanceDeliveryUseCase{scopes: scopes, observer: observer, transitions: transitions, hooks: hooks, store: store}
}

// Execute observes and advances the delivery.
func (u *AdvanceDeliveryUseCase) Execute(ctx context.Context, input AdvanceDeliveryInput) (DeliveryProgress, error) {
	walk, err := u.resolve(ctx, input)
	if err != nil {
		return DeliveryProgress{}, err
	}
	walk, err = u.observe(ctx, walk)
	if err != nil {
		return walk.progress, err
	}
	if err := u.announce(ctx, walk); err != nil {
		return walk.progress, err
	}
	return u.walk(ctx, walk)
}

func (u *AdvanceDeliveryUseCase) resolve(ctx context.Context, input AdvanceDeliveryInput) (deliveryWalk, error) {
	demand, governance, err := u.scopes.Resolve(ctx, input.Demand)
	if err != nil {
		return deliveryWalk{}, err
	}
	if demand == "" {
		return deliveryWalk{}, domainerrors.New(domainerrors.DemandNotSelected, "a delivery belongs to a demand: pass --demand or select one")
	}
	walk := deliveryWalk{scope: entities.ScopeContext{DemandID: demand}, governance: governance, progress: DeliveryProgress{Demand: demand}}
	walk.progress.Initial, err = u.transitions.Current(ctx, services.EntityDelivery, walk.scope, demand)
	walk.progress.State = walk.progress.Initial
	return walk, err
}

func (u *AdvanceDeliveryUseCase) observe(ctx context.Context, walk deliveryWalk) (deliveryWalk, error) {
	observation, err := u.observer.Observe(ctx, walk.progress.Demand, walk.governance)
	walk.progress.Observation, walk.progress.Requirements = observation, u.observer.Requirements(walk.governance)
	return walk, err
}

// announce emits delivery.after-push once for every revision of the branch seen on the remote.
func (u *AdvanceDeliveryUseCase) announce(ctx context.Context, walk deliveryWalk) error {
	observation := walk.progress.Observation
	if !observation.Pushed {
		return nil
	}
	key := settingDeliveryPushedPrefix + walk.progress.Demand
	announced, _, err := u.store.Setting(ctx, key)
	if err != nil || announced == observation.Head {
		return err
	}
	if _, err := u.hooks.Emit(ctx, eventDeliveryAfterPush, walk.scope, map[string]string{payloadBranch: observation.Branch, payloadRevision: observation.Head}); err != nil {
		return err
	}
	return u.store.SetSetting(ctx, key, observation.Head)
}

// walk moves the delivery one legal transition at a time while the observed facts allow it.
func (u *AdvanceDeliveryUseCase) walk(ctx context.Context, walk deliveryWalk) (DeliveryProgress, error) {
	progress := walk.progress
	for range maximumDeliveryMoves {
		step := u.rules.Next(progress.State, progress.Observation, progress.Requirements)
		progress.Reason = step.Reason
		if step.Target == "" {
			break
		}
		outcome, err := u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityDelivery, ID: progress.Demand, Target: step.Target, Scope: walk.scope, Actor: services.ActorRuntime})
		if err != nil {
			return progress, err
		}
		if !outcome.Moved {
			progress.Reason = u.refusal(step.Target, outcome)
			break
		}
		progress.Moves = append(progress.Moves, DeliveryMove{From: progress.State, To: outcome.To})
		progress.State = outcome.To
		if err := u.emit(ctx, walk.scope, step); err != nil {
			return progress, err
		}
	}
	progress.Reached = u.rules.Reached(progress.State, progress.Requirements.Target)
	return progress, nil
}

func (u *AdvanceDeliveryUseCase) emit(ctx context.Context, scope entities.ScopeContext, step entities.DeliveryStep) error {
	if step.Event == "" {
		return nil
	}
	_, err := u.hooks.Emit(ctx, step.Event, scope, map[string]string{})
	return err
}

func (u *AdvanceDeliveryUseCase) refusal(target string, outcome services.TransitionOutcome) string {
	reasons := []string{}
	for _, gate := range outcome.Failures() {
		reasons = append(reasons, failures(gate))
	}
	return "the move to " + target + " was refused by its gates: " + listed(reasons)
}
