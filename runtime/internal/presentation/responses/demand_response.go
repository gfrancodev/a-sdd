package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/demand"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/status"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/task"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// CriterionResponse is an acceptance criterion.
type CriterionResponse struct {
	ID         string   `json:"id"`
	Text       string   `json:"text,omitempty"`
	Capability string   `json:"capability,omitempty"`
	Status     string   `json:"status,omitempty"`
	Method     string   `json:"method,omitempty"`
	Evidence   []string `json:"evidence,omitempty"`
	Notes      string   `json:"notes,omitempty"`
}

// DemandResponse is the record of a demand.
type DemandResponse struct {
	ID             string              `json:"id"`
	Title          string              `json:"title"`
	State          string              `json:"state"`
	Delivery       string              `json:"delivery"`
	DeliveryTarget string              `json:"delivery_target"`
	Workflow       string              `json:"workflow,omitempty"`
	Type           string              `json:"type,omitempty"`
	Complexity     string              `json:"complexity,omitempty"`
	Risk           string              `json:"risk,omitempty"`
	Objective      string              `json:"objective,omitempty"`
	Active         bool                `json:"active,omitempty"`
	Criteria       []CriterionResponse `json:"criteria"`
}

// Lines renders the demand as text.
func (r DemandResponse) Lines() []string {
	return []string{strings.TrimRight(fmt.Sprintf("%s [%s] %s %s", r.ID, r.State, r.Title, r.Workflow), " ")}
}

// DemandMapper builds the output contract of demands.
type DemandMapper struct{}

// ToResponse maps a demand.
func (DemandMapper) ToResponse(record entities.Demand) DemandResponse {
	response := DemandResponse{ID: record.ID, Title: record.Title, State: record.State, Delivery: record.Delivery, DeliveryTarget: record.DeliveryTarget, Workflow: record.Classification.Workflow, Type: record.Classification.Type, Complexity: record.Classification.Complexity, Risk: record.Classification.Risk, Objective: record.Objective, Criteria: []CriterionResponse{}}
	for _, criterion := range record.Criteria {
		response.Criteria = append(response.Criteria, CriterionResponse{ID: criterion.ID, Text: criterion.Text, Capability: criterion.Capability})
	}
	return response
}

// DemandListResponse is the list of demands.
type DemandListResponse struct {
	Demands []DemandResponse `json:"demands"`
}

// Lines renders the list as text.
func (r DemandListResponse) Lines() []string {
	lines := []string{}
	for _, item := range r.Demands {
		marker := map[bool]string{true: "*", false: " "}[item.Active]
		lines = append(lines, marker+" "+item.Lines()[0])
	}
	return lines
}

// DemandListMapper builds the output contract of the list of demands.
type DemandListMapper struct{}

// ToResponse maps the summaries.
func (DemandListMapper) ToResponse(summaries []demand.DemandSummary) DemandListResponse {
	list := DemandListResponse{Demands: []DemandResponse{}}
	for _, summary := range summaries {
		item := DemandMapper{}.ToResponse(summary.Demand)
		item.State, item.Active = summary.State, summary.Active
		list.Demands = append(list.Demands, item)
	}
	return list
}

// TaskResponse is a task of a task graph.
type TaskResponse struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	State        string   `json:"state"`
	Priority     string   `json:"priority,omitempty"`
	Required     bool     `json:"required"`
	Milestone    string   `json:"milestone,omitempty"`
	Dependencies []string `json:"dependencies"`
	WriteScope   []string `json:"write_scope"`
}

// PhaseResponse is the phase a demand is in.
type PhaseResponse struct {
	ID           string   `json:"id"`
	Title        string   `json:"title,omitempty"`
	Skills       []string `json:"skills"`
	Instructions string   `json:"instructions"`
}

// DemandViewResponse tells an agent where a demand is and what to do next.
type DemandViewResponse struct {
	Demand    DemandResponse  `json:"demand"`
	Workflow  string          `json:"workflow,omitempty"`
	Phase     *PhaseResponse  `json:"phase,omitempty"`
	NextState string          `json:"next_state,omitempty"`
	Ready     bool            `json:"ready_to_advance"`
	Gates     []GateResponse  `json:"exit_gates"`
	OpenTasks int             `json:"open_tasks"`
	Workable  []TaskResponse  `json:"workable_tasks"`
	Tasks     []TaskResponse  `json:"tasks"`
	Leases    []LeaseResponse `json:"leases"`
}

