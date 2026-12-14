package xmlstore

import (
	"context"
	"regexp"
	"strings"
	"sync"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	stateMachinePattern  = "protocol/state-machines/*.xml"
	workflowPattern      = "protocol/workflows/*.xml"
	workflowIndexPath    = "protocol/workflow.xml"
	conditionsPath       = "protocol/conditions.xml"
	gatesPattern         = "gates/*.xml"
	lifecyclePath        = "hooks/lifecycle.xml"
	hooksPath            = "hooks/registry.xml"
	capabilitiesPath     = "registries/capabilities.xml"
	policyCatalogPattern = "governance/defaults/*.xml"
	profileDirectory     = "governance/profiles/"
	protocolPolicyGlob   = "policies/*.xml"
	xmlExtension         = ".xml"
)

var skillReference = regexp.MustCompile(`<use-skill\s+ref="([^"]+)"`)

// ProtocolRepository reads the protocol documents of the plugin and keeps them in memory.
type ProtocolRepository struct {
	resources interfaces.ResourceStore
	mutex     sync.Mutex
	machines  map[string]entities.StateMachine
	workflows map[string]entities.Workflow
	gates     map[string]entities.Gate
}

// NewProtocolRepository creates the repository over the plugin sources.
func NewProtocolRepository(resources interfaces.ResourceStore) *ProtocolRepository {
	return &ProtocolRepository{resources: resources}
}

// StateMachine returns the state machine of an entity.
func (r *ProtocolRepository) StateMachine(ctx context.Context, entity string) (entities.StateMachine, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.machines == nil {
		machines, err := r.loadStateMachines(ctx)
		if err != nil {
			return entities.StateMachine{}, err
		}
		r.machines = machines
	}
	machine, found := r.machines[entity]
	if !found {
		return entities.StateMachine{}, domainerrors.New(domainerrors.ResourceNotFound, "state machine of "+entity)
	}
	return machine, nil
}

// Workflow returns a workflow by identifier.
func (r *ProtocolRepository) Workflow(ctx context.Context, id string) (entities.Workflow, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.workflows == nil {
		workflows, err := r.loadWorkflows(ctx)
		if err != nil {
			return entities.Workflow{}, err
		}
		r.workflows = workflows
	}
	workflow, found := r.workflows[id]
	if !found {
		return entities.Workflow{}, domainerrors.New(domainerrors.WorkflowUnknown, id)
	}
	return workflow, nil
}

// WorkflowSelection returns the rule that picks the workflow of a demand.
func (r *ProtocolRepository) WorkflowSelection(ctx context.Context) (entities.WorkflowSelection, error) {
	model := workflowIndexModel{}
	if err := decodeResource(ctx, r.resources, workflowIndexPath, &model); err != nil {
		return entities.WorkflowSelection{}, err
	}
	selection := entities.WorkflowSelection{Default: model.Default.Workflow}
	for _, item := range model.Cases {
		selection.Cases = append(selection.Cases, entities.WorkflowCase{Condition: item.Condition, Workflow: item.Workflow})
	}
	return selection, nil
}

// Conditions returns the named conditions.
func (r *ProtocolRepository) Conditions(ctx context.Context) (entities.ConditionSet, error) {
	model := conditionsModel{}
	if err := decodeResource(ctx, r.resources, conditionsPath, &model); err != nil {
		return entities.ConditionSet{}, err
	}
	set := entities.ConditionSet{Conditions: map[string]entities.Condition{}}
	for _, item := range model.Conditions {
		condition := entities.Condition{ID: item.ID, Evaluation: item.Evaluation, Description: clean(item.Description)}
		if len(item.Operators) > 0 {
			root := conditionNode(item.Operators[0])
			condition.Root = &root
		}
		set.Conditions[item.ID] = condition
	}
	return set, nil
}

// Gates returns every gate by identifier.
func (r *ProtocolRepository) Gates(ctx context.Context) (map[string]entities.Gate, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.gates != nil {
		return r.gates, nil
	}
	paths, err := r.resources.List(ctx, gatesPattern)
	if err != nil {
		return nil, err
	}
	gates := map[string]entities.Gate{}
	for _, path := range paths {
		model := gatesModel{}
		if err := decodeResource(ctx, r.resources, path, &model); err != nil {
			return nil, err
		}
		for _, item := range model.Gates {
			gate := entities.Gate{ID: item.ID, Scope: item.Scope, Evaluation: item.Evaluation, Enforcement: item.Enforcement, Title: item.Title, Description: clean(item.Description), OnFailure: item.OnFailure}
			for _, check := range item.Checks.Items {
				gate.Checks = append(gate.Checks, gateCheck(check))
			}
			gates[gate.ID] = gate
		}
	}
	r.gates = gates
	return gates, nil
}

