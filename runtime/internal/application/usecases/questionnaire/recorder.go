package questionnaire

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/decision"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/governance"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	detailPersistence  = " asks for the level "
	detailDemandNeeded = " is stored in a demand; name it with --demand"
	detailNoValue      = " has no option and no value to record"
	detailNotAccepted  = " does not accept "
	evidenceAnswered   = "Answered by the "
	evidenceDelegated  = "Delegated to the agent by the "
	evidenceThreshold  = "Delegated by the ask threshold "
	reasonAuthority    = "its authority left the choice to the agent"
	evidenceReopen     = ". Its authority can reopen it"
	evidenceBecause    = ": "
	evidenceEnd        = "."
)

// Settlement is what settles a question: the option and the value, who recorded them
// and whether the person chose or left the choice to the agent.
type Settlement struct {
	Question  entities.ClassifiedQuestion
	Option    string
	Value     string
	Status    entities.DecisionStatus
	Actor     string
	Rationale string
	Evidence  string
	Reason    string
	Demand    string
}

// SettledQuestion is a question after its decision and its policy value were recorded.
type SettledQuestion struct {
	Question entities.Question
	Option   string
	Value    string
	Status   entities.DecisionStatus
	Reason   string
	Entry    entities.DecisionEntry
}

// questionTarget is where the answer to a question of one persistence is stored.
type questionTarget struct {
	register entities.DecisionRegisterKind
	layer    entities.GovernanceLayer
	scoped   bool
}

var questionTargets = map[string]questionTarget{
	entities.QuestionPersistenceGlobal:     {register: entities.DecisionRegisterMachine, layer: entities.LayerGlobal},
	entities.QuestionPersistenceRepository: {register: entities.DecisionRegisterProject, layer: entities.LayerRepository},
	entities.QuestionPersistenceDemand:     {register: entities.DecisionRegisterDemand, layer: entities.LayerDemand, scoped: true},
}

// Recorder records what settles a question: a decision in the register the persistence
// names and, when the question has a policy, the value in the governance layer it names.
type Recorder struct {
	registers interfaces.DecisionRegisterRepository
	ledger    *decision.Ledger
	set       *governance.SetPolicyUseCase
	machine   *MachinePolicyWriter
	clock     interfaces.Clock
	factory   factories.DecisionFactory
	compiler  policies.GovernanceCompiler
}

// NewRecorder creates the recorder.
func NewRecorder(registers interfaces.DecisionRegisterRepository, ledger *decision.Ledger, set *governance.SetPolicyUseCase, machine *MachinePolicyWriter, clock interfaces.Clock) *Recorder {
	return &Recorder{registers: registers, ledger: ledger, set: set, machine: machine, clock: clock}
}

// Settle records the decision and the policy value of a question.
func (r *Recorder) Settle(ctx context.Context, governance entities.EffectiveGovernance, settlement Settlement) (SettledQuestion, error) {
	question := settlement.Question.Question
	target, err := r.target(governance, settlement)
	if err != nil {
		return SettledQuestion{}, err
	}
	register, err := r.registers.Load(ctx, entities.DecisionRegisterScope{Kind: target.register, Demand: demandOf(target, settlement)})
	if err != nil {
		return SettledQuestion{}, err
	}
	recorded := r.decide(register, settlement)
	if err := r.assign(ctx, target, recorded, settlement); err != nil {
		return SettledQuestion{}, err
	}
	entry, err := r.ledger.Commit(ctx, register, recorded, settlement.Actor)
	return SettledQuestion{Question: question, Option: settlement.Option, Value: settlement.Value, Status: settlement.Status, Reason: settlement.Reason, Entry: entry}, err
}

// Open records the unresolved decision of a demand question the analysis found open.
func (r *Recorder) Open(ctx context.Context, register entities.DecisionRegister, classified entities.ClassifiedQuestion) (entities.DecisionEntry, error) {
	opened := r.factory.FromQuestion(r.factory.Identifier(register), classified)
	return r.ledger.Commit(ctx, register, opened, services.ActorAgent)
}

// target refuses what cannot be stored: a level the session does not decide, a demand
// answer without a demand, an empty answer and a value the policy does not accept.
func (r *Recorder) target(governance entities.EffectiveGovernance, settlement Settlement) (questionTarget, error) {
	question := settlement.Question.Question
	target, supported := questionTargets[question.Persistence]
	if !supported {
		return questionTarget{}, domainerrors.New(domainerrors.QuestionPersistenceUnsupported, question.ID+detailPersistence+question.Persistence)
	}
	if target.scoped && settlement.Demand == "" {
		return questionTarget{}, domainerrors.New(domainerrors.DemandNotSelected, question.ID+detailDemandNeeded)
	}
	if settlement.Option == "" && settlement.Value == "" {
		return questionTarget{}, domainerrors.New(domainerrors.OptionUnknown, question.ID+detailNoValue)
	}
	if question.Policy == "" {
		return target, nil
	}
	effective, defined := governance.Policies[question.Policy]
	if !defined {
		return questionTarget{}, domainerrors.New(domainerrors.PolicyUnknown, question.Policy)
	}
	if !r.compiler.ValidValue(effective.Definition, settlement.Value) {
		return questionTarget{}, domainerrors.New(domainerrors.PolicyValueInvalid, question.Policy+detailNotAccepted+settlement.Value)
	}
	return target, nil
}

