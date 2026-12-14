package composition

import (
	"path/filepath"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/controls"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/control"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/demand"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/evidence"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/governance"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/status"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/task"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/resources"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/sqlitestore"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/system"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

const (
	stateDirectory = "state"
	stateDatabase  = "asdd.db"
)

// Kernel holds the services every bounded context builds on.
type Kernel struct {
	Sources   interfaces.WorkspaceStore
	Runner    interfaces.ProcessRunner
	Revisions interfaces.RevisionProvider
	Clock     interfaces.Clock
	Store     interfaces.StateStore
	Protocol  interfaces.ProtocolRepository
	Documents interfaces.ProjectRepository
	Resolver  interfaces.CollectionDocuments
	Builtins  map[string]interfaces.Builtin
	Probes    map[string]interfaces.Probe

	Governance   *services.GovernanceService
	Tasks        *services.TaskStateService
	Facts        *services.FactService
	Capabilities *services.CapabilityService
	Evidence     *services.EvidenceService
	Hooks        *services.HookService
	Gates        *services.GateService
	Transitions  *services.TransitionService
	Flow         *services.DemandFlowService
	Guards       *services.GuardService
	Verification *services.VerificationService
	Readiness    *services.ReadinessService
	Leases       *services.LeaseService
}

// DemandUseCases are the use cases of the demand context.
type DemandUseCases struct {
	Create    *demand.CreateDemandUseCase
	Classify  *demand.ClassifyDemandUseCase
	Inspect   *demand.InspectDemandUseCase
	Advance   *demand.AdvanceDemandUseCase
	Verify    *demand.VerifyDemandUseCase
	Close     *demand.WriteClosureUseCase
	Approve   *demand.ApproveSpecificationUseCase
	Block     *demand.BlockDemandUseCase
	Resume    *demand.ResumeDemandUseCase
	List      *demand.ListDemandsUseCase
	Select    *demand.SelectDemandUseCase
	Criterion *demand.AddCriterionUseCase
}

// TaskUseCases are the use cases of the task context.
type TaskUseCases struct {
	List     *task.ListTasksUseCase
	Prepare  *task.PrepareTasksUseCase
	Start    *task.StartTaskUseCase
	Verify   *task.VerifyTaskUseCase
	Complete *task.CompleteTaskUseCase
	Block    *task.BlockTaskUseCase
	Skip     *task.SkipTaskUseCase
}

// ControlUseCases are the use cases of hooks, gates, capabilities, guards and evidence.
type ControlUseCases struct {
	ListHooks         *control.ListHooksUseCase
	RunHooks          *control.RunHooksUseCase
	ListGates         *control.ListGatesUseCase
	EvaluateGate      *control.EvaluateGateUseCase
	ListCapabilities  *control.ListCapabilitiesUseCase
	ResolveCapability *control.ResolveCapabilityUseCase
	RunCapability     *control.RunCapabilityUseCase
	GuardToolUse      *control.GuardToolUseUseCase
	GuardCompletion   *control.GuardCompletionUseCase
	ListEvidence      *evidence.ListEvidenceUseCase
	ShowEvidence      *evidence.ShowEvidenceUseCase
	Attest            *evidence.AttestUseCase
}

// GovernanceUseCases are the use cases of the governance context the kernel owns.
type GovernanceUseCases struct {
	Show    *governance.ShowGovernanceUseCase
	Compile *governance.CompileGovernanceUseCase
	Set     *governance.SetPolicyUseCase
}

func (c *Container) wireKernel(locations resources.Locations) {
	kernel := &Kernel{
		Sources:  resources.NewDirectoryWorkspace(c.ProjectRoot),
		Runner:   system.NewProcessRunner(),
		Clock:    system.SystemClock{},
		Store:    sqlitestore.NewStateStore(filepath.Join(locations.ProjectState(c.ProjectRoot), stateDirectory, stateDatabase)),
		Protocol: xmlstore.NewProtocolRepository(c.Resources),
		Builtins: map[string]interfaces.Builtin{},
		Probes:   map[string]interfaces.Probe{},
	}
	kernel.Revisions = system.NewGitRevisionProvider(c.ProjectRoot, kernel.Runner)
	kernel.Documents = xmlstore.NewProjectRepository(c.Project, c.Machine, c.Engine)
	kernel.Resolver = xmlstore.NewCollectionResolver(c.Collections, c.SchemaCatalog, c.Engine, c.Frontmatter, c.Resources, c.Project, c.Machine)
	c.Kernel = kernel
	c.wireKernelServices()
	c.wireKernelControls()
	c.wireKernelUseCases()
}

func (c *Container) wireKernelServices() {
	k := c.Kernel
	k.Governance = services.NewGovernanceService(k.Protocol, k.Documents)
	k.Tasks = services.NewTaskStateService(k.Documents, k.Store)
	k.Facts = services.NewFactService(k.Protocol, k.Documents, k.Store, k.Governance, k.Tasks, k.Revisions)
	k.Capabilities = services.NewCapabilityService(k.Protocol, k.Documents, k.Runner, k.Clock, k.Builtins, c.ProjectRoot)
	k.Evidence = services.NewEvidenceService(k.Protocol, k.Documents, k.Store, k.Clock)
	k.Hooks = services.NewHookService(k.Protocol, k.Documents, k.Store, k.Governance, k.Facts, k.Capabilities, k.Evidence, k.Revisions, k.Clock)
	k.Gates = services.NewGateService(k.Protocol, k.Documents, k.Store, k.Resolver, c.Engine, k.Governance, k.Facts, k.Hooks, k.Evidence, k.Tasks, k.Revisions, k.Probes)
	k.Transitions = services.NewTransitionService(k.Protocol, k.Documents, k.Store, k.Gates, k.Hooks, k.Clock)
	k.Flow = services.NewDemandFlowService(k.Protocol, k.Documents, k.Store, k.Transitions)
	k.Guards = services.NewGuardService(k.Protocol, k.Store, k.Governance, k.Tasks, k.Flow, k.Clock, c.ProjectRoot)
	k.Leases = services.NewLeaseService(k.Protocol, k.Store, k.Clock)
	k.Readiness = services.NewReadinessService(k.Documents, k.Store, k.Governance, k.Revisions, k.Clock)
	k.Verification = services.NewVerificationService(k.Documents, k.Store, k.Governance, k.Capabilities, k.Evidence, k.Tasks, k.Revisions, k.Clock)
}

// wireKernelControls fills the registries of builtins and probes. Other contexts add theirs
// to the same maps through controlExtensions.
func (c *Container) wireKernelControls() {
	k := c.Kernel
	kernelControls := controls.NewKernel(controls.KernelDependencies{
		Protocol: k.Protocol, Project: k.Documents, Store: k.Store, State: c.Project, Sources: k.Sources, Governance: k.Governance,
		Tasks: k.Tasks, Evidence: k.Evidence, Guards: k.Guards, Transitions: k.Transitions, Revisions: k.Revisions, Clock: k.Clock,
	})
	for reference, builtin := range kernelControls.Builtins() {
		k.Builtins[reference] = builtin
	}
	for id, probe := range kernelControls.Probes() {
		k.Probes[id] = probe
	}
	for _, extend := range controlExtensions {
		extend(c)
	}
}

func (c *Container) wireKernelUseCases() {
	k := c.Kernel
	locator := task.NewTaskLocator(k.Flow, k.Tasks)
	scopes := control.NewScopeResolver(k.Documents, k.Store)
	c.Demand = DemandUseCases{
		Create:    demand.NewCreateDemandUseCase(k.Documents, k.Store, k.Governance, k.Hooks, k.Clock),
		Classify:  demand.NewClassifyDemandUseCase(k.Protocol, k.Documents, k.Flow, k.Facts, k.Transitions, k.Readiness, k.Clock),
		Inspect:   demand.NewInspectDemandUseCase(k.Flow, k.Gates, k.Tasks, k.Store),
		Advance:   demand.NewAdvanceDemandUseCase(k.Flow, k.Transitions, k.Verification, k.Readiness),
		Verify:    demand.NewVerifyDemandUseCase(k.Flow, k.Hooks, k.Verification, k.Gates),
		Close:     demand.NewWriteClosureUseCase(k.Documents, k.Flow, k.Gates, k.Revisions, k.Clock),
		Approve:   demand.NewApproveSpecificationUseCase(k.Documents, k.Flow, k.Governance, k.Gates, k.Evidence, k.Revisions),
		Block:     demand.NewBlockDemandUseCase(k.Store, k.Flow, k.Transitions),
		Resume:    demand.NewResumeDemandUseCase(k.Store, k.Flow, k.Transitions),
		List:      demand.NewListDemandsUseCase(k.Documents, k.Store, k.Transitions),
		Select:    demand.NewSelectDemandUseCase(k.Documents, k.Store),
		Criterion: demand.NewAddCriterionUseCase(k.Documents, k.Flow),
	}
	c.Task = TaskUseCases{
		List:     task.NewListTasksUseCase(locator),
		Prepare:  task.NewPrepareTasksUseCase(locator, k.Transitions),
		Start:    task.NewStartTaskUseCase(locator, k.Store, k.Transitions, k.Leases, k.Revisions, k.Clock),
		Verify:   task.NewVerifyTaskUseCase(locator, k.Store, k.Governance, k.Hooks, k.Transitions, k.Verification, c.investigator()),
		Complete: task.NewCompleteTaskUseCase(locator, k.Store, k.Governance, k.Transitions, k.Capabilities, k.Evidence, k.Revisions),
		Block:    task.NewBlockTaskUseCase(locator, k.Store, k.Transitions),
		Skip:     task.NewSkipTaskUseCase(locator, k.Store, k.Transitions, k.Evidence, k.Revisions),
	}
	c.Control = ControlUseCases{
		ListHooks:         control.NewListHooksUseCase(k.Protocol, k.Documents, k.Hooks, scopes),
		RunHooks:          control.NewRunHooksUseCase(k.Hooks, scopes),
		ListGates:         control.NewListGatesUseCase(k.Protocol),
		EvaluateGate:      control.NewEvaluateGateUseCase(k.Gates, scopes),
		ListCapabilities:  control.NewListCapabilitiesUseCase(k.Capabilities),
		ResolveCapability: control.NewResolveCapabilityUseCase(k.Capabilities),
		RunCapability:     control.NewRunCapabilityUseCase(k.Capabilities, k.Governance, k.Evidence, k.Revisions, scopes),
		GuardToolUse:      control.NewGuardToolUseUseCase(k.Guards, k.Leases, scopes),
		GuardCompletion:   control.NewGuardCompletionUseCase(k.Guards, scopes),
		ListEvidence:      evidence.NewListEvidenceUseCase(k.Flow, k.Store),
		ShowEvidence:      evidence.NewShowEvidenceUseCase(k.Flow, k.Store, c.Project),
		Attest:            evidence.NewAttestUseCase(k.Flow, k.Evidence, k.Revisions),
	}
	c.Governance = GovernanceUseCases{
		Show:    governance.NewShowGovernanceUseCase(k.Governance),
		Compile: governance.NewCompileGovernanceUseCase(k.Documents, k.Governance, k.Clock),
		Set:     governance.NewSetPolicyUseCase(k.Documents, k.Governance, k.Clock),
	}
	c.Orient = status.NewOrientUseCase(k.Documents, k.Store, k.Governance, k.Facts, k.Flow, k.Tasks, k.Revisions, c.ProjectRoot)
}

// controlExtensions lists the functions through which other bounded contexts register
// their builtins and probes. Each context appends its own entry in its composition file.
var controlExtensions = []func(container *Container){}

// Close releases what the container holds open.
func (c *Container) Close() error {
	if c.Kernel == nil || c.Kernel.Store == nil {
		return nil
	}
	return c.Kernel.Store.Close()
}
