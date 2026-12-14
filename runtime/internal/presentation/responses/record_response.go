package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/record"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	recordNone        = "none"
	recordUnchanged   = "unchanged"
	recordChanged     = "changed"
	recordNoWorkflow  = "-"
	recordRecommended = "*"
	recordOther       = " "
)

// CheckpointTaskResponse is the state a task had when the checkpoint was saved.
type CheckpointTaskResponse struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

// CheckpointLeaseResponse is a lease that was held when the checkpoint was saved.
type CheckpointLeaseResponse struct {
	Task      string `json:"task"`
	Owner     string `json:"owner"`
	ExpiresAt string `json:"expires_at"`
}

// CheckpointResponse is a resumable record of a demand.
type CheckpointResponse struct {
	Demand        string                    `json:"demand"`
	Sequence      int                       `json:"sequence"`
	Path          string                    `json:"path,omitempty"`
	State         string                    `json:"state"`
	Workflow      string                    `json:"workflow,omitempty"`
	Phase         string                    `json:"phase,omitempty"`
	Revision      string                    `json:"revision,omitempty"`
	CreatedAt     string                    `json:"created_at"`
	Harness       string                    `json:"harness,omitempty"`
	NextAction    string                    `json:"next_action"`
	OpenTasks     int                       `json:"open_tasks"`
	OpenDecisions int                       `json:"open_decisions"`
	OpenQuestions int                       `json:"open_questions"`
	LastEvidence  string                    `json:"last_evidence,omitempty"`
	Tasks         []CheckpointTaskResponse  `json:"tasks"`
	Leases        []CheckpointLeaseResponse `json:"leases"`
	Notes         []string                  `json:"notes"`
}

// Lines renders the checkpoint as text.
func (r CheckpointResponse) Lines() []string {
	lines := []string{fmt.Sprintf("checkpoint %d of %s saved at %s", r.Sequence, r.Demand, r.CreatedAt)}
	if r.Path != "" {
		lines = append(lines, "  written to "+r.Path)
	}
	lines = append(lines,
		fmt.Sprintf("  position: state %s, workflow %s, phase %s", r.State, recordText(r.Workflow, recordNoWorkflow), recordText(r.Phase, recordNoWorkflow)),
		fmt.Sprintf("  open: %d tasks, %d decisions, %d questions", r.OpenTasks, r.OpenDecisions, r.OpenQuestions),
		"  last evidence: "+recordText(r.LastEvidence, recordNone),
	)
	for _, task := range r.Tasks {
		lines = append(lines, fmt.Sprintf("  task %-10s %s", task.ID, task.State))
	}
	for _, lease := range r.Leases {
		lines = append(lines, fmt.Sprintf("  lease %s held by %s until %s", lease.Task, lease.Owner, lease.ExpiresAt))
	}
	for _, note := range r.Notes {
		lines = append(lines, "  note: "+note)
	}
	return append(lines, "next: "+r.NextAction)
}

// CheckpointMapper builds the output contract of checkpoints.
type CheckpointMapper struct{}

// ToResponse maps a saved checkpoint.
func (m CheckpointMapper) ToResponse(saved record.CheckpointSaved) CheckpointResponse {
	response := m.toCheckpoint(saved.Checkpoint)
	response.Path = saved.Path
	return response
}

func (CheckpointMapper) toCheckpoint(checkpoint entities.Checkpoint) CheckpointResponse {
	response := CheckpointResponse{
		Demand: checkpoint.Demand, Sequence: checkpoint.Sequence, State: checkpoint.State, Workflow: checkpoint.Workflow, Phase: checkpoint.Phase,
		Revision: checkpoint.Revision, CreatedAt: checkpoint.CreatedAt, Harness: checkpoint.Harness, NextAction: checkpoint.NextAction,
		OpenTasks: checkpoint.OpenTasks, OpenDecisions: checkpoint.OpenDecisions, OpenQuestions: checkpoint.OpenQuestions, LastEvidence: checkpoint.LastEvidence,
		Tasks: []CheckpointTaskResponse{}, Leases: []CheckpointLeaseResponse{}, Notes: append([]string{}, checkpoint.Notes...),
	}
	for _, task := range checkpoint.Tasks {
		response.Tasks = append(response.Tasks, CheckpointTaskResponse{ID: task.ID, State: task.State})
	}
	for _, lease := range checkpoint.Leases {
		response.Leases = append(response.Leases, CheckpointLeaseResponse{Task: lease.Task, Owner: lease.Owner, ExpiresAt: lease.ExpiresAt})
	}
	return response
}

