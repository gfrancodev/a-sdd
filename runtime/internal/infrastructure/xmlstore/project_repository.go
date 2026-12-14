package xmlstore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"path"
	"sort"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	projectRecordPath       = "project.xml"
	effectiveGovernancePath = "governance/effective.xml"
	projectHooksPath        = "hooks.xml"
	projectCapabilitiesPath = "capabilities.xml"
	demandsDirectory        = "demands"
	demandsPattern          = "demands/*/demand.xml"
	demandRecordName        = "demand.xml"
	taskGraphName           = "tasks.xml"
	masterName              = "master.xml"
	baselineName            = "baseline.xml"
	traceabilityName        = "traceability.xml"
	closureName             = "closure.xml"
	governanceLayerPrefix   = "governance."
	demandGovernanceName    = "governance.xml"
	evidenceDirectory       = "evidence"
	evidenceRegisterName    = "evidence/index.xml"
	taskDirectory           = "tasks"
	taskSpecificationName   = "spec.xml"
	verificationName        = "verification.xml"
	effectiveGovernanceID   = "governance.effective"
	approvedStatus          = "approved"
	demandElement           = "/demand"
	specificationElement    = "/specification"
	taskByIdentifier        = "//task[@id = $task]"
	taskVariable            = "task"
	logExtension            = ".log"
)

// governanceLayerSource is where one governance layer of a project lives.
type governanceLayerSource struct {
	layer   entities.GovernanceLayer
	machine bool
	path    string
}

var governanceLayerSources = []governanceLayerSource{
	{layer: entities.LayerGlobal, machine: true, path: "governance/global.xml"},
	{layer: entities.LayerOrganization, machine: true, path: "governance/organization.xml"},
	{layer: entities.LayerWorkspace, path: "governance/workspace.xml"},
	{layer: entities.LayerRepository, path: "governance/project.xml"},
}

// ProjectRepository reads and writes the documents of a project.
type ProjectRepository struct {
	project interfaces.WorkspaceStore
	machine interfaces.WorkspaceStore
	engine  interfaces.XMLEngine
}

// NewProjectRepository creates the repository over the state directory of a project
// and the directory of the machine.
func NewProjectRepository(project interfaces.WorkspaceStore, machine interfaces.WorkspaceStore, engine interfaces.XMLEngine) *ProjectRepository {
	return &ProjectRepository{project: project, machine: machine, engine: engine}
}

// Initialized reports whether the project has a record.
func (r *ProjectRepository) Initialized(ctx context.Context) bool {
	return r.project.Exists(ctx, projectRecordPath)
}

// Record reads the record of the project.
func (r *ProjectRepository) Record(ctx context.Context) (entities.ProjectRecord, error) {
	if !r.project.Exists(ctx, projectRecordPath) {
		return entities.ProjectRecord{}, domainerrors.New(domainerrors.ProjectNotInitialized, "run asdd init")
	}
	model := projectModel{}
	if err := r.load(ctx, projectRecordPath, &model); err != nil {
		return entities.ProjectRecord{}, err
	}
	return entities.ProjectRecord{ID: model.ID, Name: strings.TrimSpace(model.Name), Protocol: model.Protocol, Profile: model.Profile, State: model.State, InitializedAt: model.InitializedAt, VCS: model.Repository.VCS, DefaultBranch: model.Repository.DefaultBranch, Provider: model.Repository.Provider}, nil
}

// SaveRecord writes the record of the project.
func (r *ProjectRepository) SaveRecord(ctx context.Context, record entities.ProjectRecord) error {
	model := projectModel{ID: record.ID, Version: documentVersion, Protocol: record.Protocol, Profile: record.Profile, State: record.State, InitializedAt: record.InitializedAt, Name: record.Name}
	model.Repository.VCS, model.Repository.DefaultBranch, model.Repository.Provider = record.VCS, record.DefaultBranch, record.Provider
	return r.save(ctx, projectRecordPath, &model)
}

