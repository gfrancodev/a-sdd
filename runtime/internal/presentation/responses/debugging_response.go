package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// DebugStepResponse is one step of a strategy.
type DebugStepResponse struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// DebugStrategyResponse is a strategy of the protocol.
type DebugStrategyResponse struct {
	ID           string              `json:"id"`
	Workflow     string              `json:"workflow"`
	Description  string              `json:"description"`
	Signals      []string            `json:"signals"`
	Capabilities []string            `json:"capabilities"`
	Steps        []DebugStepResponse `json:"steps"`
}

func debugStrategyResponse(strategy entities.DebugStrategy) DebugStrategyResponse {
	response := DebugStrategyResponse{ID: strategy.ID, Workflow: strategy.Workflow, Description: strategy.Description, Signals: append([]string{}, strategy.Signals...), Capabilities: append([]string{}, strategy.Capabilities...), Steps: make([]DebugStepResponse, 0, len(strategy.Steps))}
	for _, step := range strategy.Steps {
		response.Steps = append(response.Steps, DebugStepResponse{ID: step.ID, Text: step.Text})
	}
	return response
}

// DebugCatalogResponse is the strategies and prohibitions of the protocol.
type DebugCatalogResponse struct {
	Prohibitions []DebugStepResponse     `json:"prohibitions"`
	Strategies   []DebugStrategyResponse `json:"strategies"`
}

// Lines renders one strategy per line with its signals, and the prohibitions after.
func (r DebugCatalogResponse) Lines() []string {
	lines := []string{fmt.Sprintf("strategies: %d", len(r.Strategies))}
	for _, strategy := range r.Strategies {
		lines = append(lines, fmt.Sprintf("  %-16s %-12s %s", strategy.ID, strategy.Workflow, strings.Join(strategy.Signals, " ")))
	}
	lines = append(lines, fmt.Sprintf("prohibitions: %d", len(r.Prohibitions)))
	for _, prohibition := range r.Prohibitions {
		lines = append(lines, fmt.Sprintf("  %-34s %s", prohibition.ID, prohibition.Text))
	}
	return lines
}

// DebugCatalogMapper builds the catalog output.
type DebugCatalogMapper struct{}

// ToResponse maps the catalog.
func (DebugCatalogMapper) ToResponse(catalog entities.DebugCatalog) DebugCatalogResponse {
	response := DebugCatalogResponse{Prohibitions: make([]DebugStepResponse, 0, len(catalog.Prohibitions)), Strategies: make([]DebugStrategyResponse, 0, len(catalog.Strategies))}
	for _, prohibition := range catalog.Prohibitions {
		response.Prohibitions = append(response.Prohibitions, DebugStepResponse{ID: prohibition.ID, Text: prohibition.Text})
	}
	for _, strategy := range catalog.Strategies {
		response.Strategies = append(response.Strategies, debugStrategyResponse(strategy))
	}
	return response
}

// DebugHypothesisResponse is one hypothesis of a session.
type DebugHypothesisResponse struct {
	ID          string   `json:"id"`
	Status      string   `json:"status"`
	Description string   `json:"description"`
	Evidence    []string `json:"evidence"`
	Note        string   `json:"note,omitempty"`
}

// DebugReproductionResponse is the reproduction of a session.
type DebugReproductionResponse struct {
	Status   string   `json:"status"`
	Evidence []string `json:"evidence"`
	Note     string   `json:"note,omitempty"`
}

// DebugSessionResponse is a session as an agent reads it.
type DebugSessionResponse struct {
	ID             string                     `json:"id"`
	Demand         string                     `json:"demand"`
	Task           string                     `json:"task,omitempty"`
	Strategy       string                     `json:"strategy"`
	Status         string                     `json:"status"`
	CreatedAt      string                     `json:"created_at"`
	Symptom        string                     `json:"symptom"`
	Expected       string                     `json:"expected,omitempty"`
	Reproduction   *DebugReproductionResponse `json:"reproduction,omitempty"`
	Hypotheses     []DebugHypothesisResponse  `json:"hypotheses"`
	RootCause      string                     `json:"root_cause,omitempty"`
	RootHypothesis string                     `json:"root_cause_hypothesis,omitempty"`
	Resolution     string                     `json:"resolution,omitempty"`
	RegressionTest string                     `json:"regression_test,omitempty"`
	Verification   []string                   `json:"verification"`
	Blocked        string                     `json:"blocked,omitempty"`
	Next           string                     `json:"next"`
}

func (r DebugSessionResponse) headline() string {
	return fmt.Sprintf("%-10s %-10s %-16s %s", r.ID, r.Status, r.Strategy, r.Symptom)
}

func (r DebugSessionResponse) block() []string {
	lines := []string{r.headline(), "demand " + r.Demand + " " + r.Task}
	if r.Expected != "" {
		lines = append(lines, "expected: "+r.Expected)
	}
	if r.Reproduction != nil {
		lines = append(lines, fmt.Sprintf("reproduction: %s %s %s", r.Reproduction.Status, strings.Join(r.Reproduction.Evidence, " "), r.Reproduction.Note))
	}
	for _, hypothesis := range r.Hypotheses {
		lines = append(lines, fmt.Sprintf("  %s %-12s %s [%s]", hypothesis.ID, hypothesis.Status, hypothesis.Description, strings.Join(hypothesis.Evidence, " ")))
	}
	if r.RootCause != "" {
		lines = append(lines, "root cause ("+r.RootHypothesis+"): "+r.RootCause)
	}
	if r.Resolution != "" {
		lines = append(lines, "resolution: "+r.Resolution+" (regression test "+r.RegressionTest+")")
	}
	if len(r.Verification) > 0 {
		lines = append(lines, "verified by "+strings.Join(r.Verification, " "))
	}
	if r.Blocked != "" {
		lines = append(lines, "blocked: "+r.Blocked)
	}
	return append(lines, "next: "+r.Next)
}

