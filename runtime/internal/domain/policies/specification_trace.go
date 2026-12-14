package policies

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	specificationTraceVerified  = "verified"
	specificationLinkObjective  = "objective"
	specificationLinkTask       = "task"
	specificationLinkCriterion  = "criterion"
	specificationLinkEvidence   = "evidence"
	specificationNoObjective    = "no objective is served"
	specificationNoTask         = "no task implements it"
	specificationNoCriterion    = "no acceptance criterion proves it"
	specificationTaskUnfinished = " is "
	specificationNoEvidence     = " has no passing evidence on this revision"
)

// SpecificationTrace reads a traceability matrix from the objective to the evidence and
// names, for every requirement, the link that is missing or not proven.
type SpecificationTrace struct{}

// Report turns the matrix into rows that state what each requirement still lacks.
func (t SpecificationTrace) Report(traceability entities.Traceability) entities.TraceReport {
	report := entities.TraceReport{Demand: traceability.Demand, GeneratedAt: traceability.GeneratedAt, Revision: traceability.Revision, Rows: []entities.TraceRow{}}
	for _, trace := range traceability.Traces {
		row := t.row(trace)
		report.Rows = append(report.Rows, row)
		if row.Status != specificationTraceVerified {
			report.Unproven++
		}
	}
	return report
}

// Unproven keeps only the requirements that are not verified.
func (SpecificationTrace) Unproven(report entities.TraceReport) entities.TraceReport {
	rows := []entities.TraceRow{}
	for _, row := range report.Rows {
		if row.Status != specificationTraceVerified {
			rows = append(rows, row)
		}
	}
	report.Rows = rows
	return report
}

func (t SpecificationTrace) row(trace entities.Trace) entities.TraceRow {
	row := entities.TraceRow{Requirement: trace.Requirement, Status: trace.Status, Missing: []string{}}
	for _, link := range trace.Links {
		row = t.place(row, link)
	}
	absent := []struct {
		empty   bool
		missing string
	}{
		{empty: len(row.Objectives) == 0, missing: specificationNoObjective},
		{empty: len(row.Tasks) == 0, missing: specificationNoTask},
		{empty: len(row.Criteria) == 0, missing: specificationNoCriterion},
	}
	for _, link := range absent {
		if link.empty {
			row.Missing = append(row.Missing, link.missing)
		}
	}
	for _, task := range row.Tasks {
		if !satisfiedDependencyStates[task.Status] {
			row.Missing = append(row.Missing, task.Ref+specificationTaskUnfinished+task.Status)
		}
	}
	for _, criterion := range row.Criteria {
		if criterion.Status != entities.OutcomePassed {
			row.Missing = append(row.Missing, criterion.Ref+specificationNoEvidence)
		}
	}
	return row
}

func (SpecificationTrace) place(row entities.TraceRow, link entities.TraceLink) entities.TraceRow {
	places := map[string]*[]entities.TraceLink{
		specificationLinkObjective: &row.Objectives,
		specificationLinkTask:      &row.Tasks,
		specificationLinkCriterion: &row.Criteria,
		specificationLinkEvidence:  &row.Evidence,
	}
	if place, known := places[link.Kind]; known {
		*place = append(*place, link)
	}
	return row
}