// GovernanceLayer reads one layer; the demand is needed only for the demand layer.
func (r *ProjectRepository) GovernanceLayer(ctx context.Context, layer entities.GovernanceLayer, demand string) (entities.GovernanceLayerDocument, bool, error) {
	source, store, known := r.layerSource(layer, demand)
	if !known {
		return entities.GovernanceLayerDocument{}, false, domainerrors.New(domainerrors.GovernanceInvalid, "the layer "+string(layer)+" is not stored in a file")
	}
	if !store.Exists(ctx, source.path) {
		return entities.GovernanceLayerDocument{Layer: layer, Source: source.path}, false, nil
	}
	document, err := r.readLayer(ctx, store, source)
	return document, true, err
}

// SaveGovernanceLayer writes one layer, grouping the policies by the first segment of their identifier.
func (r *ProjectRepository) SaveGovernanceLayer(ctx context.Context, layer entities.GovernanceLayerDocument, demand string) error {
	source, store, known := r.layerSource(layer.Layer, demand)
	if !known {
		return domainerrors.New(domainerrors.GovernanceInvalid, "the layer "+string(layer.Layer)+" is not stored in a file")
	}
	model := governanceModel{ID: governanceLayerPrefix + string(layer.Layer), Layer: string(layer.Layer), Version: documentVersion}
	domains := map[string]*governanceDomainModel{}
	order := []string{}
	for _, assignment := range layer.Assignments {
		name, _, _ := strings.Cut(assignment.ID, ".")
		domain, grouped := domains[name]
		if !grouped {
			domain = &governanceDomainModel{ID: name}
			domains[name] = domain
			order = append(order, name)
		}
		domain.Policies = append(domain.Policies, policyValueModel{ID: assignment.ID, Value: assignment.Value, Locked: assignment.Locked, Status: string(assignment.Status), Origin: assignment.Origin, Decision: assignment.Decision})
	}
	sort.Strings(order)
	for _, name := range order {
		model.Domains = append(model.Domains, *domains[name])
	}
	content, err := encodeDocument(source.path, &model)
	if err != nil {
		return err
	}
	return store.Write(ctx, source.path, content)
}

// GovernanceLayers returns the layers that exist, in inheritance order, and the profile of the project.
func (r *ProjectRepository) GovernanceLayers(ctx context.Context, demand string) ([]entities.GovernanceLayerDocument, string, error) {
	layers := []entities.GovernanceLayerDocument{}
	sources := governanceLayerSources
	if demand != "" {
		sources = append(append([]governanceLayerSource{}, sources...), governanceLayerSource{layer: entities.LayerDemand, path: demandPath(demand, demandGovernanceName)})
	}
	for _, source := range sources {
		store := r.project
		if source.machine {
			store = r.machine
		}
		if !store.Exists(ctx, source.path) {
			continue
		}
		layer, err := r.readLayer(ctx, store, source)
		if err != nil {
			return nil, "", err
		}
		layers = append(layers, layer)
	}
	profile, err := r.profile(ctx)
	if err != nil {
		return nil, "", err
	}
	return layers, profile, nil
}

// SaveEffectiveGovernance writes the compiled governance.
func (r *ProjectRepository) SaveEffectiveGovernance(ctx context.Context, governance entities.EffectiveGovernance, compiledAt string) error {
	model := governanceModel{ID: effectiveGovernanceID, Layer: string(entities.LayerEffective), Version: documentVersion, Profile: governance.Profile, Hash: governance.Hash, CompiledAt: compiledAt}
	domains := map[string]*governanceDomainModel{}
	order := []string{}
	for _, id := range governance.Order {
		policy := governance.Policies[id]
		domain, known := domains[policy.Definition.Domain]
		if !known {
			domain = &governanceDomainModel{ID: policy.Definition.Domain}
			domains[policy.Definition.Domain] = domain
			order = append(order, policy.Definition.Domain)
		}
		domain.Policies = append(domain.Policies, policyValueModel{ID: id, Value: policy.Value, Locked: policy.Locked, Status: string(policy.Status), Origin: string(policy.Layer), Decision: policy.Decision})
	}
	sort.Strings(order)
	for _, id := range order {
		model.Domains = append(model.Domains, *domains[id])
	}
	return r.save(ctx, effectiveGovernancePath, &model)
}

