package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/decision"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	decisionSelectedMark    = "*"
	decisionUnselectedMark  = " "
	decisionProvisionalNote = " (recommended, not final)"
)

// DecisionAlternativeResponse is one option of a decision.
type DecisionAlternativeResponse struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Benefits  []string `json:"benefits"`
	TradeOffs []string `json:"trade_offs"`
	Selected  bool     `json:"selected"`
}

// DecisionResponse is one decision of a register.
type DecisionResponse struct {
	ID            string                        `json:"id"`
	Category      string                        `json:"category"`
	Criticality   string                        `json:"criticality"`
	Status        string                        `json:"status"`
	Authority     string                        `json:"authority"`
	Question      string                        `json:"question,omitempty"`
	DecidedAt     string                        `json:"decided_at,omitempty"`
	Title         string                        `json:"title"`
	Context       string                        `json:"context"`
	Alternatives  []DecisionAlternativeResponse `json:"alternatives"`
	Selected      string                        `json:"selected,omitempty"`
	SelectedText  string                        `json:"selected_text,omitempty"`
	Provisional   bool                          `json:"provisional"`
	Open          bool                          `json:"open"`
	Justification string                        `json:"justification,omitempty"`
	Evidence      []string                      `json:"evidence"`
	Tasks         []string                      `json:"tasks"`
	Policies      []string                      `json:"policies"`
}

// Summary renders the decision in one line.
func (r DecisionResponse) Summary() string {
	chosen := strings.TrimSpace(r.Selected + " " + r.SelectedText)
	if chosen != "" && r.Provisional {
		chosen += decisionProvisionalNote
	}
	return strings.TrimRight(fmt.Sprintf("%s [%s] %-8s %-14s %-6s %s %s", r.ID, r.Status, r.Criticality, r.Category, r.Authority, r.Title, decisionSelectedSuffix(chosen)), " ")
}

// Lines renders the decision as text.
func (r DecisionResponse) Lines() []string {
	lines := []string{r.Summary(), "  context: " + r.Context}
	if r.Question != "" {
		lines = append(lines, "  question: "+r.Question)
	}
	for _, alternative := range r.Alternatives {
		mark := map[bool]string{true: decisionSelectedMark, false: decisionUnselectedMark}[alternative.Selected]
		lines = append(lines, fmt.Sprintf("  %s %s: %s", mark, alternative.ID, alternative.Name))
		lines = append(lines, decisionPrefixed("      + ", alternative.Benefits)...)
		lines = append(lines, decisionPrefixed("      - ", alternative.TradeOffs)...)
	}
	if r.Justification != "" {
		lines = append(lines, "  why: "+r.Justification)
	}
	lines = append(lines, decisionPrefixed("  evidence: ", r.Evidence)...)
	if len(r.Tasks)+len(r.Policies) > 0 {
		lines = append(lines, "  affects: "+strings.Join(append(append([]string{}, r.Tasks...), r.Policies...), ", "))
	}
	return lines
}

// DecisionOutcomeResponse is a decision after a command changed it.
type DecisionOutcomeResponse struct {
	Decision     DecisionResponse `json:"decision"`
	Demand       string           `json:"demand,omitempty"`
	Register     string           `json:"register"`
	StateTracked bool             `json:"state_tracked"`
	Note         string           `json:"note,omitempty"`
	OpenCritical int              `json:"open_critical_decisions"`
}

// Lines renders the outcome as text.
func (r DecisionOutcomeResponse) Lines() []string {
	lines := append(r.Decision.Lines(), "register: "+r.Register)
	if r.Note != "" {
		lines = append(lines, "state machine: "+r.Note)
	}
	return append(lines, fmt.Sprintf("open critical decisions of %s: %d", r.Demand, r.OpenCritical))
}

// DecisionListResponse is the decisions of a demand.
type DecisionListResponse struct {
	Demand       string             `json:"demand"`
	Register     string             `json:"register"`
	Total        int                `json:"total"`
	OpenCritical int                `json:"open_critical_decisions"`
	Decisions    []DecisionResponse `json:"decisions"`
}

// Lines renders the list as text.
func (r DecisionListResponse) Lines() []string {
	lines := []string{fmt.Sprintf("decisions of %s: %d listed of %d, %d critical open (%s)", r.Demand, len(r.Decisions), r.Total, r.OpenCritical, r.Register)}
	for _, item := range r.Decisions {
		lines = append(lines, item.Summary())
	}
	return lines
}

// DecisionMapper builds the output contracts of the decision register.
type DecisionMapper struct{}

// ToResponse maps one decision.
func (DecisionMapper) ToResponse(record entities.Decision) DecisionResponse {
	response := DecisionResponse{
		ID: record.ID, Category: record.Domain, Criticality: record.Severity, Status: string(record.Status), Authority: record.Authority,
		Question: record.Question, DecidedAt: record.DecidedAt, Title: record.Title, Context: record.Context,
		Selected: record.Selected.Ref, SelectedText: record.Selected.Text, Provisional: record.Selected.Provisional, Open: record.Open(),
		Justification: record.Justification, Evidence: decisionFilled(record.Evidence), Tasks: decisionFilled(record.Tasks), Policies: decisionFilled(record.Policies),
		Alternatives: []DecisionAlternativeResponse{},
	}
	for _, alternative := range record.Alternatives {
		response.Alternatives = append(response.Alternatives, DecisionAlternativeResponse{
			ID: alternative.ID, Name: alternative.Name, Benefits: decisionFilled(alternative.Benefits), TradeOffs: decisionFilled(alternative.TradeOffs),
			Selected: record.Selected.Present && record.Selected.Ref == alternative.ID,
		})
	}
	return response
}

// ToOutcome maps a decision after a command changed it.
func (m DecisionMapper) ToOutcome(outcome decision.DecisionOutcome) DecisionOutcomeResponse {
	return DecisionOutcomeResponse{
		Decision: m.ToResponse(outcome.Entry.Decision), Demand: outcome.Entry.Register.Demand, Register: outcome.Entry.Location,
		StateTracked: outcome.Entry.Tracked, Note: outcome.Entry.Note, OpenCritical: outcome.OpenCritical,
	}
}

// ToList maps the decisions of a demand.
func (m DecisionMapper) ToList(listing decision.DecisionListing) DecisionListResponse {
	response := DecisionListResponse{Demand: listing.Demand, Register: listing.Location, Total: listing.Total, OpenCritical: listing.OpenCritical, Decisions: []DecisionResponse{}}
	for _, record := range listing.Decisions {
		response.Decisions = append(response.Decisions, m.ToResponse(record))
	}
	return response
}

func decisionSelectedSuffix(chosen string) string {
	if chosen == "" {
		return ""
	}
	return "-> " + chosen
}

// decisionPrefixed returns one line per text, each behind the same prefix.
func decisionPrefixed(prefix string, texts []string) []string {
	lines := []string{}
	for _, text := range texts {
		lines = append(lines, prefix+text)
	}
	return lines
}

// decisionFilled returns the texts, never nil, so that JSON shows an empty list.
func decisionFilled(texts []string) []string {
	return append([]string{}, texts...)
}