// nextSteps tells an agent what the protocol expects next in each status.
var nextSteps = map[string]string{
	entities.DebugStatusOpen:      "reproduce with evidence, then propose and test one hypothesis at a time",
	entities.DebugStatusDiagnosed: "correct the root cause and resolve with the regression test that would have caught it",
	entities.DebugStatusResolved:  "run the reproduction and the regression test again and verify with their evidence",
	entities.DebugStatusVerified:  "nothing; the session is closed",
	entities.DebugStatusBlocked:   "escalate through the workflow of the strategy; open a new session for a new investigation",
}

// investigatingStep replaces the step of an open session once its reproduction is recorded.
const investigatingStep = "propose and test one hypothesis at a time; record the root cause from a confirmed one"

func nextStep(session entities.DebugSession) string {
	if session.Status == entities.DebugStatusOpen && session.Reproduction != nil {
		return investigatingStep
	}
	return nextSteps[session.Status]
}

func debugSessionResponse(session entities.DebugSession) DebugSessionResponse {
	response := DebugSessionResponse{
		ID: session.ID, Demand: session.Demand, Task: session.Task, Strategy: session.Strategy, Status: session.Status, CreatedAt: session.CreatedAt,
		Symptom: session.Symptom, Expected: session.Expected, Hypotheses: make([]DebugHypothesisResponse, 0, len(session.Hypotheses)),
		Verification: append([]string{}, session.Verification...), Blocked: session.Blocked, Next: nextStep(session),
	}
	if session.Reproduction != nil {
		response.Reproduction = &DebugReproductionResponse{Status: session.Reproduction.Status, Evidence: append([]string{}, session.Reproduction.Evidence...), Note: session.Reproduction.Note}
	}
	for _, hypothesis := range session.Hypotheses {
		response.Hypotheses = append(response.Hypotheses, DebugHypothesisResponse{ID: hypothesis.ID, Status: hypothesis.Status, Description: hypothesis.Description, Evidence: append([]string{}, hypothesis.Evidence...), Note: hypothesis.Note})
	}
	if session.RootCause != nil {
		response.RootCause, response.RootHypothesis = session.RootCause.Text, session.RootCause.Hypothesis
	}
	if session.Resolution != nil {
		response.Resolution, response.RegressionTest = session.Resolution.Text, session.Resolution.RegressionTest
	}
	return response
}

// DebugSessionDetailResponse is a session with its strategy and where it is written.
type DebugSessionDetailResponse struct {
	Session    DebugSessionResponse  `json:"session"`
	Strategy   DebugStrategyResponse `json:"strategy"`
	Path       string                `json:"path,omitempty"`
	Hypothesis string                `json:"hypothesis,omitempty"`
}

// Lines renders the session and the steps of its strategy.
func (r DebugSessionDetailResponse) Lines() []string {
	lines := r.Session.block()
	if r.Hypothesis != "" {
		lines = append(lines, "proposed "+r.Hypothesis)
	}
	if r.Path != "" {
		lines = append(lines, "written "+r.Path)
	}
	if len(r.Strategy.Steps) > 0 {
		lines = append(lines, "strategy "+r.Strategy.ID+" ("+r.Strategy.Workflow+"): "+r.Strategy.Description)
	}
	for _, step := range r.Strategy.Steps {
		lines = append(lines, "  "+step.ID+": "+step.Text)
	}
	return lines
}

// DebugSessionDetailMapper builds the detail of a session.
type DebugSessionDetailMapper struct{}

// ToResponse maps the session, its strategy, its path and the hypothesis a proposal created.
func (DebugSessionDetailMapper) ToResponse(session entities.DebugSession, strategy entities.DebugStrategy, path string, hypothesis string) DebugSessionDetailResponse {
	return DebugSessionDetailResponse{Session: debugSessionResponse(session), Strategy: debugStrategyResponse(strategy), Path: path, Hypothesis: hypothesis}
}

// DebugSessionListResponse lists the sessions of a demand.
type DebugSessionListResponse struct {
	Sessions []DebugSessionResponse `json:"sessions"`
}

// Lines renders one session per line.
func (r DebugSessionListResponse) Lines() []string {
	lines := []string{fmt.Sprintf("debug sessions: %d", len(r.Sessions))}
	for _, session := range r.Sessions {
		lines = append(lines, session.headline())
	}
	return lines
}

// DebugSessionListMapper builds the list of sessions.
type DebugSessionListMapper struct{}

// ToResponse maps the sessions.
func (DebugSessionListMapper) ToResponse(sessions []entities.DebugSession) DebugSessionListResponse {
	response := DebugSessionListResponse{Sessions: make([]DebugSessionResponse, 0, len(sessions))}
	for _, session := range sessions {
		response.Sessions = append(response.Sessions, debugSessionResponse(session))
	}
	return response
}
