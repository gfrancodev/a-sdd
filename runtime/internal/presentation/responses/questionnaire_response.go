package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/questionnaire"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	questionRecommendedMark = "*"
	questionOtherMark       = " "
	questionAnswerCommand   = "asdd governance answer %s <option> --authority user"
	questionDemandFlag      = " --demand "
	questionDelegateCommand = "asdd governance delegate --remaining"
	questionListSeparator   = ", "
)

// QuestionOptionResponse is one alternative of a question, with what it gives and what it costs.
type QuestionOptionResponse struct {
	ID          string   `json:"id"`
	Value       string   `json:"value,omitempty"`
	Label       string   `json:"label"`
	Benefits    []string `json:"benefits"`
	TradeOffs   []string `json:"trade_offs"`
	Recommended bool     `json:"recommended"`
}

// QuestionRecommendationResponse is the option the runtime recommends and why.
type QuestionRecommendationResponse struct {
	Option   string `json:"option"`
	Value    string `json:"value,omitempty"`
	Strategy string `json:"strategy"`
	Source   string `json:"source"`
	Text     string `json:"text"`
}

// QuestionDelegationResponse is what is recorded when the question is delegated.
type QuestionDelegationResponse struct {
	Option string `json:"option,omitempty"`
	Value  string `json:"value,omitempty"`
}

// QuestionFindingResponse is a value discovery found without settling the policy.
type QuestionFindingResponse struct {
	Value  string `json:"value"`
	Status string `json:"status"`
	Origin string `json:"origin,omitempty"`
}

// QuestionImpactResponse is a policy whose application depends on the answer.
type QuestionImpactResponse struct {
	Policy string `json:"policy"`
	Value  string `json:"value,omitempty"`
}

// QuestionResponse is one question with everything its authority needs to answer it.
type QuestionResponse struct {
	ID             string                         `json:"id"`
	Questionnaire  string                         `json:"questionnaire"`
	State          string                         `json:"state"`
	Reason         string                         `json:"reason"`
	Severity       string                         `json:"severity"`
	Policy         string                         `json:"policy,omitempty"`
	Persistence    string                         `json:"persistence"`
	Authority      string                         `json:"authority"`
	Title          string                         `json:"title"`
	Context        string                         `json:"context"`
	CurrentValue   string                         `json:"current_value,omitempty"`
	PolicyStatus   string                         `json:"policy_status,omitempty"`
	PolicyLayer    string                         `json:"policy_layer,omitempty"`
	Protected      bool                           `json:"protected"`
	Found          *QuestionFindingResponse       `json:"found,omitempty"`
	Options        []QuestionOptionResponse       `json:"options"`
	AllowCustom    bool                           `json:"allow_custom"`
	Recommendation QuestionRecommendationResponse `json:"recommendation"`
	Delegated      QuestionDelegationResponse     `json:"delegated"`
	Impact         []QuestionImpactResponse       `json:"impact"`
	FollowUpOf     string                         `json:"follow_up_of,omitempty"`
	Decision       string                         `json:"decision,omitempty"`
	AnswerCommand  string                         `json:"answer_command"`
}

// Summary renders the question in one line: what it decides, the value that stands and
// the value a delegation records.
func (r QuestionResponse) Summary() string {
	return strings.TrimRight(fmt.Sprintf("%-13s %-8s %s %s", r.ID, r.Severity, questionStanding(r), questionDelegationText(r.Delegated)), " ")
}

// Explained renders the question in one line with the reason of its verdict.
func (r QuestionResponse) Explained() string {
	return strings.TrimRight(fmt.Sprintf("%-13s %-8s [%s] %s: %s", r.ID, r.Severity, r.State, questionStanding(r), r.Reason), " ")
}

