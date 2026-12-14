package policies

import "github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"

// WorkflowPosition is where a state sits in a chain of workflows.
type WorkflowPosition struct {
	Workflow entities.Workflow
	Phase    entities.Phase
	InPhase  bool
	Target   string
}

// WorkflowNavigator finds the current phase and the next state of an entity that follows
// a workflow and then its continuation.
type WorkflowNavigator struct{}

// Locate returns the position of a state in the chain. The first workflow of the chain is
// entered from its entry state; every other one continues from the last phase of the previous.
func (WorkflowNavigator) Locate(chain []entities.Workflow, state string) WorkflowPosition {
	if len(chain) == 0 {
		return WorkflowPosition{}
	}
	if state == chain[0].EntersFrom && len(chain[0].Phases) > 0 {
		return WorkflowPosition{Workflow: chain[0], Target: chain[0].Phases[0].State}
	}
	for index, workflow := range chain {
		phase, position, found := workflow.PhaseFor(state)
		if !found {
			continue
		}
		located := WorkflowPosition{Workflow: workflow, Phase: phase, InPhase: true}
		if position+1 < len(workflow.Phases) {
			located.Target = workflow.Phases[position+1].State
			return located
		}
		if index+1 < len(chain) && len(chain[index+1].Phases) > 0 {
			located.Target = chain[index+1].Phases[0].State
		}
		return located
	}
	return WorkflowPosition{Workflow: chain[0]}
}

// SelectWorkflow returns the first workflow whose condition holds, or the default.
func (WorkflowNavigator) SelectWorkflow(selection entities.WorkflowSelection, holds func(condition string) bool) string {
	for _, option := range selection.Cases {
		if holds(option.Condition) {
			return option.Workflow
		}
	}
	return selection.Default
}
