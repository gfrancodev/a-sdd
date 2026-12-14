package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/specification"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	specificationNoLink    = "none"
	specificationChain     = " -> "
	specificationValidate  = "asdd spec validate "
	specificationLinkSplit = " "
)

// SpecificationSkeletonResponse tells where a specification skeleton was written and what is left to fill.
type SpecificationSkeletonResponse struct {
	Kind      string   `json:"kind"`
	ID        string   `json:"id"`
	Demand    string   `json:"demand"`
	Task      string   `json:"task,omitempty"`
	Path      string   `json:"path"`
	Marker    string   `json:"marker"`
	Markers   int      `json:"markers_to_replace"`
	Prefilled []string `json:"prefilled"`
	Next      string   `json:"next"`
}

// Lines renders the skeleton as text.
func (r SpecificationSkeletonResponse) Lines() []string {
	lines := []string{strings.TrimSpace(fmt.Sprintf("wrote %s: %s specification %s of %s %s", r.Path, r.Kind, r.ID, r.Demand, r.Task))}
	for _, prefilled := range r.Prefilled {
		lines = append(lines, "  prefilled "+prefilled)
	}
	return append(lines, fmt.Sprintf("  to fill: %d texts that start with %s", r.Markers, r.Marker), "next: "+r.Next)
}

// SpecificationSkeletonMapper builds the output contract of specification skeletons.
type SpecificationSkeletonMapper struct{}

// ToResponse maps a skeleton.
func (SpecificationSkeletonMapper) ToResponse(skeleton entities.SpecificationSkeleton) SpecificationSkeletonResponse {
	return SpecificationSkeletonResponse{
		Kind: skeleton.Kind, ID: skeleton.ID, Demand: skeleton.Demand, Task: skeleton.Task, Path: skeleton.Path, Marker: entities.SpecificationMarker,
		Markers: skeleton.Markers, Prefilled: append([]string{}, skeleton.Prefills...), Next: "replace every marked text, then run " + specificationValidate + skeleton.Path,
	}
}

// TraceLinkResponse is one link of a requirement in the traceability matrix.
type TraceLinkResponse struct {
	Ref    string `json:"ref"`
	Status string `json:"status,omitempty"`
}

// TraceRowResponse is one requirement followed from its objective to its evidence.
type TraceRowResponse struct {
	Requirement string              `json:"requirement"`
	Status      string              `json:"status"`
	Objectives  []TraceLinkResponse `json:"objectives"`
	Tasks       []TraceLinkResponse `json:"tasks"`
	Criteria    []TraceLinkResponse `json:"criteria"`
	Evidence    []TraceLinkResponse `json:"evidence"`
	Missing     []string            `json:"missing"`
}

// TraceResponse is the traceability matrix of a demand.
type TraceResponse struct {
	Demand       string             `json:"demand"`
	GeneratedAt  string             `json:"generated_at,omitempty"`
	Revision     string             `json:"revision,omitempty"`
	Unproven     int                `json:"unproven"`
	Note         string             `json:"note,omitempty"`
	Requirements []TraceRowResponse `json:"requirements"`
}

// Lines renders the matrix as text: one chain per requirement, then what it lacks.
func (r TraceResponse) Lines() []string {
	if r.Note != "" {
		return []string{r.Demand + ": " + r.Note}
	}
	lines := []string{fmt.Sprintf("%s: %d requirements shown, %d without proof, built %s on %s", r.Demand, len(r.Requirements), r.Unproven, r.GeneratedAt, r.Revision)}
	for _, row := range r.Requirements {
		chain := []string{traceLinks(row.Objectives), row.Requirement, traceLinks(row.Tasks), traceLinks(row.Criteria), traceLinks(row.Evidence)}
		lines = append(lines, fmt.Sprintf("  [%s] %s", row.Status, strings.Join(chain, specificationChain)))
		for _, missing := range row.Missing {
			lines = append(lines, "      missing: "+missing)
		}
	}
	return lines
}

func traceLinks(links []TraceLinkResponse) string {
	if len(links) == 0 {
		return specificationNoLink
	}
	texts := []string{}
	for _, link := range links {
		text := link.Ref
		if link.Status != "" {
			text += "(" + link.Status + ")"
		}
		texts = append(texts, text)
	}
	return strings.Join(texts, specificationLinkSplit)
}

// TraceMapper builds the output contract of the traceability matrix.
type TraceMapper struct{}

