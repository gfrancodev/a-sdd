// Package specification holds the use cases that write specification skeletons, build and
// read the traceability matrix and change the task graph of a demand.
package specification

import (
	"bytes"
	"context"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	kindMaster           = "master"
	kindTask             = "task"
	markerOpening        = ">"
	prefillSeparator     = " "
	classifyFirst        = "classify the demand first with asdd demand classify"
	masterAlreadyWritten = "edit the document, or request a change with asdd change add when it is approved: "
)

// CreateMasterSpecificationInput selects the demand whose master specification is started.
type CreateMasterSpecificationInput struct {
	Demand string
}

// CreateMasterSpecificationUseCase writes the skeleton of the master specification of a
// demand, filled with what the runtime already knows. It never overwrites a specification.
type CreateMasterSpecificationUseCase struct {
	flow           *services.DemandFlowService
	project        interfaces.ProjectRepository
	specifications interfaces.SpecificationRepository
	renderer       interfaces.SpecificationRenderer
	clock          interfaces.Clock
	factory        factories.SpecificationFactory
}

// NewCreateMasterSpecificationUseCase creates the use case.
func NewCreateMasterSpecificationUseCase(flow *services.DemandFlowService, project interfaces.ProjectRepository, specifications interfaces.SpecificationRepository, renderer interfaces.SpecificationRenderer, clock interfaces.Clock) *CreateMasterSpecificationUseCase {
	return &CreateMasterSpecificationUseCase{flow: flow, project: project, specifications: specifications, renderer: renderer, clock: clock}
}

// Execute writes the skeleton and tells where it is and what is left to fill.
func (u *CreateMasterSpecificationUseCase) Execute(ctx context.Context, input CreateMasterSpecificationInput) (entities.SpecificationSkeleton, error) {
	demand, err := u.locate(ctx, input)
	if err != nil {
		return entities.SpecificationSkeleton{}, err
	}
	draft, err := u.draft(ctx, demand)
	if err != nil {
		return entities.SpecificationSkeleton{}, err
	}
	content, err := u.renderer.Master(ctx, draft)
	if err != nil {
		return entities.SpecificationSkeleton{}, err
	}
	return u.write(ctx, draft, content)
}

func (u *CreateMasterSpecificationUseCase) locate(ctx context.Context, input CreateMasterSpecificationInput) (entities.Demand, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return entities.Demand{}, err
	}
	demand, err := u.project.Demand(ctx, id)
	if err != nil {
		return entities.Demand{}, err
	}
	if demand.Classification.Workflow == "" {
		return entities.Demand{}, domainerrors.New(domainerrors.DemandStateInvalid, classifyFirst)
	}
	if u.specifications.MasterExists(ctx, id) {
		return entities.Demand{}, domainerrors.New(domainerrors.SpecificationExists, masterAlreadyWritten+id)
	}
	return demand, nil
}

func (u *CreateMasterSpecificationUseCase) draft(ctx context.Context, demand entities.Demand) (entities.MasterSpecificationDraft, error) {
	graph, planned, err := u.project.TaskGraph(ctx, demand.ID)
	if err != nil {
		return entities.MasterSpecificationDraft{}, err
	}
	return u.factory.MasterDraft(demand, graph, planned, u.specifications.DecisionsExist(ctx, demand.ID), u.clock.Now().Format(services.TimeFormat)), nil
}

func (u *CreateMasterSpecificationUseCase) write(ctx context.Context, draft entities.MasterSpecificationDraft, content []byte) (entities.SpecificationSkeleton, error) {
	location, err := u.specifications.SaveMaster(ctx, draft.Demand, content)
	if err != nil {
		return entities.SpecificationSkeleton{}, err
	}
	objectives, requirements, criteria := []string{}, []string{}, []string{}
	for _, objective := range draft.Objectives {
		objectives = append(objectives, objective.ID)
	}
	for _, requirement := range draft.Requirements {
		requirements = append(requirements, requirement.ID)
	}
	for _, criterion := range draft.Criteria {
		criteria = append(criteria, criterion.ID)
	}
	return entities.SpecificationSkeleton{
		Kind: kindMaster, ID: draft.ID, Demand: draft.Demand, Path: location, Markers: countMarkers(content),
		Prefills: []string{
			"title, complexity " + draft.Complexity + ", risk " + draft.Risk + ", workflow " + draft.Workflow,
			"objectives: " + strings.Join(objectives, prefillSeparator),
			"requirements: " + strings.Join(requirements, prefillSeparator),
			"acceptance criteria: " + strings.Join(criteria, prefillSeparator),
			"scope items: " + strconv.Itoa(len(draft.Scope)),
		},
	}, nil
}

// countMarkers counts the texts of a skeleton the agent must still replace.
func countMarkers(content []byte) int {
	return bytes.Count(content, []byte(markerOpening+entities.SpecificationMarker))
}