// Lines renders the whole question as text.
func (r QuestionResponse) Lines() []string {
	lines := []string{
		fmt.Sprintf("%s %s [%s] %s", r.ID, r.Severity, r.State, r.Title),
		fmt.Sprintf("  decides: %s, stored in %s, answered by the %s", questionSubject(r), r.Persistence, r.Authority),
		"  context: " + r.Context,
		"  why now: " + r.Reason,
	}
	if r.Found != nil {
		lines = append(lines, fmt.Sprintf("  found: %s (%s %s)", r.Found.Value, r.Found.Status, r.Found.Origin))
	}
	for _, option := range r.Options {
		mark := map[bool]string{true: questionRecommendedMark, false: questionOtherMark}[option.Recommended]
		lines = append(lines, strings.TrimRight(fmt.Sprintf("  %s %s: %s %s", mark, option.ID, option.Label, questionValueText(option.Value)), " "))
		lines = append(lines, decisionPrefixed("      + ", option.Benefits)...)
		lines = append(lines, decisionPrefixed("      - ", option.TradeOffs)...)
	}
	if r.AllowCustom {
		lines = append(lines, "    a value outside the options is accepted")
	}
	lines = append(lines,
		fmt.Sprintf("  recommended: %s (%s, from the %s) %s", r.Recommendation.Option, r.Recommendation.Strategy, r.Recommendation.Source, r.Recommendation.Text),
		"  when delegated: "+questionDelegationText(r.Delegated),
	)
	if len(r.Impact) > 0 {
		lines = append(lines, "  impact: "+questionImpactText(r.Impact))
	}
	return append(lines, "  answer: "+r.AnswerCommand)
}

// QuestionBatchResponse is the next batch of questions and the verdict of the others.
type QuestionBatchResponse struct {
	Demand                string             `json:"demand,omitempty"`
	Threshold             string             `json:"ask_threshold"`
	Limit                 int                `json:"batch_limit"`
	OpenCriticalQuestions int                `json:"open_critical_questions"`
	OpenCriticalDecisions int                `json:"open_critical_decisions"`
	OpenQuestions         []string           `json:"open_questions"`
	OpenDecisions         []string           `json:"open_decisions"`
	GovernanceGaps        []string           `json:"governance_gaps"`
	Ask                   []QuestionResponse `json:"ask"`
	Later                 []QuestionResponse `json:"later"`
	Delegated             []QuestionResponse `json:"delegated_by_threshold"`
	Deferred              []QuestionResponse `json:"deferred"`
	Waiting               []QuestionResponse `json:"waiting"`
	Others                []QuestionResponse `json:"others"`
}

// Lines renders the batch as text.
func (r QuestionBatchResponse) Lines() []string {
	lines := []string{
		fmt.Sprintf("questions: %d to ask now, %d in later batches, %d below the threshold, %d deferred, %d waiting (ask threshold %s, batch of %d)", len(r.Ask), len(r.Later), len(r.Delegated), len(r.Deferred), len(r.Waiting), r.Threshold, r.Limit),
		questionCountLine("open critical questions", r.OpenCriticalQuestions, r.OpenQuestions),
	}
	if r.Demand != "" {
		lines = append(lines, questionCountLine("open critical decisions of "+r.Demand, r.OpenCriticalDecisions, append(append([]string{}, r.OpenDecisions...), r.GovernanceGaps...)))
	}
	for _, asked := range r.Ask {
		lines = append(lines, asked.Lines()...)
	}
	lines = append(lines, questionSection("in later batches:", r.Later, QuestionResponse.Explained)...)
	lines = append(lines, questionSection("below the ask threshold, the recommendation applies; record with "+questionDelegateCommand+" (their authority can reopen them):", r.Delegated, QuestionResponse.Summary)...)
	lines = append(lines, questionSection("deferred, the restrictive default of a protected policy stays until a demand needs another value:", r.Deferred, QuestionResponse.Summary)...)
	lines = append(lines, questionSection("waiting for another question:", r.Waiting, QuestionResponse.Explained)...)
	return append(lines, questionSection("not asked:", r.Others, QuestionResponse.Explained)...)
}

// QuestionSettledResponse is one question a command settled.
type QuestionSettledResponse struct {
	Question     string `json:"question"`
	Policy       string `json:"policy,omitempty"`
	Persistence  string `json:"persistence"`
	Status       string `json:"status"`
	Option       string `json:"option,omitempty"`
	Value        string `json:"value,omitempty"`
	Reason       string `json:"reason,omitempty"`
	Decision     string `json:"decision"`
	Register     string `json:"register"`
	StateTracked bool   `json:"state_tracked"`
	Note         string `json:"note,omitempty"`
}

// Lines renders the settled question as text.
func (r QuestionSettledResponse) Lines() []string {
	return []string{strings.TrimRight(fmt.Sprintf("%s %s: %s -> %s in %s", r.Question, r.Status, questionSettledSubject(r), r.Decision, r.Register), " ")}
}

// QuestionOutcomeResponse is what a command settled and the numbers the gates read after it.
type QuestionOutcomeResponse struct {
	Demand                string                    `json:"demand,omitempty"`
	Settled               []QuestionSettledResponse `json:"settled"`
	OpenCriticalQuestions int                       `json:"open_critical_questions"`
	OpenCriticalDecisions int                       `json:"open_critical_decisions"`
	OpenQuestions         []string                  `json:"open_questions"`
	OpenDecisions         []string                  `json:"open_decisions"`
	GovernanceGaps        []string                  `json:"governance_gaps"`
}