// Hooks returns the hooks the project declares.
func (r *ProjectRepository) Hooks(ctx context.Context) ([]entities.Hook, error) {
	if !r.project.Exists(ctx, projectHooksPath) {
		return []entities.Hook{}, nil
	}
	model := hooksModel{}
	if err := r.load(ctx, projectHooksPath, &model); err != nil {
		return nil, err
	}
	return hooksFromModel(model), nil
}

// Capabilities returns the capabilities resolved for the project.
func (r *ProjectRepository) Capabilities(ctx context.Context) ([]entities.Capability, error) {
	if !r.project.Exists(ctx, projectCapabilitiesPath) {
		return []entities.Capability{}, nil
	}
	model := capabilitiesModel{}
	if err := r.load(ctx, projectCapabilitiesPath, &model); err != nil {
		return nil, err
	}
	return capabilitiesFromModel(model), nil
}

// Demand reads the record of a demand.
func (r *ProjectRepository) Demand(ctx context.Context, id string) (entities.Demand, error) {
	location := demandPath(id, demandRecordName)
	if !r.project.Exists(ctx, location) {
		return entities.Demand{}, domainerrors.New(domainerrors.DemandNotFound, id)
	}
	model := demandModel{}
	if err := r.load(ctx, location, &model); err != nil {
		return entities.Demand{}, err
	}
	return demandFromModel(model), nil
}

// Demands lists the identifiers of the demands of the project.
func (r *ProjectRepository) Demands(ctx context.Context) ([]string, error) {
	paths, err := r.project.List(ctx, demandsPattern)
	if err != nil {
		return nil, err
	}
	identifiers := []string{}
	for _, location := range paths {
		identifiers = append(identifiers, path.Base(path.Dir(location)))
	}
	sort.Strings(identifiers)
	return identifiers, nil
}

// SaveDemand writes the record of a demand.
func (r *ProjectRepository) SaveDemand(ctx context.Context, demand entities.Demand) error {
	model := demandToModel(demand)
	return r.save(ctx, demandPath(demand.ID, demandRecordName), &model)
}

// ProjectDemandState writes the state and the delivery state of a demand into its record.
func (r *ProjectRepository) ProjectDemandState(ctx context.Context, id string, state string, delivery string, at string) error {
	return r.updateAttributes(ctx, demandPath(id, demandRecordName), demandElement, nil, map[string]string{"state": state, "delivery": delivery, "updated-at": at})
}

// TaskGraph reads the task graph of a demand.
func (r *ProjectRepository) TaskGraph(ctx context.Context, demand string) (entities.TaskGraph, bool, error) {
	location := demandPath(demand, taskGraphName)
	if !r.project.Exists(ctx, location) {
		return entities.TaskGraph{Demand: demand}, false, nil
	}
	model := taskGraphModel{}
	if err := r.load(ctx, location, &model); err != nil {
		return entities.TaskGraph{}, false, err
	}
	graph := entities.TaskGraph{Demand: model.Demand, Specification: model.Specification}
	for _, milestone := range model.Milestones {
		for _, task := range milestone.Tasks {
			graph.Tasks = append(graph.Tasks, taskFromModel(task, milestone.ID))
		}
	}
	for _, task := range model.Tasks {
		graph.Tasks = append(graph.Tasks, taskFromModel(task, ""))
	}
	return graph, true, nil
}

// SaveTaskGraph writes a task graph the runtime synthesized.
func (r *ProjectRepository) SaveTaskGraph(ctx context.Context, graph entities.TaskGraph) error {
	model := taskGraphModel{Demand: graph.Demand, Specification: graph.Specification, Version: documentVersion}
	for _, task := range graph.Tasks {
		model.Tasks = append(model.Tasks, taskToModel(task))
	}
	return r.save(ctx, demandPath(graph.Demand, taskGraphName), &model)
}

