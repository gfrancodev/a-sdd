// Package debugging holds the use cases of hypothesis-driven debug sessions.
package debugging

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	policyHypothesesMax     = "debugging.hypotheses.max"
	defaultHypothesesMax    = 5
	policyMaxMinutes        = "debugging.session.max-minutes"
	defaultMaxMinutes       = 120
	policyMaxCostDollars    = "debugging.session.max-cost-usd"
	defaultMaxCostDollars   = 5
	microsPerDollar         = 1000000
	eventUsageRecorded      = "usage.recorded"
	usageHistoryLimit       = 100000
	sessionVersion          = "1.0"
	eventStarted            = "debug.started"
	eventReproduced         = "debug.reproduced"
	eventHypothesisCreated  = "debug.hypothesis.created"
	eventHypothesisTested   = "debug.hypothesis.tested"
	eventRootCauseConfirmed = "debug.root-cause.confirmed"
	eventFixApplied         = "debug.fix.applied"
	eventRegressionVerified = "debug.regression.verified"
	eventBlocked            = "debug.blocked"
	payloadSession          = "session"
	payloadStrategy         = "strategy"
	payloadWorkflow         = "workflow"
	payloadHypothesis       = "hypothesis"
	payloadStatus           = "status"
	payloadEvidence         = "evidence"
	payloadRegressionTest   = "regression-test"
)

// Change kinds of a session.
const (
	ChangeReproduce = "reproduce"
	ChangePropose   = "propose"
	ChangeTest      = "test"
	ChangeDiagnose  = "diagnose"
	ChangeResolve   = "resolve"
	ChangeVerify    = "verify"
	ChangeBlock     = "block"
)

// SessionKeeper holds what every session use case needs: the demand, the session store,
// the evidence a step cites and the firewall that keeps secrets out of the document.
type SessionKeeper struct {
	project  interfaces.ProjectRepository
	flow     *services.DemandFlowService
	sessions interfaces.DebugSessionRepository
	store    interfaces.StateStore
	captures interfaces.NetworkCaptureRepository
	evidence *services.EvidenceService
	hooks    *services.HookService
}

func (k SessionKeeper) demand(ctx context.Context, named string) (string, error) {
	demand, err := k.flow.Active(ctx, named)
	if err != nil {
		return "", err
	}
	if _, err := k.project.Demand(ctx, demand); err != nil {
		return "", domainerrors.Wrap(domainerrors.DemandNotFound, err, demand)
	}
	return demand, nil
}

// cited refuses evidence the runtime does not hold: a record of the evidence store or an imported capture.
func (k SessionKeeper) cited(ctx context.Context, identifiers []string) error {
	if len(identifiers) == 0 {
		return nil
	}
	known, err := k.known(ctx)
	if err != nil {
		return err
	}
	for _, identifier := range identifiers {
		if !known[identifier] {
			return domainerrors.New(domainerrors.DebugEvidenceUnknown, identifier)
		}
	}
	return nil
}

func (k SessionKeeper) known(ctx context.Context) (map[string]bool, error) {
	known := map[string]bool{}
	records, err := k.store.Evidence(ctx, entities.EvidenceQuery{})
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		known[record.ID] = true
	}
	captures, err := k.captures.Records(ctx)
	if err != nil {
		return nil, err
	}
	for _, capture := range captures {
		known[capture.ID] = true
	}
	return known, nil
}

func (k SessionKeeper) redactor(ctx context.Context) (func(string) string, error) {
	firewall, err := k.evidence.Firewall(ctx)
	if err != nil {
		return nil, err
	}
	sanitizer := policies.NewNetworkSanitizer(firewall)
	return func(text string) string { return sanitizer.Text(strings.TrimSpace(text)) }, nil
}

func (k SessionKeeper) announce(ctx context.Context, event string, session entities.DebugSession, payload map[string]string) error {
	payload[payloadSession] = session.ID
	payload[payloadStrategy] = session.Strategy
	_, err := k.hooks.Emit(ctx, event, entities.ScopeContext{DemandID: session.Demand, TaskID: session.Task}, payload)
	return err
}