// LeaseResponse is the reservation of a task by one executor.
type LeaseResponse struct {
	Task       string   `json:"task"`
	Owner      string   `json:"owner"`
	WriteScope []string `json:"write_scope"`
	AcquiredAt string   `json:"acquired_at"`
	ExpiresAt  string   `json:"expires_at"`
}

// LeaseMapper builds the output contract of leases.
type LeaseMapper struct{}

// ToResponses maps the leases of a demand.
func (LeaseMapper) ToResponses(items []entities.Lease) []LeaseResponse {
	responses := make([]LeaseResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, LeaseResponse{Task: item.Task, Owner: item.Owner, WriteScope: append([]string{}, item.WriteScope...), AcquiredAt: item.AcquiredAt, ExpiresAt: item.ExpiresAt})
	}
	return responses
}

// Lines renders the view as text.
func (r DemandViewResponse) Lines() []string {
	lines := []string{r.Demand.Lines()[0], fmt.Sprintf("workflow: %s  next state: %s  ready to advance: %t  open tasks: %d", r.Workflow, r.NextState, r.Ready, r.OpenTasks)}
	if r.Phase != nil {
		lines = append(lines, "phase: "+r.Phase.ID+"  skills: "+strings.Join(r.Phase.Skills, " "), r.Phase.Instructions)
	}
	for _, gate := range r.Gates {
		lines = append(lines, gate.Lines()...)
	}
	for _, item := range r.Workable {
		lines = append(lines, fmt.Sprintf("workable: %s [%s] %s", item.ID, item.State, item.Title))
	}
	for _, lease := range r.Leases {
		lines = append(lines, fmt.Sprintf("lease: %s held by %s until %s", lease.Task, lease.Owner, lease.ExpiresAt))
	}
	return lines
}

// DemandViewMapper builds the output contract of the view of a demand.
type DemandViewMapper struct{}

// ToResponse maps the view.
func (DemandViewMapper) ToResponse(view demand.DemandView) DemandViewResponse {
	record := DemandMapper{}.ToResponse(view.Position.Demand)
	record.State, record.Delivery = view.Position.State, view.Position.Delivery
	response := DemandViewResponse{Demand: record, Workflow: view.Position.Workflow.ID, NextState: view.Position.Target, Ready: view.Ready, Gates: GateMapper{}.ToResponses(view.Gates), OpenTasks: view.Open, Workable: TaskMapper{}.ToResponses(view.Workable), Tasks: TaskMapper{}.ToResponses(view.Graph.Tasks), Leases: LeaseMapper{}.ToResponses(view.Leases)}
	if view.Position.InPhase {
		skills := append([]string{}, view.Position.Phase.Skills...)
		response.Phase = &PhaseResponse{ID: view.Position.Phase.ID, Title: view.Position.Phase.Title, Skills: skills, Instructions: view.Position.Phase.Instructions}
	}
	return response
}

// TaskMapper builds the output contract of tasks.
type TaskMapper struct{}

// ToResponse maps a task.
func (TaskMapper) ToResponse(item entities.Task) TaskResponse {
	return TaskResponse{ID: item.ID, Title: item.Title, State: item.Status, Priority: item.Priority, Required: item.Required, Milestone: item.Milestone, Dependencies: append([]string{}, item.Dependencies...), WriteScope: append([]string{}, item.WriteScope...)}
}

// ToResponses maps several tasks.
func (m TaskMapper) ToResponses(items []entities.Task) []TaskResponse {
	responses := make([]TaskResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, m.ToResponse(item))
	}
	return responses
}

// TaskBoardResponse is the task graph with what can be worked on.
type TaskBoardResponse struct {
	Demand    string         `json:"demand"`
	OpenTasks int            `json:"open_tasks"`
	Workable  []TaskResponse `json:"workable_tasks"`
	Tasks     []TaskResponse `json:"tasks"`
}

// Lines renders the board as text.
func (r TaskBoardResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%s: %d tasks, %d open, %d workable", r.Demand, len(r.Tasks), r.OpenTasks, len(r.Workable))}
	for _, item := range r.Tasks {
		lines = append(lines, strings.TrimRight(fmt.Sprintf("  %-10s %-16s %s  %s", item.ID, item.State, item.Title, strings.Join(item.Dependencies, " ")), " "))
	}
	return lines
}

// TaskBoardMapper builds the output contract of the task board.
type TaskBoardMapper struct{}