// ProjectTaskStatus writes the status of a task into the task graph.
func (r *ProjectRepository) ProjectTaskStatus(ctx context.Context, demand string, task string, status string) error {
	return r.updateAttributes(ctx, demandPath(demand, taskGraphName), taskByIdentifier, map[string]string{taskVariable: task}, map[string]string{"status": status})
}

// Criteria returns the acceptance criteria of a task, or of the demand when the task is empty.
// Without a specification the criteria of the demand record apply.
func (r *ProjectRepository) Criteria(ctx context.Context, demand string, task string) ([]entities.Criterion, error) {
	location := demandPath(demand, masterName)
	if task != "" {
		location = demandPath(demand, path.Join(taskDirectory, task, taskSpecificationName))
	}
	if r.project.Exists(ctx, location) {
		model := specificationCriteriaModel{}
		if err := r.load(ctx, location, &model); err != nil {
			return nil, err
		}
		return criteriaFromModel(model.Criteria), nil
	}
	record, err := r.Demand(ctx, demand)
	if err != nil {
		return nil, err
	}
	return record.Criteria, nil
}

// ApproveMasterSpecification marks the master specification as approved.
func (r *ProjectRepository) ApproveMasterSpecification(ctx context.Context, demand string) error {
	return r.updateAttributes(ctx, demandPath(demand, masterName), specificationElement, nil, map[string]string{"status": approvedStatus})
}

// Specification returns what traceability needs from the master specification.
func (r *ProjectRepository) Specification(ctx context.Context, demand string) (entities.SpecificationOutline, bool, error) {
	location := demandPath(demand, masterName)
	if !r.project.Exists(ctx, location) {
		return entities.SpecificationOutline{}, false, nil
	}
	model := specificationOutlineModel{}
	if err := r.load(ctx, location, &model); err != nil {
		return entities.SpecificationOutline{}, false, err
	}
	outline := entities.SpecificationOutline{ID: model.ID, Status: model.Status}
	for _, objective := range model.Objectives {
		outline.Objectives = append(outline.Objectives, objective.ID)
	}
	for _, requirement := range model.Functional {
		specified := entities.SpecifiedRequirement{ID: requirement.ID, Objectives: strings.Fields(requirement.Objective)}
		for _, criterion := range model.Criteria {
			if containsField(criterion.Requirement, requirement.ID) {
				specified.Criteria = append(specified.Criteria, criterion.ID)
			}
		}
		outline.Requirements = append(outline.Requirements, specified)
	}
	return outline, true, nil
}

// SaveTraceability writes the traceability matrix of a demand.
func (r *ProjectRepository) SaveTraceability(ctx context.Context, traceability entities.Traceability) error {
	model := traceabilityModel{Demand: traceability.Demand, Version: documentVersion, GeneratedAt: traceability.GeneratedAt, Revision: traceability.Revision}
	for _, trace := range traceability.Traces {
		item := traceModel{Requirement: trace.Requirement, Status: trace.Status}
		for _, link := range trace.Links {
			item.Links = append(item.Links, traceLinkModel{XMLName: xml.Name{Local: link.Kind}, Ref: link.Ref, Status: link.Status})
		}
		model.Traces = append(model.Traces, item)
	}
	return r.save(ctx, demandPath(traceability.Demand, traceabilityName), &model)
}

// SaveClosure writes the closing record of a demand.
func (r *ProjectRepository) SaveClosure(ctx context.Context, closure entities.Closure) error {
	model := closureModel{Demand: closure.Demand, Version: documentVersion, Delivery: closure.Delivery, Revision: closure.Revision, ClosedAt: closure.ClosedAt, Summary: closure.Summary}
	for _, objective := range closure.Objectives {
		model.Objectives = append(model.Objectives, closureObjectiveModel{Ref: objective.Ref, Status: objective.Status, Text: objective.Text})
	}
	for _, gate := range closure.Gates {
		model.Gates = append(model.Gates, closureGateModel{Ref: gate.Ref, Status: gate.Status})
	}
	for _, gap := range closure.Gaps {
		model.Gaps = append(model.Gaps, closureGapModel{ID: gap.ID, Severity: gap.Severity, Text: gap.Text})
	}
	return r.save(ctx, demandPath(closure.Demand, closureName), &model)
}