// StartDebugSessionInput describes the failure that opens a session.
type StartDebugSessionInput struct {
	Signal   string
	Symptom  string
	Expected string
	Demand   string
	Task     string
}

// DebugSessionResult is a session, the strategy it follows and where it is written.
type DebugSessionResult struct {
	Session  entities.DebugSession
	Strategy entities.DebugStrategy
	Path     string
}

// StartDebugSessionUseCase opens a session with the strategy the signal selects.
type StartDebugSessionUseCase struct {
	keeper  SessionKeeper
	catalog interfaces.DebugCatalogRepository
	rules   policies.DebugSessionRules
	clock   interfaces.Clock
}

// NewStartDebugSessionUseCase creates the use case.
func NewStartDebugSessionUseCase(keeper SessionKeeper, catalog interfaces.DebugCatalogRepository, clock interfaces.Clock) *StartDebugSessionUseCase {
	return &StartDebugSessionUseCase{keeper: keeper, catalog: catalog, clock: clock}
}

// Execute opens the session.
func (u *StartDebugSessionUseCase) Execute(ctx context.Context, input StartDebugSessionInput) (DebugSessionResult, error) {
	if strings.TrimSpace(input.Symptom) == "" {
		return DebugSessionResult{}, domainerrors.New(domainerrors.ArgumentInvalid, "describe the symptom")
	}
	demand, err := u.keeper.demand(ctx, input.Demand)
	if err != nil {
		return DebugSessionResult{}, err
	}
	strategy, err := u.strategy(ctx, input.Signal)
	if err != nil {
		return DebugSessionResult{}, err
	}
	session, err := u.create(ctx, demand, strategy, input)
	if err != nil {
		return DebugSessionResult{}, err
	}
	location, err := u.keeper.sessions.Save(ctx, session)
	if err != nil {
		return DebugSessionResult{}, err
	}
	payload := map[string]string{payloadWorkflow: strategy.Workflow}
	return DebugSessionResult{Session: session, Strategy: strategy, Path: location}, u.keeper.announce(ctx, eventStarted, session, payload)
}

func (u *StartDebugSessionUseCase) strategy(ctx context.Context, signal string) (entities.DebugStrategy, error) {
	catalog, err := u.catalog.DebugCatalog(ctx)
	if err != nil {
		return entities.DebugStrategy{}, err
	}
	return u.rules.StrategyFor(catalog, signal)
}

func (u *StartDebugSessionUseCase) create(ctx context.Context, demand string, strategy entities.DebugStrategy, input StartDebugSessionInput) (entities.DebugSession, error) {
	id, err := u.keeper.sessions.NextID(ctx, demand)
	if err != nil {
		return entities.DebugSession{}, err
	}
	redact, err := u.keeper.redactor(ctx)
	if err != nil {
		return entities.DebugSession{}, err
	}
	return entities.DebugSession{
		ID: id, Demand: demand, Task: input.Task, Strategy: strategy.ID, Status: entities.DebugStatusOpen,
		CreatedAt: u.clock.Now().UTC().Format(time.RFC3339), Version: sessionVersion,
		Symptom: redact(input.Symptom), Expected: redact(input.Expected),
	}, nil
}

// DebugChange is one step recorded in a session.
type DebugChange struct {
	Kind       string
	Hypothesis string
	Status     string
	Text       string
	Test       string
	Evidence   []string
}

// ChangeDebugSessionInput names the session and the step to record.
type ChangeDebugSessionInput struct {
	Demand  string
	Session string
	Change  DebugChange
}

// DebugChangeResult is the session after the step and the hypothesis a proposal created.
type DebugChangeResult struct {
	Session    entities.DebugSession
	Hypothesis string
	Path       string
}

type changeContext struct {
	rules     policies.DebugSessionRules
	budget    int
	allowance policies.DebugAllowance
	redact    func(string) string
	now       time.Time
	at        string
}

type changeOutcome struct {
	session    entities.DebugSession
	hypothesis string
	event      string
	payload    map[string]string
}

