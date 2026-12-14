package record

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// AddDebtInput states a shortcoming found or accepted while working on a demand.
type AddDebtInput struct {
	Demand      string
	Description string
	Locations   []string
	Severity    string
	Origin      string
	Decision    string
	Remediation string
	Authority   string
}

// DebtRecorded is a debt entry and where it was written.
type DebtRecorded struct {
	Item entities.DebtItem
	Path string
}

// AddDebtUseCase records technical debt in the register of a demand: where it is, why it
// stays, how risky it is and what the owner decided about it.
type AddDebtUseCase struct {
	flow     *services.DemandFlowService
	evidence *services.EvidenceService
	debts    interfaces.DebtRegisterRepository
	rules    policies.DebtRules
	factory  factories.DebtFactory
}

// NewAddDebtUseCase creates the use case.
func NewAddDebtUseCase(flow *services.DemandFlowService, evidence *services.EvidenceService, debts interfaces.DebtRegisterRepository) *AddDebtUseCase {
	return &AddDebtUseCase{flow: flow, evidence: evidence, debts: debts}
}

// Execute records the debt.
func (u *AddDebtUseCase) Execute(ctx context.Context, input AddDebtInput) (DebtRecorded, error) {
	register, err := u.locate(ctx, input)
	if err != nil {
		return DebtRecorded{}, err
	}
	register, item, err := u.describe(ctx, register, input)
	if err != nil {
		return DebtRecorded{}, err
	}
	location, err := u.debts.Save(ctx, register)
	return DebtRecorded{Item: item, Path: location}, err
}

func (u *AddDebtUseCase) locate(ctx context.Context, input AddDebtInput) (entities.DebtRegister, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return entities.DebtRegister{}, err
	}
	return u.debts.Register(ctx, id)
}

func (u *AddDebtUseCase) describe(ctx context.Context, register entities.DebtRegister, input AddDebtInput) (entities.DebtRegister, entities.DebtItem, error) {
	firewall, err := u.evidence.Firewall(ctx)
	if err != nil {
		return entities.DebtRegister{}, entities.DebtItem{}, err
	}
	item := u.factory.Record(register, entities.DebtItem{Severity: input.Severity, Origin: input.Origin, Status: input.Decision, Description: firewall.Redact(input.Description), Locations: input.Locations, Remediation: firewall.Redact(input.Remediation)})
	register.Items = append(register.Items, item)
	return register, item, u.rules.Check(item, input.Authority)
}

// ListDebtInput selects one demand or every demand of the project.
type ListDebtInput struct {
	Demand  string
	Project bool
}

// ListDebtUseCase reads the technical debt recorded in one demand or in the whole project.
type ListDebtUseCase struct {
	flow    *services.DemandFlowService
	project interfaces.ProjectRepository
	debts   interfaces.DebtRegisterRepository
}

// NewListDebtUseCase creates the use case.
func NewListDebtUseCase(flow *services.DemandFlowService, project interfaces.ProjectRepository, debts interfaces.DebtRegisterRepository) *ListDebtUseCase {
	return &ListDebtUseCase{flow: flow, project: project, debts: debts}
}

// Execute returns the debt entries.
func (u *ListDebtUseCase) Execute(ctx context.Context, input ListDebtInput) ([]entities.DebtItem, error) {
	demands, err := u.selectDemands(ctx, input)
	if err != nil {
		return nil, err
	}
	return u.collect(ctx, demands)
}

func (u *ListDebtUseCase) selectDemands(ctx context.Context, input ListDebtInput) ([]string, error) {
	if input.Project {
		return u.project.Demands(ctx)
	}
	id, err := u.flow.Active(ctx, input.Demand)
	return []string{id}, err
}

func (u *ListDebtUseCase) collect(ctx context.Context, demands []string) ([]entities.DebtItem, error) {
	items := []entities.DebtItem{}
	for _, demand := range demands {
		register, err := u.debts.Register(ctx, demand)
		if err != nil {
			return nil, err
		}
		items = append(items, register.Items...)
	}
	return items, nil
}