// SaveBaseline writes the baseline of a demand.
func (r *ProjectRepository) SaveBaseline(ctx context.Context, demand string, revision entities.Revision, governanceHash string, at string) error {
	model := baselineModel{Demand: demand, Version: documentVersion, Revision: revision.Tree, Branch: revision.Branch, TreeState: revision.TreeState(), GovernanceHash: governanceHash, CapturedAt: at}
	return r.save(ctx, demandPath(demand, baselineName), &model)
}

// SaveEvidenceRegister writes the evidence register of a demand, oldest first.
func (r *ProjectRepository) SaveEvidenceRegister(ctx context.Context, demand string, evidence []entities.Evidence) error {
	model := evidenceRegisterModel{Demand: demand, Version: documentVersion}
	for index := len(evidence) - 1; index >= 0; index-- {
		model.Items = append(model.Items, evidenceToModel(evidence[index]))
	}
	return r.save(ctx, demandPath(demand, evidenceRegisterName), &model)
}

// SaveVerification writes a verification record.
func (r *ProjectRepository) SaveVerification(ctx context.Context, record entities.VerificationRecord) error {
	model := verificationModel{Demand: record.Demand, Task: record.Task, Version: documentVersion, Revision: record.Revision}
	for _, criterion := range record.Criteria {
		item := verificationCriterionModel{ID: criterion.Criterion.ID, Status: criterion.Status, Method: criterion.Method, Notes: criterion.Notes}
		for _, reference := range criterion.Evidence {
			item.Evidence = append(item.Evidence, struct {
				Ref string `xml:"ref,attr"`
			}{Ref: reference})
		}
		model.Criteria = append(model.Criteria, item)
	}
	location := demandPath(record.Demand, verificationName)
	if record.Task != "" {
		location = demandPath(record.Demand, path.Join(taskDirectory, record.Task, verificationName))
	}
	return r.save(ctx, location, &model)
}

// SaveEvidenceOutput stores the output of a run and returns its path and digest.
func (r *ProjectRepository) SaveEvidenceOutput(ctx context.Context, demand string, name string, content []byte) (string, string, error) {
	location := demandPath(demand, path.Join(evidenceDirectory, name+logExtension))
	if err := r.project.Write(ctx, location, content); err != nil {
		return "", "", err
	}
	digest := sha256.Sum256(content)
	return location, hex.EncodeToString(digest[:]), nil
}

func (r *ProjectRepository) readLayer(ctx context.Context, store interfaces.WorkspaceStore, source governanceLayerSource) (entities.GovernanceLayerDocument, error) {
	content, err := store.Read(ctx, source.path)
	if err != nil {
		return entities.GovernanceLayerDocument{}, err
	}
	model := governanceModel{}
	if err := decodeContent(source.path, content, &model); err != nil {
		return entities.GovernanceLayerDocument{}, err
	}
	layer := entities.GovernanceLayerDocument{Layer: source.layer, Source: source.path}
	for _, domain := range model.Domains {
		layer.Assignments = append(layer.Assignments, assignments(domain.Policies)...)
	}
	return layer, nil
}

func (r *ProjectRepository) layerSource(layer entities.GovernanceLayer, demand string) (governanceLayerSource, interfaces.WorkspaceStore, bool) {
	if layer == entities.LayerDemand {
		return governanceLayerSource{layer: layer, path: demandPath(demand, demandGovernanceName)}, r.project, true
	}
	for _, source := range governanceLayerSources {
		if source.layer != layer {
			continue
		}
		if source.machine {
			return source, r.machine, true
		}
		return source, r.project, true
	}
	return governanceLayerSource{}, nil, false
}