// Lines renders the outcome as text. What repeats across the settled questions, the reason
// of a delegation and the note of the state machine, is written once with its count.
func (r QuestionOutcomeResponse) Lines() []string {
	lines, reasons, notes := []string{}, questionTally{}, questionTally{}
	for _, settled := range r.Settled {
		lines = append(lines, settled.Lines()...)
		notes.add(settled.Note)
		if settled.Status == string(entities.DecisionDelegated) {
			reasons.add(settled.Reason)
		}
	}
	if len(r.Settled) == 0 {
		lines = append(lines, "nothing to delegate")
	}
	lines = append(lines, reasons.lines("delegated")...)
	if len(reasons.order) > 0 {
		lines = append(lines, "the authority of a delegated question can reopen it with asdd governance answer")
	}
	lines = append(lines, notes.lines("state machine")...)
	lines = append(lines, questionCountLine("open critical questions", r.OpenCriticalQuestions, r.OpenQuestions))
	if r.Demand != "" {
		lines = append(lines, questionCountLine("open critical decisions of "+r.Demand, r.OpenCriticalDecisions, append(append([]string{}, r.OpenDecisions...), r.GovernanceGaps...)))
	}
	return lines
}

// questionTally counts how many times each text was seen, in the order of first appearance.
type questionTally struct {
	counts map[string]int
	order  []string
}

func (t *questionTally) add(text string) {
	if text == "" {
		return
	}
	if t.counts == nil {
		t.counts = map[string]int{}
	}
	if t.counts[text] == 0 {
		t.order = append(t.order, text)
	}
	t.counts[text]++
}

func (t *questionTally) lines(label string) []string {
	lines := []string{}
	for _, text := range t.order {
		lines = append(lines, fmt.Sprintf("%s (%d): %s", label, t.counts[text], text))
	}
	return lines
}

// QuestionMapper builds the output contracts of the governance questions.
type QuestionMapper struct{}

// ToResponse maps one classified question of the project, or of a demand when one is named.
func (QuestionMapper) ToResponse(classified entities.ClassifiedQuestion, governance entities.EffectiveGovernance, demand string) QuestionResponse {
	question := classified.Question
	response := QuestionResponse{
		AnswerCommand: fmt.Sprintf(questionAnswerCommand, question.ID) + questionDemandText(demand),
		ID:            question.ID, Questionnaire: question.Questionnaire, State: string(classified.State), Reason: classified.Reason, Severity: question.Severity,
		Policy: question.Policy, Persistence: question.Persistence, Authority: question.Authority, Title: question.Title, Context: question.Context,
		CurrentValue: classified.CurrentValue, Protected: classified.Protected, AllowCustom: question.AllowCustom,
		FollowUpOf: classified.FollowUpOf, Decision: classified.Decision, Options: []QuestionOptionResponse{}, Impact: []QuestionImpactResponse{},
		Recommendation: QuestionRecommendationResponse{Option: classified.Advice.Option, Value: classified.Advice.Value, Strategy: classified.Advice.Strategy, Source: classified.Advice.Source, Text: classified.Advice.Text},
		Delegated:      QuestionDelegationResponse{Option: classified.Advice.DelegatedOption, Value: classified.Advice.DelegatedValue},
	}
	if question.Policy != "" {
		response.PolicyStatus, response.PolicyLayer = string(classified.PolicyStatus), string(classified.PolicyLayer)
	}
	if classified.Finding.Found {
		response.Found = &QuestionFindingResponse{Value: classified.Finding.Value, Status: string(classified.Finding.Status), Origin: classified.Finding.Origin}
	}
	for _, option := range question.Options {
		response.Options = append(response.Options, QuestionOptionResponse{ID: option.ID, Value: option.Value, Label: option.Label, Benefits: decisionFilled(option.Benefits), TradeOffs: decisionFilled(option.TradeOffs), Recommended: option.ID == classified.Advice.Option})
	}
	for _, policy := range question.Impact {
		value, _ := governance.Value(policy)
		response.Impact = append(response.Impact, QuestionImpactResponse{Policy: policy, Value: value})
	}
	return response
}