// Events returns the lifecycle events by identifier.
func (r *ProtocolRepository) Events(ctx context.Context) (map[string]entities.LifecycleEvent, error) {
	model := lifecycleModel{}
	if err := decodeResource(ctx, r.resources, lifecyclePath, &model); err != nil {
		return nil, err
	}
	events := map[string]entities.LifecycleEvent{}
	for _, item := range model.Events {
		events[item.ID] = entities.LifecycleEvent{ID: item.ID, Scope: item.Scope, Source: item.Source, Blocking: item.Blocking}
	}
	return events, nil
}

// Hooks returns the default hooks of the plugin.
func (r *ProtocolRepository) Hooks(ctx context.Context) ([]entities.Hook, error) {
	model := hooksModel{}
	if err := decodeResource(ctx, r.resources, hooksPath, &model); err != nil {
		return nil, err
	}
	return hooksFromModel(model), nil
}

// Capabilities returns the capabilities the plugin declares.
func (r *ProtocolRepository) Capabilities(ctx context.Context) ([]entities.Capability, error) {
	model := capabilitiesModel{}
	if err := decodeResource(ctx, r.resources, capabilitiesPath, &model); err != nil {
		return nil, err
	}
	return capabilitiesFromModel(model), nil
}

// PolicyDefinitions returns every policy the catalogs define.
func (r *ProtocolRepository) PolicyDefinitions(ctx context.Context) ([]entities.PolicyDefinition, error) {
	paths, err := r.resources.List(ctx, policyCatalogPattern)
	if err != nil {
		return nil, err
	}
	definitions := []entities.PolicyDefinition{}
	for _, path := range paths {
		model := policyCatalogModel{}
		if err := decodeResource(ctx, r.resources, path, &model); err != nil {
			return nil, err
		}
		for _, item := range model.Definitions {
			definition := entities.PolicyDefinition{ID: item.ID, Domain: model.Domain, Type: entities.PolicyType(item.Type), Default: item.Default, Protected: item.Protected, Description: clean(item.Description)}
			if item.Minimum != nil {
				definition.HasMinimum, definition.Minimum = true, *item.Minimum
			}
			if item.Maximum != nil {
				definition.HasMaximum, definition.Maximum = true, *item.Maximum
			}
			for _, option := range item.Options {
				definition.Options = append(definition.Options, entities.PolicyOption{Value: option.Value, Description: clean(option.Text)})
			}
			definitions = append(definitions, definition)
		}
	}
	return definitions, nil
}

// Profile returns a governance profile as a layer.
func (r *ProtocolRepository) Profile(ctx context.Context, id string) (entities.GovernanceLayerDocument, error) {
	path := profileDirectory + id + xmlExtension
	model := profileModel{}
	if err := decodeResource(ctx, r.resources, path, &model); err != nil {
		return entities.GovernanceLayerDocument{}, err
	}
	return entities.GovernanceLayerDocument{Layer: entities.LayerProfile, Source: path, Profile: id, Assignments: assignments(model.Policies)}, nil
}

// Policies returns the machine readable parts of the behavioural policies.
func (r *ProtocolRepository) Policies(ctx context.Context) ([]entities.ProtocolPolicy, error) {
	paths, err := r.resources.List(ctx, protocolPolicyGlob)
	if err != nil {
		return nil, err
	}
	policies := []entities.ProtocolPolicy{}
	for _, path := range paths {
		model := protocolPolicyModel{}
		if err := decodeResource(ctx, r.resources, path, &model); err != nil {
			return nil, err
		}
		policy := entities.ProtocolPolicy{ID: model.ID, Parameters: map[string]string{}}
		for _, parameter := range model.Parameters {
			policy.Parameters[parameter.ID] = parameter.Value
		}
		for _, guard := range model.Guards {
			policy.Guards = append(policy.Guards, entities.Guard{ID: guard.ID, Target: guard.Target, Pattern: guard.Pattern, Decision: guard.Decision, UnlessPolicy: guard.UnlessPolicy, Equals: guard.Equals, Reason: clean(guard.Reason), Source: model.ID})
		}
		for _, pattern := range model.Patterns {
			policy.Patterns = append(policy.Patterns, entities.SecretPattern{ID: pattern.ID, Kind: pattern.Kind, Expression: strings.TrimSpace(pattern.Expression)})
		}
		policies = append(policies, policy)
	}
	return policies, nil
}