func containsField(fields string, wanted string) bool {
	for _, field := range strings.Fields(fields) {
		if field == wanted {
			return true
		}
	}
	return false
}

// profile reads the profile of the project. A record that cannot be read is an error: the
// governance must not be compiled as if the project had no profile.
func (r *ProjectRepository) profile(ctx context.Context) (string, error) {
	if !r.project.Exists(ctx, projectRecordPath) {
		return "", nil
	}
	model := projectModel{}
	if err := r.load(ctx, projectRecordPath, &model); err != nil {
		return "", err
	}
	return model.Profile, nil
}

func (r *ProjectRepository) load(ctx context.Context, location string, model xmlModel) error {
	content, err := r.project.Read(ctx, location)
	if err != nil {
		return err
	}
	return decodeContent(location, content, model)
}

func (r *ProjectRepository) save(ctx context.Context, location string, model xmlModel) error {
	content, err := encodeDocument(location, model)
	if err != nil {
		return err
	}
	return r.project.Write(ctx, location, content)
}

func (r *ProjectRepository) updateAttributes(ctx context.Context, location string, expression string, texts map[string]string, attributes map[string]string) error {
	content, err := r.project.Read(ctx, location)
	if err != nil {
		return err
	}
	document, err := r.engine.Parse(ctx, entities.DocumentSource{Label: location, Content: content})
	if err != nil {
		return err
	}
	names := []string{}
	for name := range attributes {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if _, err := r.engine.UpdateAttributes(ctx, document, interfaces.AttributeUpdate{Expression: expression, Texts: texts, Attribute: name, Value: attributes[name]}); err != nil {
			return err
		}
	}
	serialized, err := r.engine.Serialize(ctx, document)
	if err != nil {
		return err
	}
	return r.project.Write(ctx, location, serialized)
}

func demandPath(demand string, name string) string {
	return path.Join(demandsDirectory, demand, name)
}

func demandFromModel(model demandModel) entities.Demand {
	demand := entities.Demand{
		ID: model.ID, Title: strings.TrimSpace(model.Title), Request: strings.TrimSpace(model.Request), Objective: strings.TrimSpace(model.Objective),
		State: model.State, Delivery: model.Delivery, DeliveryTarget: model.DeliveryTarget, CreatedAt: model.CreatedAt, UpdatedAt: model.UpdatedAt,
		Classification: entities.Classification{Fields: map[string]string{}},
	}
	if model.Classification != nil {
		demand.Classification = entities.Classification{Type: model.Classification.Type, Complexity: model.Classification.Complexity, Risk: model.Classification.Risk, Workflow: model.Classification.Workflow, Rationale: strings.TrimSpace(model.Classification.Rationale), Fields: map[string]string{}}
		for _, field := range model.Classification.Fields {
			demand.Classification.Fields[field.ID] = field.Value
		}
	}
	if model.Criteria != nil {
		demand.Criteria = criteriaFromModel(model.Criteria.Items)
	}
	if model.Workspace != nil {
		demand.Workspace = entities.DemandWorkspace{Branch: model.Workspace.Branch, BaseBranch: model.Workspace.BaseBranch, Worktree: model.Workspace.Worktree}
	}
	return demand
}