// ToBatch maps the next batch of questions with the numbers the gates read.
func (m QuestionMapper) ToBatch(batch questionnaire.QuestionBatch, counts entities.QuestionOpenCounts) QuestionBatchResponse {
	return QuestionBatchResponse{
		Demand: batch.Demand, Threshold: batch.Threshold, Limit: batch.Limit,
		OpenCriticalQuestions: counts.Questions, OpenCriticalDecisions: counts.Decisions,
		OpenQuestions: decisionFilled(counts.OpenQuestions), OpenDecisions: decisionFilled(counts.OpenDecisions), GovernanceGaps: decisionFilled(counts.GovernanceGaps),
		Ask: m.toList(batch.Ask, batch), Later: m.toList(batch.Later, batch), Delegated: m.toList(batch.Delegated, batch),
		Deferred: m.toList(batch.Deferred, batch), Waiting: m.toList(batch.Waiting, batch), Others: m.toList(batch.Others, batch),
	}
}

// ToOutcome maps what a command settled.
func (QuestionMapper) ToOutcome(outcome questionnaire.QuestionOutcome) QuestionOutcomeResponse {
	response := QuestionOutcomeResponse{
		Demand: outcome.Demand, Settled: []QuestionSettledResponse{}, OpenCriticalQuestions: outcome.Counts.Questions, OpenCriticalDecisions: outcome.Counts.Decisions,
		OpenQuestions: decisionFilled(outcome.Counts.OpenQuestions), OpenDecisions: decisionFilled(outcome.Counts.OpenDecisions), GovernanceGaps: decisionFilled(outcome.Counts.GovernanceGaps),
	}
	for _, settled := range outcome.Settled {
		response.Settled = append(response.Settled, QuestionSettledResponse{
			Question: settled.Question.ID, Policy: settled.Question.Policy, Persistence: settled.Question.Persistence, Status: string(settled.Status),
			Option: settled.Option, Value: settled.Value, Reason: settled.Reason, Decision: settled.Entry.Decision.ID, Register: settled.Entry.Location,
			StateTracked: settled.Entry.Tracked, Note: settled.Entry.Note,
		})
	}
	return response
}

func (m QuestionMapper) toList(questions []entities.ClassifiedQuestion, batch questionnaire.QuestionBatch) []QuestionResponse {
	list := []QuestionResponse{}
	for _, classified := range questions {
		list = append(list, m.ToResponse(classified, batch.Governance, batch.Demand))
	}
	return list
}

func questionDemandText(demand string) string {
	if demand == "" {
		return ""
	}
	return questionDemandFlag + demand
}

func questionSection(title string, questions []QuestionResponse, render func(QuestionResponse) string) []string {
	if len(questions) == 0 {
		return []string{}
	}
	lines := []string{title}
	for _, question := range questions {
		lines = append(lines, "  "+render(question))
	}
	return lines
}

// questionStanding names the policy of a question with the value that stands now.
func questionStanding(response QuestionResponse) string {
	if response.Policy == "" {
		return response.Title
	}
	return response.Policy + "=" + response.CurrentValue
}

func questionCountLine(label string, count int, identifiers []string) string {
	return strings.TrimRight(fmt.Sprintf("%s: %d %s", label, count, strings.Join(identifiers, questionListSeparator)), " ")
}

func questionSubject(response QuestionResponse) string {
	if response.Policy == "" {
		return "a decision of the demand"
	}
	return fmt.Sprintf("%s (now %s, %s from the %s layer)", response.Policy, response.CurrentValue, response.PolicyStatus, response.PolicyLayer)
}

func questionValueText(value string) string {
	if value == "" {
		return ""
	}
	return "(sets " + value + ")"
}

func questionDelegationText(delegated QuestionDelegationResponse) string {
	if delegated.Option == "" {
		return delegated.Value
	}
	return strings.TrimSpace("-> " + delegated.Option + " " + questionValueText(delegated.Value))
}

func questionImpactText(impact []QuestionImpactResponse) string {
	texts := []string{}
	for _, item := range impact {
		texts = append(texts, strings.TrimSuffix(item.Policy+"="+item.Value, "="))
	}
	return strings.Join(texts, questionListSeparator)
}

func questionSettledSubject(settled QuestionSettledResponse) string {
	if settled.Policy == "" {
		return strings.TrimSpace(settled.Option + " " + settled.Value)
	}
	return strings.TrimSpace(fmt.Sprintf("%s = %s %s", settled.Policy, settled.Value, questionOptionText(settled.Option)))
}

func questionOptionText(option string) string {
	if option == "" {
		return "(custom value)"
	}
	return "(option " + option + ")"
}
