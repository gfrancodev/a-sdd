package validation

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	stateMachineCheck   = "state-machines"
	stateMachineRoot    = "state-machine"
	workflowRoot        = "workflow"
	entityAttribute     = "entity"
	entersFromAttribute = "enters-from"
	machineStates       = `/state-machine/states/state/@id`
	machineInitial      = `/state-machine/states/state[@initial = 'true']/@id`
	machineTerminal     = `/state-machine/states/state[@terminal = 'true']/@id`
	machineEdges        = `for $transition in /state-machine/transitions/transition, $from in tokenize($transition/@from, '\s+') return concat($from, ' ', $transition/@to)`
	workflowPhaseState  = `/workflow/phase/@state`
)

// machineModel is what the checker reads from one state machine document.
type machineModel struct {
	path     string
	entity   string
	states   []string
	initial  []string
	terminal map[string]bool
	edges    map[string][]string
}

// StateMachineChecker verifies that state machines are sound and that every workflow
// only moves its entity through transitions the state machine of that entity declares.
type StateMachineChecker struct {
	query services.DocumentQuery
	graph policies.Graph
}

// NewStateMachineChecker creates the checker.
func NewStateMachineChecker(engine interfaces.XMLEngine) *StateMachineChecker {
	return &StateMachineChecker{query: services.NewDocumentQuery(engine)}
}

// Name identifies the check.
func (c *StateMachineChecker) Name() string { return stateMachineCheck }

// Check inspects every state machine and every workflow.
func (c *StateMachineChecker) Check(ctx context.Context, set PluginDocumentSet, _ entities.CollectionSet) ([]entities.ValidationIssue, error) {
	machines, err := c.readMachines(ctx, set)
	if err != nil {
		return nil, err
	}
	issues := c.checkMachines(machines)
	workflowIssues, err := c.checkWorkflows(ctx, set, machines)
	if err != nil {
		return nil, err
	}
	return append(issues, workflowIssues...), nil
}

func (c *StateMachineChecker) readMachines(ctx context.Context, set PluginDocumentSet) ([]machineModel, error) {
	machines := []machineModel{}
	for _, document := range set.WithRoot(stateMachineRoot) {
		states, err := c.query.Values(ctx, document.Document, machineStates)
		if err != nil {
			return nil, err
		}
		initial, err := c.query.Values(ctx, document.Document, machineInitial)
		if err != nil {
			return nil, err
		}
		terminal, err := c.query.Values(ctx, document.Document, machineTerminal)
		if err != nil {
			return nil, err
		}
		pairs, err := c.query.Values(ctx, document.Document, machineEdges)
		if err != nil {
			return nil, err
		}
		entity, _ := document.Document.RootAttribute(entityAttribute)
		machines = append(machines, machineModel{path: document.Path, entity: entity, states: states, initial: initial, terminal: toSet(terminal), edges: toEdges(pairs)})
	}
	return machines, nil
}

func (c *StateMachineChecker) checkMachines(machines []machineModel) []entities.ValidationIssue {
	issues := []entities.ValidationIssue{}
	for _, machine := range machines {
		known := toSet(machine.states)
		if len(machine.initial) != 1 {
			issues = append(issues, entities.NewBlockingIssue(stateMachineCheck, machine.path, 0, "a state machine needs exactly one initial state"))
		}
		for source := range machine.edges {
			if !known[source] {
				issues = append(issues, entities.NewBlockingIssue(stateMachineCheck, machine.path, 0, "a transition starts from unknown state "+source))
			}
			if machine.terminal[source] {
				issues = append(issues, entities.NewBlockingIssue(stateMachineCheck, machine.path, 0, "terminal state "+source+" has an outgoing transition"))
			}
		}
		for _, state := range machine.states {
			if !machine.terminal[state] && len(machine.edges[state]) == 0 {
				issues = append(issues, entities.NewBlockingIssue(stateMachineCheck, machine.path, 0, "state "+state+" is a dead end and is not terminal"))
			}
		}
		for _, state := range c.graph.Unreachable(machine.states, machine.edges, machine.initial) {
			issues = append(issues, entities.NewBlockingIssue(stateMachineCheck, machine.path, 0, "state "+state+" is unreachable from the initial state"))
		}
	}
	return issues
}

func (c *StateMachineChecker) checkWorkflows(ctx context.Context, set PluginDocumentSet, machines []machineModel) ([]entities.ValidationIssue, error) {
	byEntity := map[string]machineModel{}
	for _, machine := range machines {
		byEntity[machine.entity] = machine
	}
	issues := []entities.ValidationIssue{}
	for _, document := range set.WithRoot(workflowRoot) {
		entity, _ := document.Document.RootAttribute(entityAttribute)
		machine, found := byEntity[entity]
		if !found {
			issues = append(issues, entities.NewBlockingIssue(stateMachineCheck, document.Path, 0, "no state machine is declared for entity "+entity))
			continue
		}
		phases, err := c.query.Values(ctx, document.Document, workflowPhaseState)
		if err != nil {
			return nil, err
		}
		path := phases
		if origin, declared := document.Document.RootAttribute(entersFromAttribute); declared {
			path = append([]string{origin}, phases...)
		}
		known := toSet(machine.states)
		for index, state := range path {
			if !known[state] {
				issues = append(issues, entities.NewBlockingIssue(stateMachineCheck, document.Path, 0, "the "+entity+" state machine has no state "+state))
				continue
			}
			if index == 0 || contains(machine.edges[path[index-1]], state) {
				continue
			}
			issues = append(issues, entities.NewBlockingIssue(stateMachineCheck, document.Path, 0, "the "+entity+" state machine has no transition from "+path[index-1]+" to "+state))
		}
	}
	return issues, nil
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