func (r *ProtocolRepository) loadStateMachines(ctx context.Context) (map[string]entities.StateMachine, error) {
	paths, err := r.resources.List(ctx, stateMachinePattern)
	if err != nil {
		return nil, err
	}
	machines := map[string]entities.StateMachine{}
	for _, path := range paths {
		model := stateMachineModel{}
		if err := decodeResource(ctx, r.resources, path, &model); err != nil {
			return nil, err
		}
		machine := entities.StateMachine{Entity: model.Entity}
		for _, state := range model.States {
			machine.States = append(machine.States, entities.State{ID: state.ID, Initial: state.Initial, Terminal: state.Terminal, Exceptional: state.Exceptional})
		}
		for _, item := range model.Transitions {
			transition := entities.Transition{ID: item.ID, From: strings.Fields(item.From), To: item.To, Authority: item.Authority}
			for _, gate := range item.Gates {
				transition.Gates = append(transition.Gates, gate.Ref)
			}
			for _, event := range item.Events {
				transition.Events = append(transition.Events, event.Event)
			}
			machine.Transitions = append(machine.Transitions, transition)
		}
		machines[machine.Entity] = machine
	}
	return machines, nil
}

func (r *ProtocolRepository) loadWorkflows(ctx context.Context) (map[string]entities.Workflow, error) {
	paths, err := r.resources.List(ctx, workflowPattern)
	if err != nil {
		return nil, err
	}
	workflows := map[string]entities.Workflow{}
	for _, path := range paths {
		model := workflowModel{}
		if err := decodeResource(ctx, r.resources, path, &model); err != nil {
			return nil, err
		}
		workflow := entities.Workflow{ID: model.ID, Entity: model.Entity, EntersFrom: model.EntersFrom, ContinuesWith: model.ContinuesWith, Condition: model.Applicability.Condition, Description: clean(model.Description)}
		for _, item := range model.Phases {
			phase := entities.Phase{ID: item.ID, Title: item.Title, State: item.State, Instructions: strings.TrimSpace(item.Inner)}
			for _, gate := range item.Gates {
				phase.Gates = append(phase.Gates, gate.Ref)
			}
			for _, match := range skillReference.FindAllStringSubmatch(item.Inner, -1) {
				phase.Skills = appendUnique(phase.Skills, match[1])
			}
			workflow.Phases = append(workflow.Phases, phase)
		}
		workflows[workflow.ID] = workflow
	}
	return workflows, nil
}

func conditionNode(model conditionNodeModel) entities.ConditionNode {
	node := entities.ConditionNode{Operator: model.XMLName.Local, Field: model.Field, Value: model.Value, Values: model.Values, Pattern: model.Pattern, Ref: model.Ref}
	for _, child := range model.Children {
		node.Children = append(node.Children, conditionNode(child))
	}
	return node
}

func gateCheck(model gateCheckModel) entities.GateCheck {
	return entities.GateCheck{
		Kind: model.XMLName.Local, ID: model.ID, Description: clean(model.Text), When: model.When, Collection: model.Collection, Bind: model.Bind, Test: model.Test,
		Event: model.Event, Subject: model.Subject, Authority: model.Authority, Entity: model.Entity, In: strings.Fields(model.In),
		Policy: model.Ref, Equals: model.Equals, Resolved: model.Resolved, Ref: model.Ref, Probe: model.Probe,
	}
}

func hooksFromModel(model hooksModel) []entities.Hook {
	hooks := []entities.Hook{}
	for _, item := range model.Hooks {
		hook := entities.Hook{ID: item.ID, Event: item.Event, Order: item.Order, Blocking: item.Blocking, Origin: item.Origin, Description: clean(item.Description), FailureAction: item.OnFailure.Action, MaxRetries: item.OnFailure.MaxRetries}
		for _, condition := range item.When {
			hook.Conditions = append(hook.Conditions, entities.HookCondition{Policy: condition.Policy, Equals: condition.Equals, Condition: condition.Condition})
		}
		for _, step := range item.Steps {
			hook.Steps = append(hook.Steps, entities.HookStep{Capability: step.Capability, Optional: step.Optional})
		}
		hooks = append(hooks, hook)
	}
	return hooks
}

func capabilitiesFromModel(model capabilitiesModel) []entities.Capability {
	capabilities := []entities.Capability{}
	for _, item := range model.Capabilities {
		capability := entities.Capability{ID: item.ID, Category: item.Category, Evidence: item.Evidence, Description: clean(item.Description)}
		for _, provider := range item.Providers {
			capability.Providers = append(capability.Providers, entities.Provider{Type: provider.Type, Reference: provider.Ref, Priority: provider.Priority, Origin: provider.Origin, Confidence: provider.Confidence, TimeoutSeconds: provider.TimeoutSeconds, Shell: provider.Shell, Command: provider.Command, WorkingDirectory: provider.WorkingDirectory})
		}
		capabilities = append(capabilities, capability)
	}
	return capabilities
}

func assignments(models []policyValueModel) []entities.PolicyAssignment {
	values := []entities.PolicyAssignment{}
	for _, model := range models {
		values = append(values, entities.PolicyAssignment{ID: model.ID, Value: model.Value, Locked: model.Locked, Status: entities.PolicyStatus(model.Status), Origin: model.Origin, Decision: model.Decision})
	}
	return values
}

func appendUnique(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}