// ToResponse maps the board.
func (TaskBoardMapper) ToResponse(board task.TaskBoard) TaskBoardResponse {
	return TaskBoardResponse{Demand: board.Demand, OpenTasks: board.Open, Workable: TaskMapper{}.ToResponses(board.Workable), Tasks: TaskMapper{}.ToResponses(board.Graph.Tasks)}
}

// TaskOutcomeResponse is what a command did to a task.
type TaskOutcomeResponse struct {
	Demand      string               `json:"demand"`
	Task        string               `json:"task"`
	From        string               `json:"from"`
	State       string               `json:"state"`
	Instruction string               `json:"instruction,omitempty"`
	Criteria    []CriterionResponse  `json:"criteria"`
	Transitions []TransitionResponse `json:"transitions"`
}

// Lines renders the outcome as text.
func (r TaskOutcomeResponse) Lines() []string {
	lines := []string{fmt.Sprintf("task %s: %s -> %s", r.Task, r.From, r.State)}
	for _, transition := range r.Transitions {
		lines = append(lines, indent(transition.Lines())...)
	}
	for _, criterion := range r.Criteria {
		lines = append(lines, fmt.Sprintf("  criterion %s: %s (%s) %s", criterion.ID, criterion.Status, criterion.Method, criterion.Notes))
	}
	if r.Instruction != "" {
		lines = append(lines, "next: "+r.Instruction)
	}
	return lines
}

// TaskOutcomeMapper builds the output contract of task commands.
type TaskOutcomeMapper struct{}

// ToResponse maps the outcome.
func (TaskOutcomeMapper) ToResponse(outcome task.TaskOutcome) TaskOutcomeResponse {
	return TaskOutcomeResponse{Demand: outcome.Demand, Task: outcome.Task.ID, From: outcome.From, State: outcome.State, Instruction: strings.ReplaceAll(outcome.Instruction, "%TASK%", outcome.Task.ID), Criteria: VerificationMapper{}.ToCriteria(outcome.Record), Transitions: TransitionMapper{}.ToResponses(outcome.Transitions)}
}

// VerificationResponse is the result of verifying a whole demand.
type VerificationResponse struct {
	Demand   string              `json:"demand"`
	Passed   bool                `json:"passed"`
	Revision string              `json:"revision"`
	Hooks    HookRunResponse     `json:"hooks"`
	Criteria []CriterionResponse `json:"criteria"`
	Gates    []GateResponse      `json:"gates"`
}

// Lines renders the verification as text.
func (r VerificationResponse) Lines() []string {
	lines := []string{fmt.Sprintf("demand %s verification: passed=%t revision=%s", r.Demand, r.Passed, r.Revision)}
	lines = append(lines, indent(r.Hooks.Lines())...)
	for _, criterion := range r.Criteria {
		lines = append(lines, fmt.Sprintf("  criterion %s: %s (%s) %s", criterion.ID, criterion.Status, criterion.Method, criterion.Notes))
	}
	for _, gate := range r.Gates {
		lines = append(lines, indent(gate.Lines())...)
	}
	return lines
}

// VerificationMapper builds the output contracts of verification.
type VerificationMapper struct{}

// ToResponse maps the verification of a demand.
func (m VerificationMapper) ToResponse(verification demand.DemandVerification) VerificationResponse {
	return VerificationResponse{Demand: verification.Demand, Passed: verification.Passed, Revision: verification.Record.Revision, Hooks: HookRunMapper{}.ToResponse(verification.Hooks), Criteria: m.ToCriteria(verification.Record), Gates: GateMapper{}.ToResponses(verification.Gates)}
}

// ToCriteria maps the criteria of a verification record.
func (VerificationMapper) ToCriteria(record entities.VerificationRecord) []CriterionResponse {
	criteria := []CriterionResponse{}
	for _, result := range record.Criteria {
		criteria = append(criteria, CriterionResponse{ID: result.Criterion.ID, Text: result.Criterion.Text, Capability: result.Criterion.Capability, Status: result.Status, Method: result.Method, Evidence: result.Evidence, Notes: result.Notes})
	}
	return criteria
}

// ClosureResponse is the closing record of a demand.
type ClosureResponse struct {
	Demand     string            `json:"demand"`
	Delivery   string            `json:"delivery"`
	Revision   string            `json:"revision"`
	Summary    string            `json:"summary"`
	Objectives map[string]string `json:"objectives"`
	Gates      map[string]string `json:"gates"`
	Gaps       []string          `json:"gaps"`
}