// ToResponse maps a trace report.
func (m TraceMapper) ToResponse(report entities.TraceReport) TraceResponse {
	response := TraceResponse{Demand: report.Demand, GeneratedAt: report.GeneratedAt, Revision: report.Revision, Unproven: report.Unproven, Note: report.Note, Requirements: []TraceRowResponse{}}
	for _, row := range report.Rows {
		response.Requirements = append(response.Requirements, TraceRowResponse{
			Requirement: row.Requirement, Status: row.Status, Objectives: m.links(row.Objectives), Tasks: m.links(row.Tasks),
			Criteria: m.links(row.Criteria), Evidence: m.links(row.Evidence), Missing: append([]string{}, row.Missing...),
		})
	}
	return response
}

func (TraceMapper) links(links []entities.TraceLink) []TraceLinkResponse {
	responses := []TraceLinkResponse{}
	for _, link := range links {
		responses = append(responses, TraceLinkResponse{Ref: link.Ref, Status: link.Status})
	}
	return responses
}

// TaskAdditionResponse is a task that was added to the task graph of a demand.
type TaskAdditionResponse struct {
	Demand       string       `json:"demand"`
	Task         TaskResponse `json:"task"`
	Requirements []string     `json:"requirements"`
	Deliverables []string     `json:"deliverables"`
	RequiredBy   []string     `json:"required_by"`
	Change       string       `json:"change,omitempty"`
	Path         string       `json:"path"`
}

// Lines renders the addition as text.
func (r TaskAdditionResponse) Lines() []string {
	lines := []string{fmt.Sprintf("added %s [%s] %s to %s", r.Task.ID, r.Task.State, r.Task.Title, r.Path)}
	details := []struct {
		label  string
		values []string
	}{
		{label: "depends on", values: r.Task.Dependencies},
		{label: "required by", values: r.RequiredBy},
		{label: "requirements", values: r.Requirements},
		{label: "write scope", values: r.Task.WriteScope},
		{label: "deliverables", values: r.Deliverables},
		{label: "change", values: strings.Fields(r.Change)},
	}
	for _, detail := range details {
		if len(detail.values) > 0 {
			lines = append(lines, "  "+detail.label+": "+strings.Join(detail.values, ", "))
		}
	}
	return append(lines, "next: asdd task next")
}

// TaskAdditionMapper builds the output contract of a task added to the plan.
type TaskAdditionMapper struct{}

// ToResponse maps a task addition.
func (TaskAdditionMapper) ToResponse(addition entities.TaskAddition) TaskAdditionResponse {
	return TaskAdditionResponse{
		Demand: addition.Demand, Task: TaskMapper{}.ToResponse(addition.Task), Requirements: append([]string{}, addition.Task.Requirements...),
		Deliverables: append([]string{}, addition.Task.Deliverables...), RequiredBy: append([]string{}, addition.RequiredBy...), Change: addition.Change, Path: addition.Path,
	}
}

// TaskReleaseResponse is what giving up a task did.
type TaskReleaseResponse struct {
	Demand      string               `json:"demand"`
	Task        string               `json:"task"`
	From        string               `json:"from"`
	State       string               `json:"state"`
	ReleasedBy  string               `json:"lease_owner,omitempty"`
	Released    bool                 `json:"released"`
	Transitions []TransitionResponse `json:"transitions"`
}

// Lines renders the release as text.
func (r TaskReleaseResponse) Lines() []string {
	verdict := map[bool]string{true: "lease released, another executor can take it with asdd task start " + r.Task, false: "a gate refused the transition, the lease is kept"}[r.Released]
	lines := []string{fmt.Sprintf("task %s: %s -> %s", r.Task, r.From, r.State)}
	for _, transition := range r.Transitions {
		lines = append(lines, indent(transition.Lines())...)
	}
	if r.ReleasedBy != "" {
		lines = append(lines, "  was leased to "+r.ReleasedBy)
	}
	return append(lines, verdict)
}

// TaskReleaseMapper builds the output contract of a released task.
type TaskReleaseMapper struct{}

// ToResponse maps a task release.
func (TaskReleaseMapper) ToResponse(release specification.TaskRelease) TaskReleaseResponse {
	return TaskReleaseResponse{Demand: release.Demand, Task: release.Task.ID, From: release.From, State: release.State, ReleasedBy: release.Owner, Released: !release.Refused(), Transitions: TransitionMapper{}.ToResponses(release.Transitions)}
}