// CheckpointOrientationResponse is the latest checkpoint next to what is true now.
type CheckpointOrientationResponse struct {
	Checkpoint      CheckpointResponse       `json:"checkpoint"`
	CurrentState    string                   `json:"current_state"`
	CurrentPhase    string                   `json:"current_phase,omitempty"`
	CurrentRevision string                   `json:"current_revision,omitempty"`
	StateChanged    bool                     `json:"state_changed"`
	RevisionChanged bool                     `json:"revision_changed"`
	MovedTasks      []CheckpointTaskResponse `json:"tasks_moved_since"`
	Next            NextStepResponse         `json:"next"`
}

// Lines renders the orientation as text: what was recorded, what moved since, what to do now.
func (r CheckpointOrientationResponse) Lines() []string {
	verdicts := map[bool]string{true: recordChanged, false: recordUnchanged}
	lines := r.Checkpoint.Lines()
	lines = lines[:len(lines)-1]
	lines = append(lines,
		"since the checkpoint:",
		fmt.Sprintf("  state %s: now %s", verdicts[r.StateChanged], r.CurrentState),
		fmt.Sprintf("  working tree %s", verdicts[r.RevisionChanged]),
	)
	for _, task := range r.MovedTasks {
		lines = append(lines, fmt.Sprintf("  task %s is now %s", task.ID, task.State))
	}
	lines = append(lines, "recorded next action: "+r.Checkpoint.NextAction)
	return append(lines, "do now: "+recordText(r.Next.Command, r.Next.Reason)+"  ("+r.Next.Reason+")")
}

// CheckpointOrientationMapper builds the output contract of a restored checkpoint.
type CheckpointOrientationMapper struct{}

// ToResponse maps an orientation.
func (CheckpointOrientationMapper) ToResponse(orientation record.CheckpointOrientation) CheckpointOrientationResponse {
	response := CheckpointOrientationResponse{
		Checkpoint: CheckpointMapper{}.toCheckpoint(orientation.Checkpoint), CurrentState: orientation.Current.State, CurrentPhase: orientation.Current.Phase,
		CurrentRevision: orientation.Revision, StateChanged: orientation.StateChanged, RevisionChanged: orientation.RevisionChanged,
		MovedTasks: []CheckpointTaskResponse{}, Next: NextStepMapper{}.ToResponse(orientation.Current),
	}
	for _, task := range orientation.MovedTasks {
		response.MovedTasks = append(response.MovedTasks, CheckpointTaskResponse{ID: task.ID, State: task.State})
	}
	return response
}

// NextStepResponse is what should be done now on one demand.
type NextStepResponse struct {
	Demand   string `json:"demand"`
	Title    string `json:"title"`
	State    string `json:"state"`
	Workflow string `json:"workflow,omitempty"`
	Phase    string `json:"phase,omitempty"`
	Active   bool   `json:"active"`
	Blocked  bool   `json:"blocked"`
	Finished bool   `json:"finished"`
	Command  string `json:"command,omitempty"`
	Reason   string `json:"reason"`
}

// Lines renders the step as one line.
func (r NextStepResponse) Lines() []string {
	verdict := "run " + r.Command
	if r.Blocked {
		verdict = "BLOCKED " + r.Reason + ", then " + r.Command
	}
	if r.Finished {
		verdict = "finished"
	}
	if !r.Blocked && !r.Finished {
		verdict += "  (" + r.Reason + ")"
	}
	return []string{fmt.Sprintf("%s [%s] %s: %s", r.Demand, r.State, r.Title, verdict)}
}

// NextStepMapper builds the output contract of a next step.
type NextStepMapper struct{}

// ToResponse maps a next step.
func (NextStepMapper) ToResponse(step entities.NextStep) NextStepResponse {
	return NextStepResponse{Demand: step.Demand, Title: step.Title, State: step.State, Workflow: step.Workflow, Phase: step.Phase, Active: step.Active, Blocked: step.Blocked, Finished: step.Finished, Command: step.Command, Reason: step.Reason}
}

// ProjectAgendaResponse is what should be worked on now across every demand.
type ProjectAgendaResponse struct {
	Recommended string             `json:"recommended_demand,omitempty"`
	Demands     []NextStepResponse `json:"demands"`
}

// Lines renders the agenda as text, one line per demand, the recommended one marked.
func (r ProjectAgendaResponse) Lines() []string {
	if len(r.Demands) == 0 {
		return []string{"no demand yet: asdd demand create --title <title> --objective <objective> --criterion <criterion>"}
	}
	lines := []string{}
	for _, demand := range r.Demands {
		marker := map[bool]string{true: recordRecommended, false: recordOther}[demand.Demand == r.Recommended]
		lines = append(lines, marker+" "+demand.Lines()[0])
	}
	if r.Recommended == "" {
		return append(lines, "nothing can be worked on now")
	}
	return append(lines, "work on "+r.Recommended+" now")
}