type changeStep func(changeContext, entities.DebugSession, DebugChange) (changeOutcome, error)

// changeSteps applies each kind of step through the rules of the session.
var changeSteps = map[string]changeStep{
	ChangeReproduce: func(context changeContext, session entities.DebugSession, change DebugChange) (changeOutcome, error) {
		changed, err := context.rules.Reproduce(session, change.Status, change.Evidence, context.redact(change.Text))
		return changeOutcome{session: changed, event: eventReproduced, payload: map[string]string{payloadStatus: change.Status, payloadEvidence: strings.Join(change.Evidence, " ")}}, err
	},
	ChangePropose: func(context changeContext, session entities.DebugSession, change DebugChange) (changeOutcome, error) {
		changed, id, err := context.rules.Propose(session, context.redact(change.Text), context.budget)
		return changeOutcome{session: changed, hypothesis: id, event: eventHypothesisCreated, payload: map[string]string{payloadHypothesis: id}}, err
	},
	ChangeTest: func(context changeContext, session entities.DebugSession, change DebugChange) (changeOutcome, error) {
		changed, err := context.rules.Test(session, change.Hypothesis, change.Status, change.Evidence, context.redact(change.Text))
		return changeOutcome{session: changed, event: eventHypothesisTested, payload: map[string]string{payloadHypothesis: change.Hypothesis, payloadStatus: change.Status, payloadEvidence: strings.Join(change.Evidence, " ")}}, err
	},
	ChangeDiagnose: func(context changeContext, session entities.DebugSession, change DebugChange) (changeOutcome, error) {
		changed, err := context.rules.Diagnose(session, change.Hypothesis, context.redact(change.Text), context.at)
		return changeOutcome{session: changed, event: eventRootCauseConfirmed, payload: map[string]string{payloadHypothesis: change.Hypothesis}}, err
	},
	ChangeResolve: func(context changeContext, session entities.DebugSession, change DebugChange) (changeOutcome, error) {
		changed, err := context.rules.Resolve(session, context.redact(change.Text), strings.TrimSpace(change.Test), context.at)
		return changeOutcome{session: changed, event: eventFixApplied, payload: map[string]string{payloadRegressionTest: change.Test}}, err
	},
	ChangeVerify: func(context changeContext, session entities.DebugSession, change DebugChange) (changeOutcome, error) {
		changed, err := context.rules.Verify(session, change.Evidence, context.at)
		return changeOutcome{session: changed, event: eventRegressionVerified, payload: map[string]string{payloadEvidence: strings.Join(change.Evidence, " ")}}, err
	},
	ChangeBlock: func(context changeContext, session entities.DebugSession, change DebugChange) (changeOutcome, error) {
		if strings.TrimSpace(change.Text) == "" {
			return changeOutcome{session: session}, domainerrors.New(domainerrors.ArgumentInvalid, "say why the session is blocked")
		}
		return changeOutcome{session: context.rules.Block(session, context.redact(change.Text)), event: eventBlocked, payload: map[string]string{}}, nil
	},
}

// ChangeDebugSessionUseCase records one step of a session through the rules of the protocol.
type ChangeDebugSessionUseCase struct {
	keeper     SessionKeeper
	governance *services.GovernanceService
	clock      interfaces.Clock
	rules      policies.DebugSessionRules
}

// NewChangeDebugSessionUseCase creates the use case.
func NewChangeDebugSessionUseCase(keeper SessionKeeper, governance *services.GovernanceService, clock interfaces.Clock) *ChangeDebugSessionUseCase {
	return &ChangeDebugSessionUseCase{keeper: keeper, governance: governance, clock: clock}
}

