// Package decision holds the use cases of the decision register of a demand.
package decision

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	// EntityDecision is the kind of entity the state machine of decisions moves.
	EntityDecision = "decision"

	identifierSeparator = "/"
	noteSeparator       = "; "
	noteNoMachine       = "the protocol declares no state machine for decisions; the state is kept in the register only"
	noteUnknownState    = "the state machine of decisions does not know the state "
	noteDrift           = "the state store held %STORE% while the register held %REGISTER%"
	noteGates           = "the gates of the transition refused the move to "
	noteKept            = "the state is kept in the register only"
	driftStore          = "%STORE%"
	driftRegister       = "%REGISTER%"
)

// Ledger writes a decision into its register and moves the decision entity through its
// state machine. The register is what gates read; when the state machine refuses a move,
// the register keeps the state and the entry says why.
type Ledger struct {
	registers   interfaces.DecisionRegisterRepository
	protocol    interfaces.ProtocolRepository
	transitions *services.TransitionService
	rules       policies.DecisionRules
}

// NewLedger creates the ledger.
func NewLedger(registers interfaces.DecisionRegisterRepository, protocol interfaces.ProtocolRepository, transitions *services.TransitionService) *Ledger {
	return &Ledger{registers: registers, protocol: protocol, transitions: transitions}
}

// Commit saves the register with the decision added or replaced, then moves the entity
// from the state the register held to the state of the decision.
func (l *Ledger) Commit(ctx context.Context, register entities.DecisionRegister, decision entities.Decision, actor string) (entities.DecisionEntry, error) {
	before := entities.DecisionUnresolved
	if previous, existed := register.Find(decision.ID); existed {
		before = previous.Status
	}
	if err := l.registers.Save(ctx, register.With(decision)); err != nil {
		return entities.DecisionEntry{}, err
	}
	entry := entities.DecisionEntry{Decision: decision, Register: register.Scope, Location: l.registers.Location(register.Scope)}
	tracked, note, err := l.track(ctx, register.Scope, before, decision, actor)
	entry.Tracked, entry.Note = tracked, note
	return entry, err
}

// track moves the entity and reports whether the state store ends in the state of the register.
func (l *Ledger) track(ctx context.Context, scope entities.DecisionRegisterScope, before entities.DecisionStatus, decision entities.Decision, actor string) (bool, string, error) {
	machine, err := l.protocol.StateMachine(ctx, EntityDecision)
	if domainerrors.Is(err, domainerrors.ResourceNotFound) {
		return false, noteNoMachine, nil
	}
	if err != nil {
		return false, "", err
	}
	target := string(decision.Status)
	if _, known := machine.State(target); !known {
		return false, noteUnknownState + target, nil
	}
	identifier, located := scope.Key()+identifierSeparator+decision.ID, entities.ScopeContext{DemandID: scope.Demand}
	current, err := l.transitions.Current(ctx, EntityDecision, located, identifier)
	if err != nil {
		return false, "", err
	}
	drift := driftNote(current, string(before))
	if current == target {
		return true, drift, nil
	}
	route, reason := l.rules.Route(machine, current, target)
	if len(route) == 0 {
		return false, joinNotes(drift, reason, noteKept), nil
	}
	refusal, err := l.walk(ctx, services.TransitionRequest{Entity: EntityDecision, ID: identifier, Scope: located, Actor: actor}, route)
	if err != nil || refusal != "" {
		return false, joinNotes(drift, refusal, noteKept), err
	}
	return true, drift, nil
}

// walk performs the moves of a route and returns why the state machine refused one of them.
func (l *Ledger) walk(ctx context.Context, request services.TransitionRequest, route []string) (string, error) {
	for _, step := range route {
		request.Target = step
		outcome, err := l.transitions.Move(ctx, request)
		if domainerrors.Is(err, domainerrors.AuthorityRequired) || domainerrors.Is(err, domainerrors.TransitionNotAllowed) {
			return domainerrors.From(err).Detail(), nil
		}
		if err != nil {
			return "", err
		}
		if !outcome.Moved {
			return noteGates + step, nil
		}
	}
	return "", nil
}

func driftNote(stored string, registered string) string {
	if stored == registered {
		return ""
	}
	return strings.NewReplacer(driftStore, stored, driftRegister, registered).Replace(noteDrift)
}

func joinNotes(notes ...string) string {
	kept := []string{}
	for _, note := range notes {
		if note != "" {
			kept = append(kept, note)
		}
	}
	if len(kept) == 1 && kept[0] == noteKept {
		return ""
	}
	return strings.Join(kept, noteSeparator)
}
