package composition

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/agent"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/record"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/specification"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

// SpecificationUseCases are the use cases of specification skeletons, traceability and plan changes.
type SpecificationUseCases struct {
	NewMaster   *specification.CreateMasterSpecificationUseCase
	NewTask     *specification.CreateTaskSpecificationUseCase
	BuildTrace  *specification.BuildTraceabilityUseCase
	ShowTrace   *specification.ShowTraceabilityUseCase
	AddTask     *specification.AddTaskUseCase
	ReleaseTask *specification.ReleaseTaskUseCase
}

// RecordUseCases are the use cases of the records a demand keeps while it runs and of the
// orientation across demands.
type RecordUseCases struct {
	SaveCheckpoint    *record.SaveCheckpointUseCase
	RestoreCheckpoint *record.RestoreCheckpointUseCase
	AddChange         *record.AddChangeUseCase
	ListChanges       *record.ListChangesUseCase
	ResolveChange     *record.ResolveChangeUseCase
	AddDebt           *record.AddDebtUseCase
	ListDebt          *record.ListDebtUseCase
	AddKnowledge      *record.AddKnowledgeUseCase
	ListKnowledge     *record.ListKnowledgeUseCase
	NextWork          *record.NextWorkUseCase
}

// AgentUseCases are the use cases of the agent registry and of routing.
type AgentUseCases struct {
	List  *agent.ListAgentsUseCase
	Route *agent.RouteAgentUseCase
}

// Specification builds the use cases of specification skeletons, traceability and plan changes.
func (c *Container) Specification() SpecificationUseCases {
	k := c.Kernel
	specifications := xmlstore.NewSpecificationRepository(c.Project, c.Engine, c.SchemaCatalog)
	renderer := xmlstore.NewSpecificationRenderer(c.Resources)
	changes := xmlstore.NewChangeRegisterRepository(c.Project, c.Engine, c.SchemaCatalog)
	return SpecificationUseCases{
		NewMaster:   specification.NewCreateMasterSpecificationUseCase(k.Flow, k.Documents, specifications, renderer, k.Clock),
		NewTask:     specification.NewCreateTaskSpecificationUseCase(k.Flow, k.Documents, specifications, renderer),
		BuildTrace:  specification.NewBuildTraceabilityUseCase(k.Flow, k.Verification, specifications),
		ShowTrace:   specification.NewShowTraceabilityUseCase(k.Flow, specifications),
		AddTask:     specification.NewAddTaskUseCase(k.Flow, k.Tasks, k.Documents, changes, specifications),
		ReleaseTask: specification.NewReleaseTaskUseCase(k.Flow, k.Tasks, k.Store, k.Transitions, k.Clock),
	}
}

// Record builds the use cases of checkpoints, change requests, technical debt, knowledge and
// the orientation across demands.
func (c *Container) Record() RecordUseCases {
	k := c.Kernel
	specifications := xmlstore.NewSpecificationRepository(c.Project, c.Engine, c.SchemaCatalog)
	checkpoints := xmlstore.NewCheckpointRepository(c.Project, c.Engine, c.SchemaCatalog)
	changes := xmlstore.NewChangeRegisterRepository(c.Project, c.Engine, c.SchemaCatalog)
	debts := xmlstore.NewDebtRegisterRepository(c.Project, c.Engine, c.SchemaCatalog)
	knowledge := xmlstore.NewKnowledgeRepository(c.Project, c.Engine, c.SchemaCatalog)
	advisor := record.NewNextStepAdvisor(k.Flow, k.Gates, k.Tasks, k.Store, k.Governance, specifications)
	return RecordUseCases{
		SaveCheckpoint:    record.NewSaveCheckpointUseCase(k.Flow, k.Tasks, k.Evidence, k.Store, k.Revisions, k.Clock, checkpoints, advisor),
		RestoreCheckpoint: record.NewRestoreCheckpointUseCase(k.Flow, k.Tasks, k.Revisions, checkpoints, advisor),
		AddChange:         record.NewAddChangeUseCase(k.Flow, k.Tasks, k.Evidence, k.Protocol, k.Governance, k.Clock, changes),
		ListChanges:       record.NewListChangesUseCase(k.Flow, changes),
		ResolveChange:     record.NewResolveChangeUseCase(k.Flow, k.Documents, k.Evidence, k.Transitions, k.Protocol, k.Governance, k.Revisions, changes, specifications),
		AddDebt:           record.NewAddDebtUseCase(k.Flow, k.Evidence, debts),
		ListDebt:          record.NewListDebtUseCase(k.Flow, k.Documents, debts),
		AddKnowledge:      record.NewAddKnowledgeUseCase(k.Documents, k.Evidence, knowledge),
		ListKnowledge:     record.NewListKnowledgeUseCase(knowledge),
		NextWork:          record.NewNextWorkUseCase(k.Documents, advisor),
	}
}

// Agent builds the use cases of the agent registry and of routing.
func (c *Container) Agent() AgentUseCases {
	k := c.Kernel
	registries := xmlstore.NewAgentRegistryRepository(c.Resources, c.Project)
	return AgentUseCases{
		List:  agent.NewListAgentsUseCase(registries),
		Route: agent.NewRouteAgentUseCase(k.Flow, k.Tasks, k.Governance, k.Facts, k.Capabilities, k.Protocol, k.Store, k.Clock, registries),
	}
}