// ProjectAgendaMapper builds the output contract of the agenda of a project.
type ProjectAgendaMapper struct{}

// ToResponse maps an agenda.
func (ProjectAgendaMapper) ToResponse(agenda record.ProjectAgenda) ProjectAgendaResponse {
	response := ProjectAgendaResponse{Recommended: agenda.Recommended, Demands: []NextStepResponse{}}
	for _, step := range agenda.Steps {
		response.Demands = append(response.Demands, NextStepMapper{}.ToResponse(step))
	}
	return response
}

// ChangeResponse is one change request.
type ChangeResponse struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Status      string `json:"status"`
	Authority   string `json:"authority"`
	CreatedAt   string `json:"created_at"`
	Description string `json:"description"`
	Impact      string `json:"impact,omitempty"`
	Resolution  string `json:"resolution,omitempty"`
}

// Lines renders the change request as text.
func (r ChangeResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%s [%s] %s, decided by %s: %s", r.ID, r.Status, r.Type, r.Authority, r.Description)}
	optional := []struct {
		label string
		value string
	}{
		{label: "  impact: ", value: r.Impact},
		{label: "  resolution: ", value: r.Resolution},
	}
	for _, line := range optional {
		if line.value != "" {
			lines = append(lines, line.label+line.value)
		}
	}
	return lines
}

// ChangeMapper builds the output contract of change requests.
type ChangeMapper struct{}

// ToResponse maps a change request.
func (ChangeMapper) ToResponse(change entities.ChangeRecord) ChangeResponse {
	return ChangeResponse{ID: change.ID, Type: change.Type, Status: change.Status, Authority: change.Authority, CreatedAt: change.CreatedAt, Description: change.Description, Impact: change.Impact, Resolution: change.Resolution}
}

// ChangeListResponse is the change control register of a demand.
type ChangeListResponse struct {
	Demand  string           `json:"demand"`
	Changes []ChangeResponse `json:"changes"`
}

// Lines renders the register as text.
func (r ChangeListResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%s: %d change requests", r.Demand, len(r.Changes))}
	for _, change := range r.Changes {
		lines = append(lines, indent(change.Lines())...)
	}
	return lines
}

// ChangeListMapper builds the output contract of the change control register.
type ChangeListMapper struct{}

// ToResponse maps a register.
func (ChangeListMapper) ToResponse(register entities.ChangeRegister) ChangeListResponse {
	response := ChangeListResponse{Demand: register.Demand, Changes: []ChangeResponse{}}
	for _, change := range register.Changes {
		response.Changes = append(response.Changes, ChangeMapper{}.ToResponse(change))
	}
	return response
}

// ChangeOutcomeResponse is what a command did to a change request and to its demand.
type ChangeOutcomeResponse struct {
	Demand      string               `json:"demand"`
	Change      ChangeResponse       `json:"change"`
	Path        string               `json:"path"`
	Evidence    string               `json:"evidence,omitempty"`
	Reopened    bool                 `json:"specification_reopened"`
	Transitions []TransitionResponse `json:"transitions"`
	Next        string               `json:"next"`
}

// Lines renders the outcome as text.
func (r ChangeOutcomeResponse) Lines() []string {
	lines := append(r.Change.Lines(), "  written to "+r.Path)
	if r.Evidence != "" {
		lines = append(lines, "  attested by "+r.Evidence)
	}
	for _, transition := range r.Transitions {
		lines = append(lines, indent(transition.Lines())...)
	}
	if r.Reopened {
		lines = append(lines, "  the master specification is a draft again: update it and have it approved before the work continues")
	}
	return append(lines, "next: "+r.Next)
}

// ChangeOutcomeMapper builds the output contract of a command over a change request.
type ChangeOutcomeMapper struct{}

// ToResponse maps an outcome.
func (m ChangeOutcomeMapper) ToResponse(outcome record.ChangeOutcome) ChangeOutcomeResponse {
	return ChangeOutcomeResponse{
		Demand: outcome.Demand, Change: ChangeMapper{}.ToResponse(outcome.Change), Path: outcome.Path, Evidence: outcome.Evidence, Reopened: outcome.Reopened,
		Transitions: TransitionMapper{}.ToResponses(outcome.Transition), Next: m.next(outcome),
	}
}

// next names the command that follows from the status of the change.
func (ChangeOutcomeMapper) next(outcome record.ChangeOutcome) string {
	if outcome.Reopened {
		return "asdd demand next"
	}
	instructions := map[string]string{
		"proposed": "asdd change approve " + outcome.Change.ID + " --authority " + outcome.Change.Authority,
		"approved": "apply the change (asdd task add --change " + outcome.Change.ID + " for new work), then asdd change apply " + outcome.Change.ID,
		"rejected": "asdd demand next",
		"applied":  "asdd demand next",
	}
	return instructions[outcome.Change.Status]
}