// Lines renders the closure as text.
func (r ClosureResponse) Lines() []string {
	lines := []string{fmt.Sprintf("closure of %s written: delivery %s", r.Demand, r.Delivery)}
	for gate, state := range r.Gates {
		lines = append(lines, "  gate "+gate+": "+state)
	}
	return lines
}

// ClosureMapper builds the output contract of closing records.
type ClosureMapper struct{}

// ToResponse maps a closure.
func (ClosureMapper) ToResponse(closure entities.Closure) ClosureResponse {
	response := ClosureResponse{Demand: closure.Demand, Delivery: closure.Delivery, Revision: closure.Revision, Summary: closure.Summary, Objectives: map[string]string{}, Gates: map[string]string{}, Gaps: []string{}}
	for _, objective := range closure.Objectives {
		response.Objectives[objective.Ref] = objective.Status
	}
	for _, gate := range closure.Gates {
		response.Gates[gate.Ref] = gate.Status
	}
	for _, gap := range closure.Gaps {
		response.Gaps = append(response.Gaps, gap.Text)
	}
	return response
}

// StatusResponse orients an agent at the start of a session.
type StatusResponse struct {
	Initialized bool            `json:"initialized"`
	ProjectRoot string          `json:"project_root"`
	Repository  bool            `json:"git_repository"`
	Branch      string          `json:"branch,omitempty"`
	TreeState   string          `json:"tree_state,omitempty"`
	Project     *ProjectSummary `json:"project,omitempty"`
	Demand      *DemandResponse `json:"active_demand,omitempty"`
	Phase       string          `json:"phase,omitempty"`
	NextState   string          `json:"next_state,omitempty"`
	OpenTasks   int             `json:"open_tasks"`
	Next        string          `json:"next"`
}

// ProjectSummary is the record of the project in the status.
type ProjectSummary struct {
	Name              string `json:"name"`
	State             string `json:"state"`
	Protocol          string `json:"protocol"`
	Profile           string `json:"profile"`
	GovernanceHash    string `json:"governance_hash"`
	GovernanceValid   bool   `json:"governance_valid"`
	GovernanceDrifted bool   `json:"governance_drifted"`
}

// Lines renders the status as text.
func (r StatusResponse) Lines() []string {
	lines := []string{fmt.Sprintf("project: %s  initialized: %t  git: %t %s %s", r.ProjectRoot, r.Initialized, r.Repository, r.Branch, r.TreeState)}
	if r.Project != nil {
		lines = append(lines, fmt.Sprintf("state: %s  profile: %s  governance: %s valid=%t drifted=%t", r.Project.State, r.Project.Profile, r.Project.GovernanceHash, r.Project.GovernanceValid, r.Project.GovernanceDrifted))
	}
	if r.Demand != nil {
		lines = append(lines, "active demand: "+r.Demand.Lines()[0], fmt.Sprintf("phase: %s  next state: %s  open tasks: %d", r.Phase, r.NextState, r.OpenTasks))
	}
	return append(lines, "next: "+r.Next)
}

// StatusMapper builds the output contract of the status.
type StatusMapper struct{}

// ToResponse maps the orientation.
func (StatusMapper) ToResponse(orientation status.Orientation) StatusResponse {
	response := StatusResponse{Initialized: orientation.Initialized, ProjectRoot: orientation.ProjectRoot, Repository: orientation.Repository, Branch: orientation.Revision.Branch, OpenTasks: orientation.OpenTasks, Next: orientation.Next}
	if orientation.Repository {
		response.TreeState = orientation.Revision.TreeState()
	}
	if orientation.Initialized {
		response.Project = &ProjectSummary{Name: orientation.Project.Name, State: orientation.Project.State, Protocol: orientation.Project.Protocol, Profile: orientation.Project.Profile, GovernanceHash: orientation.Governance.Hash, GovernanceValid: orientation.Governance.Valid(), GovernanceDrifted: orientation.Drifted}
	}
	if orientation.Active != "" {
		record := DemandMapper{}.ToResponse(orientation.Position.Demand)
		record.State, record.Delivery = orientation.Position.State, orientation.Position.Delivery
		response.Demand, response.Phase, response.NextState = &record, orientation.Position.Phase.ID, orientation.Position.Target
	}
	return response
}