func demandToModel(demand entities.Demand) demandModel {
	model := demandModel{ID: demand.ID, Version: documentVersion, State: demand.State, Delivery: demand.Delivery, DeliveryTarget: demand.DeliveryTarget, CreatedAt: demand.CreatedAt, UpdatedAt: demand.UpdatedAt, Title: demand.Title, Request: demand.Request, Objective: demand.Objective}
	if demand.Classification.Workflow != "" {
		model.Classification = &classificationModel{Type: demand.Classification.Type, Complexity: demand.Classification.Complexity, Risk: demand.Classification.Risk, Workflow: demand.Classification.Workflow, Rationale: demand.Classification.Rationale}
		names := []string{}
		for name := range demand.Classification.Fields {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			model.Classification.Fields = append(model.Classification.Fields, classificationFieldModel{ID: name, Value: demand.Classification.Fields[name]})
		}
	}
	if len(demand.Criteria) > 0 {
		model.Criteria = &criteriaModel{}
		for _, criterion := range demand.Criteria {
			model.Criteria.Items = append(model.Criteria.Items, criterionModel{ID: criterion.ID, Requirement: criterion.Requirement, Capability: criterion.Capability, Text: criterion.Text})
		}
	}
	if demand.Workspace != (entities.DemandWorkspace{}) {
		model.Workspace = &workspaceModel{Branch: demand.Workspace.Branch, BaseBranch: demand.Workspace.BaseBranch, Worktree: demand.Workspace.Worktree}
	}
	return model
}

func criteriaFromModel(models []criterionModel) []entities.Criterion {
	criteria := []entities.Criterion{}
	for _, model := range models {
		criteria = append(criteria, entities.Criterion{ID: model.ID, Capability: model.Capability, Requirement: model.Requirement, Text: clean(model.Text)})
	}
	return criteria
}

func taskFromModel(model taskModel, milestone string) entities.Task {
	task := entities.Task{ID: model.ID, Title: strings.TrimSpace(model.Title), Objective: strings.TrimSpace(model.Objective), Status: model.Status, Priority: model.Priority, Required: model.Required == nil || *model.Required, Milestone: milestone, Deliverables: model.Deliverables.Items}
	if model.Dependencies != nil {
		for _, dependency := range model.Dependencies.Items {
			task.Dependencies = append(task.Dependencies, dependency.ID)
		}
	}
	if model.Requirements != nil {
		for _, requirement := range model.Requirements.Items {
			task.Requirements = append(task.Requirements, requirement.ID)
		}
	}
	if model.WriteScope != nil {
		task.WriteScope = model.WriteScope.Paths
	}
	return task
}

func taskToModel(task entities.Task) taskModel {
	model := taskModel{ID: task.ID, Status: task.Status, Priority: task.Priority, Title: task.Title, Objective: task.Objective}
	model.Deliverables.Items = task.Deliverables
	if !task.Required {
		optional := false
		model.Required = &optional
	}
	if len(task.Dependencies) > 0 {
		model.Dependencies = &struct {
			Items []struct {
				ID string `xml:"id,attr"`
			} `xml:"task-ref"`
		}{}
	}
	for _, dependency := range task.Dependencies {
		model.Dependencies.Items = append(model.Dependencies.Items, struct {
			ID string `xml:"id,attr"`
		}{ID: dependency})
	}
	if len(task.Requirements) > 0 {
		model.Requirements = &struct {
			Items []struct {
				ID string `xml:"id,attr"`
			} `xml:"requirement-ref"`
		}{}
	}
	for _, requirement := range task.Requirements {
		model.Requirements.Items = append(model.Requirements.Items, struct {
			ID string `xml:"id,attr"`
		}{ID: requirement})
	}
	if len(task.WriteScope) > 0 {
		model.WriteScope = &struct {
			Paths []string `xml:"path"`
		}{Paths: task.WriteScope}
	}
	return model
}

func evidenceToModel(evidence entities.Evidence) evidenceModel {
	model := evidenceModel{ID: evidence.ID, Type: evidence.Type, Status: evidence.Status, Task: evidence.Task, Event: evidence.Event, Hook: evidence.Hook, Capability: evidence.Capability, Subject: evidence.Subject, Authority: evidence.Authority, Attempt: evidence.Attempt, StartedAt: evidence.StartedAt, DurationMS: evidence.DurationMS, Revision: evidence.Revision, TreeState: evidence.TreeState, Output: evidence.Output, Digest: evidence.Digest, Summary: evidence.Summary}
	if evidence.Type == entities.EvidenceCommand {
		code := evidence.ExitCode
		model.ExitCode = &code
	}
	if len(evidence.Command) > 0 {
		command := evidence.Command
		model.Command = &command
	}
	return model
}