// decide returns the decision of the question with the settlement applied. A question
// that has no decision yet gets one built from the catalog.
func (r *Recorder) decide(register entities.DecisionRegister, settlement Settlement) entities.Decision {
	recorded, exists := register.ForQuestion(settlement.Question.Question.ID)
	if !exists {
		recorded = r.factory.FromQuestion(r.factory.Identifier(register), settlement.Question)
	}
	recorded.Status = settlement.Status
	recorded.Selected = entities.DecisionSelection{Present: true, Ref: settlement.Option, Text: settlement.Value}
	recorded.DecidedAt = r.clock.Now().Format(services.TimeFormat)
	recorded.Evidence = append(append([]string{}, recorded.Evidence...), settlement.Evidence)
	recorded.Justification = justification(settlement)
	return recorded
}

// justification returns why the selected option stands: what the caller said, or the text
// of the recommendation when the recommended option is the one selected.
func justification(settlement Settlement) string {
	if settlement.Rationale != "" {
		return settlement.Rationale
	}
	if settlement.Option != "" && settlement.Option == settlement.Question.Advice.Option {
		return settlement.Question.Advice.Text
	}
	return ""
}

// assign writes the value of the policy of the question to the layer its persistence names.
func (r *Recorder) assign(ctx context.Context, target questionTarget, recorded entities.Decision, settlement Settlement) error {
	question := settlement.Question.Question
	if question.Policy == "" {
		return nil
	}
	if target.layer == entities.LayerGlobal {
		return r.machine.Write(ctx, entities.PolicyAssignment{ID: question.Policy, Value: settlement.Value, Status: entities.PolicyStatus(settlement.Status), Origin: settlement.Actor, Decision: recorded.ID})
	}
	_, err := r.set.Execute(ctx, governance.SetPolicyInput{Policy: question.Policy, Value: settlement.Value, Authority: settlement.Actor, Status: string(settlement.Status), Decision: recorded.ID, Demand: demandOf(target, settlement)})
	return err
}

func demandOf(target questionTarget, settlement Settlement) string {
	if target.scoped {
		return settlement.Demand
	}
	return ""
}

// MachinePolicyWriter records the value of a policy in the layer of the machine, which
// the policy writer of the kernel does not reach.
type MachinePolicyWriter struct {
	project    interfaces.ProjectRepository
	governance *services.GovernanceService
	clock      interfaces.Clock
}

// NewMachinePolicyWriter creates the writer.
func NewMachinePolicyWriter(project interfaces.ProjectRepository, governance *services.GovernanceService, clock interfaces.Clock) *MachinePolicyWriter {
	return &MachinePolicyWriter{project: project, governance: governance, clock: clock}
}

// Write replaces the assignment in the layer of the machine, removes what discovery left
// for the same policy in the layer of the project, which would hide the answer, and
// compiles the governance again.
func (w *MachinePolicyWriter) Write(ctx context.Context, assignment entities.PolicyAssignment) error {
	machine, _, err := w.project.GovernanceLayer(ctx, entities.LayerGlobal, "")
	if err != nil {
		return err
	}
	machine.Layer, machine.Assignments = entities.LayerGlobal, append(assignmentsWithout(machine.Assignments, assignment.ID, false), assignment)
	if err := w.project.SaveGovernanceLayer(ctx, machine, ""); err != nil {
		return err
	}
	repository, stored, err := w.project.GovernanceLayer(ctx, entities.LayerRepository, "")
	if err != nil {
		return err
	}
	kept := assignmentsWithout(repository.Assignments, assignment.ID, true)
	if stored && len(kept) != len(repository.Assignments) {
		repository.Layer, repository.Assignments = entities.LayerRepository, kept
		err = w.project.SaveGovernanceLayer(ctx, repository, "")
	}
	if err != nil {
		return err
	}
	w.governance.Invalidate()
	effective, err := w.governance.Effective(ctx, "")
	if err != nil {
		return err
	}
	return w.project.SaveEffectiveGovernance(ctx, effective, w.clock.Now().Format(services.TimeFormat))
}

// assignmentsWithout drops the assignments of a policy: all of them, or only what
// discovery found without the word of an authority.
func assignmentsWithout(assignments []entities.PolicyAssignment, policy string, findingsOnly bool) []entities.PolicyAssignment {
	kept := []entities.PolicyAssignment{}
	for _, assignment := range assignments {
		finding := assignment.Status == entities.StatusDetected || assignment.Status == entities.StatusInferred
		if assignment.ID != policy || (findingsOnly && !finding) {
			kept = append(kept, assignment)
		}
	}
	return kept
}