// DebtResponse is one technical debt entry.
type DebtResponse struct {
	ID          string   `json:"id"`
	Demand      string   `json:"demand"`
	Severity    string   `json:"severity"`
	Origin      string   `json:"origin"`
	Decision    string   `json:"decision"`
	Description string   `json:"description"`
	Locations   []string `json:"locations"`
	Remediation string   `json:"remediation,omitempty"`
	Path        string   `json:"path,omitempty"`
}

// Lines renders the debt as text.
func (r DebtResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%s %s [%s] %s risk, %s: %s", r.Demand, r.ID, r.Decision, r.Severity, r.Origin, r.Description)}
	optional := []struct {
		label string
		value string
	}{
		{label: "  at: ", value: strings.Join(r.Locations, ", ")},
		{label: "  remediation: ", value: r.Remediation},
		{label: "  written to ", value: r.Path},
	}
	for _, line := range optional {
		if line.value != "" {
			lines = append(lines, line.label+line.value)
		}
	}
	return lines
}

// DebtMapper builds the output contract of technical debt.
type DebtMapper struct{}

// ToResponse maps a recorded debt.
func (m DebtMapper) ToResponse(recorded record.DebtRecorded) DebtResponse {
	response := m.toDebt(recorded.Item)
	response.Path = recorded.Path
	return response
}

// ToList maps several debt entries.
func (m DebtMapper) ToList(items []entities.DebtItem) DebtListResponse {
	list := DebtListResponse{Debts: []DebtResponse{}}
	for _, item := range items {
		list.Debts = append(list.Debts, m.toDebt(item))
	}
	return list
}

func (DebtMapper) toDebt(item entities.DebtItem) DebtResponse {
	return DebtResponse{ID: item.ID, Demand: item.Demand, Severity: item.Severity, Origin: item.Origin, Decision: item.Status, Description: item.Description, Locations: append([]string{}, item.Locations...), Remediation: item.Remediation}
}

// DebtListResponse is the technical debt of a demand or of a project.
type DebtListResponse struct {
	Debts []DebtResponse `json:"debts"`
}

// Lines renders the debt entries as text.
func (r DebtListResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%d debt entries", len(r.Debts))}
	for _, debt := range r.Debts {
		lines = append(lines, indent(debt.Lines())...)
	}
	return lines
}

// KnowledgeResponse is one durable fact about the project.
type KnowledgeResponse struct {
	ID         string `json:"id"`
	Domain     string `json:"domain"`
	Title      string `json:"title"`
	Text       string `json:"text"`
	Source     string `json:"source,omitempty"`
	Confidence string `json:"confidence,omitempty"`
	Path       string `json:"path,omitempty"`
}

// Lines renders the entry as text.
func (r KnowledgeResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%s/%s: %s", r.Domain, r.ID, r.Title), "  " + r.Text}
	optional := []struct {
		label string
		value string
	}{
		{label: "  source: ", value: r.Source},
		{label: "  confidence: ", value: r.Confidence},
		{label: "  written to ", value: r.Path},
	}
	for _, line := range optional {
		if line.value != "" {
			lines = append(lines, line.label+line.value)
		}
	}
	return lines
}

// KnowledgeMapper builds the output contract of the knowledge base.
type KnowledgeMapper struct{}

// ToResponse maps a recorded entry.
func (m KnowledgeMapper) ToResponse(recorded record.KnowledgeRecorded) KnowledgeResponse {
	response := m.toEntry(recorded.Entry)
	response.Path = recorded.Path
	return response
}

// ToList maps the knowledge bases of a project.
func (m KnowledgeMapper) ToList(bases []entities.KnowledgeBase) KnowledgeListResponse {
	list := KnowledgeListResponse{Entries: []KnowledgeResponse{}}
	for _, base := range bases {
		for _, entry := range base.Entries {
			list.Entries = append(list.Entries, m.toEntry(entry))
		}
	}
	return list
}

func (KnowledgeMapper) toEntry(entry entities.KnowledgeEntry) KnowledgeResponse {
	return KnowledgeResponse{ID: entry.ID, Domain: entry.Domain, Title: entry.Title, Text: entry.Text, Source: entry.Source, Confidence: entry.Confidence}
}

// KnowledgeListResponse is the knowledge base of a project.
type KnowledgeListResponse struct {
	Entries []KnowledgeResponse `json:"entries"`
}

// Lines renders the knowledge base as text.
func (r KnowledgeListResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%d knowledge entries", len(r.Entries))}
	for _, entry := range r.Entries {
		lines = append(lines, indent(entry.Lines())...)
	}
	return lines
}

func recordText(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