// Execute records the step.
func (u *ChangeDebugSessionUseCase) Execute(ctx context.Context, input ChangeDebugSessionInput) (DebugChangeResult, error) {
	step, known := changeSteps[input.Change.Kind]
	if !known {
		return DebugChangeResult{}, domainerrors.New(domainerrors.ArgumentInvalid, "unknown step "+input.Change.Kind)
	}
	session, err := u.session(ctx, input)
	if err != nil {
		return DebugChangeResult{}, err
	}
	if err := u.keeper.cited(ctx, input.Change.Evidence); err != nil {
		return DebugChangeResult{}, err
	}
	context, err := u.context(ctx, session.Demand)
	if err != nil {
		return DebugChangeResult{}, err
	}
	allowance, err := u.allowance(ctx, session, context)
	if err != nil {
		return DebugChangeResult{}, err
	}
	outcome, refusal := u.withinBudget(context, session, allowance, input.Change)
	if refusal == nil {
		outcome, refusal = step(context, session, input.Change)
	}
	return u.record(ctx, outcome, refusal)
}

func (u *ChangeDebugSessionUseCase) session(ctx context.Context, input ChangeDebugSessionInput) (entities.DebugSession, error) {
	demand, err := u.keeper.demand(ctx, input.Demand)
	if err != nil {
		return entities.DebugSession{}, err
	}
	session, err := u.keeper.sessions.Session(ctx, demand, input.Session)
	if err != nil {
		return entities.DebugSession{}, err
	}
	return session, u.rules.Open(session)
}

func (u *ChangeDebugSessionUseCase) context(ctx context.Context, demand string) (changeContext, error) {
	redact, err := u.keeper.redactor(ctx)
	if err != nil {
		return changeContext{}, err
	}
	governance, err := u.governance.Effective(ctx, demand)
	if err != nil {
		return changeContext{}, err
	}
	allowance := policies.DebugAllowance{
		MaxMinutes:    integerPolicy(governance, policyMaxMinutes, defaultMaxMinutes),
		MaxCostMicros: int64(integerPolicy(governance, policyMaxCostDollars, defaultMaxCostDollars)) * microsPerDollar,
	}
	now := u.clock.Now().UTC()
	return changeContext{rules: u.rules, budget: integerPolicy(governance, policyHypothesesMax, defaultHypothesesMax), allowance: allowance, redact: redact, now: now, at: now.Format(time.RFC3339)}, nil
}

// allowance measures the minutes the session has been open and the cost of the usage
// its demand recorded since it opened.
func (u *ChangeDebugSessionUseCase) allowance(ctx context.Context, session entities.DebugSession, context changeContext) (policies.DebugAllowance, error) {
	allowance := context.allowance
	opened, err := time.Parse(time.RFC3339, session.CreatedAt)
	if err != nil {
		return allowance, nil
	}
	allowance.SpentMinutes = int(context.now.Sub(opened).Minutes())
	events, err := u.keeper.store.Events(ctx, session.Demand, usageHistoryLimit)
	if err != nil {
		return allowance, err
	}
	for _, event := range events {
		allowance.SpentCostMicros += costSince(event, opened)
	}
	return allowance, nil
}

// withinBudget blocks the session when it spent its time or cost budget. Blocking it by
// hand is always allowed.
func (u *ChangeDebugSessionUseCase) withinBudget(context changeContext, session entities.DebugSession, allowance policies.DebugAllowance, change DebugChange) (changeOutcome, error) {
	if change.Kind == ChangeBlock {
		return changeOutcome{session: session}, nil
	}
	checked, err := context.rules.Spend(session, allowance)
	return changeOutcome{session: checked}, err
}

// costSince is the cost of a usage event recorded at or after an instant.
func costSince(event entities.EventRecord, since time.Time) int64 {
	if event.Event != eventUsageRecorded {
		return 0
	}
	recorded, err := time.Parse(time.RFC3339, event.At)
	if err != nil || recorded.Before(since) {
		return 0
	}
	usage := entities.Usage{}
	if json.Unmarshal([]byte(event.Payload), &usage) != nil {
		return 0
	}
	return usage.CostMicros
}

