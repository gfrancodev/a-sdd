package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// ProtocolRepository reads the protocol documents shipped with the plugin.
type ProtocolRepository interface {
	StateMachine(ctx context.Context, entity string) (entities.StateMachine, error)
	Workflow(ctx context.Context, id string) (entities.Workflow, error)
	WorkflowSelection(ctx context.Context) (entities.WorkflowSelection, error)
	Conditions(ctx context.Context) (entities.ConditionSet, error)
	Gates(ctx context.Context) (map[string]entities.Gate, error)
	Events(ctx context.Context) (map[string]entities.LifecycleEvent, error)
	Hooks(ctx context.Context) ([]entities.Hook, error)
	Capabilities(ctx context.Context) ([]entities.Capability, error)
	PolicyDefinitions(ctx context.Context) ([]entities.PolicyDefinition, error)
	Profile(ctx context.Context, id string) (entities.GovernanceLayerDocument, error)
	Policies(ctx context.Context) ([]entities.ProtocolPolicy, error)
}

// ProjectRepository reads and writes the documents of a project under its state directory.
type ProjectRepository interface {
	// Initialized reports whether the project has a record.
	Initialized(ctx context.Context) bool
	// Record reads the record of the project.
	Record(ctx context.Context) (entities.ProjectRecord, error)
	// SaveRecord writes the record of the project.
	SaveRecord(ctx context.Context, record entities.ProjectRecord) error
	// GovernanceLayer reads one layer; the demand is needed only for the demand layer.
	GovernanceLayer(ctx context.Context, layer entities.GovernanceLayer, demand string) (entities.GovernanceLayerDocument, bool, error)
	// SaveGovernanceLayer writes one layer.
	SaveGovernanceLayer(ctx context.Context, layer entities.GovernanceLayerDocument, demand string) error
	// GovernanceLayers returns the machine, project and demand layers that exist, in inheritance order.
	GovernanceLayers(ctx context.Context, demand string) ([]entities.GovernanceLayerDocument, string, error)
	// SaveEffectiveGovernance writes the compiled governance.
	SaveEffectiveGovernance(ctx context.Context, governance entities.EffectiveGovernance, compiledAt string) error
	// Hooks returns the hooks the project declares.
	Hooks(ctx context.Context) ([]entities.Hook, error)
	// Capabilities returns the capabilities resolved for the project.
	Capabilities(ctx context.Context) ([]entities.Capability, error)

	// Demand reads the record of a demand.
	Demand(ctx context.Context, id string) (entities.Demand, error)
	// Demands lists the identifiers of the demands of the project.
	Demands(ctx context.Context) ([]string, error)
	// SaveDemand writes the record of a demand.
	SaveDemand(ctx context.Context, demand entities.Demand) error
	// ProjectDemandState writes the state and the delivery state of a demand into its record.
	ProjectDemandState(ctx context.Context, id string, state string, delivery string, at string) error

	// TaskGraph reads the task graph of a demand.
	TaskGraph(ctx context.Context, demand string) (entities.TaskGraph, bool, error)
	// SaveTaskGraph writes a task graph the runtime synthesized.
	SaveTaskGraph(ctx context.Context, graph entities.TaskGraph) error
	// ProjectTaskStatus writes the status of a task into the task graph.
	ProjectTaskStatus(ctx context.Context, demand string, task string, status string) error
	// Criteria returns the acceptance criteria of a task, or of the demand when the task is empty.
	Criteria(ctx context.Context, demand string, task string) ([]entities.Criterion, error)
	// ApproveMasterSpecification marks the master specification as approved.
	ApproveMasterSpecification(ctx context.Context, demand string) error

	// Specification returns what traceability needs from the master specification.
	Specification(ctx context.Context, demand string) (entities.SpecificationOutline, bool, error)
	// SaveTraceability writes the traceability matrix of a demand.
	SaveTraceability(ctx context.Context, traceability entities.Traceability) error
	// SaveClosure writes the closing record of a demand.
	SaveClosure(ctx context.Context, closure entities.Closure) error

	// SaveBaseline writes the baseline of a demand.
	SaveBaseline(ctx context.Context, demand string, revision entities.Revision, governanceHash string, at string) error
	// SaveEvidenceRegister writes the evidence register of a demand.
	SaveEvidenceRegister(ctx context.Context, demand string, evidence []entities.Evidence) error
	// SaveVerification writes a verification record.
	SaveVerification(ctx context.Context, record entities.VerificationRecord) error
	// SaveEvidenceOutput stores the output of a run and returns its path and digest.
	SaveEvidenceOutput(ctx context.Context, demand string, name string, content []byte) (string, string, error)
}

// CollectionDocuments resolves a collection to its documents inside a scope.
type CollectionDocuments interface {
	// Documents parses every document of a collection. Missing files are not an error.
	Documents(ctx context.Context, collection string, scope entities.ScopeContext) ([]XMLDocument, error)
	// Validate checks every document of a collection against its schema.
	Validate(ctx context.Context, collection string, scope entities.ScopeContext) (int, []entities.ValidationIssue, error)
}