// integerPolicy reads a positive integer policy, or its default when it is absent or invalid.
func integerPolicy(governance entities.EffectiveGovernance, id string, fallback int) int {
	value, _ := governance.Value(id)
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

// record writes the session when the step succeeded, and also when the hypothesis budget
// blocked it, so that the block and its reason are not lost.
func (u *ChangeDebugSessionUseCase) record(ctx context.Context, outcome changeOutcome, refusal error) (DebugChangeResult, error) {
	exhausted := domainerrors.Is(refusal, domainerrors.DebugBudgetExhausted)
	if refusal != nil && !exhausted {
		return DebugChangeResult{}, refusal
	}
	location, err := u.keeper.sessions.Save(ctx, outcome.session)
	if err != nil {
		return DebugChangeResult{}, err
	}
	if exhausted {
		outcome.event, outcome.payload = eventBlocked, map[string]string{}
	}
	if err := u.keeper.announce(ctx, outcome.event, outcome.session, outcome.payload); err != nil {
		return DebugChangeResult{}, err
	}
	return DebugChangeResult{Session: outcome.session, Hypothesis: outcome.hypothesis, Path: location}, refusal
}

// ListDebugSessionsUseCase lists the sessions of a demand.
type ListDebugSessionsUseCase struct {
	keeper SessionKeeper
}

// NewListDebugSessionsUseCase creates the use case.
func NewListDebugSessionsUseCase(keeper SessionKeeper) *ListDebugSessionsUseCase {
	return &ListDebugSessionsUseCase{keeper: keeper}
}

// Execute lists the sessions.
func (u *ListDebugSessionsUseCase) Execute(ctx context.Context, demand string) ([]entities.DebugSession, error) {
	active, err := u.keeper.demand(ctx, demand)
	if err != nil {
		return nil, err
	}
	return u.keeper.sessions.Sessions(ctx, active)
}

// ShowDebugSessionUseCase reads one session with its strategy.
type ShowDebugSessionUseCase struct {
	keeper  SessionKeeper
	catalog interfaces.DebugCatalogRepository
}

// NewShowDebugSessionUseCase creates the use case.
func NewShowDebugSessionUseCase(keeper SessionKeeper, catalog interfaces.DebugCatalogRepository) *ShowDebugSessionUseCase {
	return &ShowDebugSessionUseCase{keeper: keeper, catalog: catalog}
}

// Execute reads the session.
func (u *ShowDebugSessionUseCase) Execute(ctx context.Context, demand string, id string) (DebugSessionResult, error) {
	active, err := u.keeper.demand(ctx, demand)
	if err != nil {
		return DebugSessionResult{}, err
	}
	session, err := u.keeper.sessions.Session(ctx, active, id)
	if err != nil {
		return DebugSessionResult{}, err
	}
	return DebugSessionResult{Session: session, Strategy: u.strategy(ctx, session.Strategy)}, nil
}

func (u *ShowDebugSessionUseCase) strategy(ctx context.Context, id string) entities.DebugStrategy {
	catalog, err := u.catalog.DebugCatalog(ctx)
	if err != nil {
		return entities.DebugStrategy{ID: id}
	}
	for _, strategy := range catalog.Strategies {
		if strategy.ID == id {
			return strategy
		}
	}
	return entities.DebugStrategy{ID: id}
}

// ListDebugStrategiesUseCase returns the strategies and prohibitions of the protocol.
type ListDebugStrategiesUseCase struct {
	catalog interfaces.DebugCatalogRepository
}

// NewListDebugStrategiesUseCase creates the use case.
func NewListDebugStrategiesUseCase(catalog interfaces.DebugCatalogRepository) *ListDebugStrategiesUseCase {
	return &ListDebugStrategiesUseCase{catalog: catalog}
}

// Execute reads the catalog.
func (u *ListDebugStrategiesUseCase) Execute(ctx context.Context) (entities.DebugCatalog, error) {
	return u.catalog.DebugCatalog(ctx)
}

// NewSessionKeeper groups the dependencies the session use cases share.
func NewSessionKeeper(project interfaces.ProjectRepository, flow *services.DemandFlowService, sessions interfaces.DebugSessionRepository, store interfaces.StateStore, captures interfaces.NetworkCaptureRepository, evidence *services.EvidenceService, hooks *services.HookService) SessionKeeper {
	return SessionKeeper{project: project, flow: flow, sessions: sessions, store: store, captures: captures, evidence: evidence, hooks: hooks}
}
