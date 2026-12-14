package policies

import (
	"sort"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	QuestionAskThresholdPolicy = "agents.questions.ask-threshold"
	QuestionBatchLimitPolicy   = "agents.questions.max-per-round"

	questionPolicyStatusFact     = "question.policy-status"
	questionPolicyLockedFact     = "question.policy-locked"
	questionPolicyConfidenceFact = "question.policy-confidence"
	questionConditionDetected    = "policy-detected-with-high-confidence"
	questionConfidenceHigh       = "high"
	questionConfidenceLow        = "low"

	questionReasonApplicability = "its applicability does not hold: "
	questionReasonNotOpened     = "the analysis of the demand did not open this decision"
	questionReasonRecorded      = "a recorded decision answers it: "
	questionReasonSkipped       = "skip condition holds: "
	questionReasonWaiting       = "waits for the answer to "
	questionReasonUnsatisfied   = "every required question is settled and no dependency is satisfied"
	questionReasonCritical      = "critical questions are always asked"
	questionReasonThreshold     = "its severity reaches the ask threshold "
	questionReasonProtected     = "below the ask threshold and its policy is protected: the restrictive default stays"
	questionReasonDelegated     = "below the ask threshold: the recommendation applies"
	questionReasonCycle         = "its dependencies form a cycle"
	questionListSeparator       = ", "
)

// QuestionEvidence is what the selection rules read: the governance, what discovery
// left in the layers, the facts, the recorded decisions and the scopes to classify.
type QuestionEvidence struct {
	Governance entities.EffectiveGovernance
	Findings   map[string]entities.PolicyAssignment
	Facts      entities.Facts
	Evaluator  ConditionEvaluator
	Decisions  map[string]entities.Decision
	Scopes     []entities.QuestionScope
	Demand     string
}

// QuestionSelector applies the selection rules of questionnaires/rules.xml.
type QuestionSelector struct{}

// questionRun is the state of one classification of the catalog.
type questionRun struct {
	catalog   entities.QuestionCatalog
	evidence  QuestionEvidence
	threshold string
	verdicts  map[string]entities.ClassifiedQuestion
	visiting  map[string]bool
}

// questionRule decides the verdict of a question, or leaves it to the next rule.
type questionRule func(run *questionRun, classified entities.ClassifiedQuestion) (entities.QuestionState, string, bool)

// questionRules are the decision criteria, in the order the rules state them.
var questionRules []questionRule

func init() {
	questionRules = []questionRule{
		questionApplicabilityRule,
		questionDemandDecisionRule,
		questionSkipRule,
		questionDependencyRule,
		questionDetectionRule,
		questionCriticalRule,
		questionThresholdRule,
		questionProtectedRule,
		questionDelegationRule,
	}
}

// Classify returns the verdict of every question of the requested scopes.
func (QuestionSelector) Classify(catalog entities.QuestionCatalog, evidence QuestionEvidence) entities.QuestionBoard {
	threshold, _ := evidence.Governance.Value(QuestionAskThresholdPolicy)
	run := &questionRun{catalog: catalog, evidence: evidence, threshold: threshold, verdicts: map[string]entities.ClassifiedQuestion{}, visiting: map[string]bool{}}
	for _, question := range catalog.Questions {
		run.classify(question.ID)
	}
	run.queueFollowUps()
	board := entities.QuestionBoard{Demand: evidence.Demand, Threshold: threshold, Governance: evidence.Governance, Questions: []entities.ClassifiedQuestion{}}
	for _, question := range catalog.Questions {
		if questionInScopes(question, evidence.Scopes) {
			board.Questions = append(board.Questions, run.verdicts[question.ID])
		}
	}
	return board
}

// Batch returns the next questions to ask among the candidates: the most severe first,
// follow ups of a chosen option before unrelated questions of the same severity, then
// the order of the questionnaire and the number. A question whose required question is
// in the same batch waits for the next one.
func (QuestionSelector) Batch(catalog entities.QuestionCatalog, candidates []entities.ClassifiedQuestion, limit int) []entities.ClassifiedQuestion {
	ordered := questionOrder(candidates)
	held := map[string]bool{}
	for {
		batch := questionTake(catalog, ordered, held, limit)
		blocked := questionDependentsInside(catalog, batch)
		if len(blocked) == 0 {
			return batch
		}
		for _, id := range blocked {
			held[id] = true
		}
	}
}

func (r *questionRun) classify(id string) (entities.ClassifiedQuestion, bool) {
	if verdict, classified := r.verdicts[id]; classified {
		return verdict, true
	}
	question, declared := r.catalog.Find(id)
	if !declared {
		return entities.ClassifiedQuestion{}, false
	}
	if r.visiting[id] {
		return entities.ClassifiedQuestion{Question: question, State: entities.QuestionWait, Reason: questionReasonCycle}, true
	}
	r.visiting[id] = true
	verdict := r.judge(r.describe(question))
	r.visiting[id] = false
	r.verdicts[id] = verdict
	return verdict, true
}

// describe records what governance and the register already say about the subject of a question.
func (r *questionRun) describe(question entities.Question) entities.ClassifiedQuestion {
	classified := entities.ClassifiedQuestion{Question: question, PolicyStatus: entities.StatusUnresolved}
	if decision, recorded := r.recorded(question); recorded {
		classified.Decision = decision.ID
	}
	effective, defined := r.evidence.Governance.Policies[question.Policy]
	if defined {
		classified.CurrentValue = effective.Value
		classified.PolicyLayer = effective.Layer
		classified.PolicyStatus = questionStanding(effective)
		classified.Protected = effective.Definition.Protected
		classified.Locked = effective.Locked
	}
	if finding, found := r.evidence.Findings[question.Policy]; found && question.Policy != "" {
		classified.Finding = entities.QuestionFinding{Found: true, Value: finding.Value, Status: finding.Status, Origin: finding.Origin}
	}
	classified.Advice = r.advise(classified)
	return classified
}

func (r *questionRun) judge(classified entities.ClassifiedQuestion) entities.ClassifiedQuestion {
	for _, rule := range questionRules {
		state, reason, decided := rule(r, classified)
		if decided {
			return r.conclude(classified, state, reason)
		}
	}
	return r.conclude(classified, entities.QuestionAsk, questionReasonCritical)
}

// conclude derives what other questions need to know: whether this one is settled and
// which option stands selected.
func (r *questionRun) conclude(classified entities.ClassifiedQuestion, state entities.QuestionState, reason string) entities.ClassifiedQuestion {
	classified.State, classified.Reason = state, reason
	decision, recorded := r.recorded(classified.Question)
	decided := recorded && !decision.Open()
	classified.Answered = (recorded && decision.Resolved()) || questionAnsweredStatuses[classified.PolicyStatus]
	classified.Settled = decided
	if classified.Question.Policy != "" {
		classified.Settled = decided || questionSettledStates[state]
	}
	if !classified.Settled {
		return classified
	}
	option, offered := classified.Question.OptionWithValue(classified.CurrentValue)
	if offered {
		classified.SelectedOption = option.ID
	}
	if decided && decision.Selected.Present && decision.Selected.Ref != "" {
		classified.SelectedOption = decision.Selected.Ref
	}
	return classified
}

// recorded returns the decision of the demand that records a demand question. Onboarding
// questions are settled by governance, never by a register.
func (r *questionRun) recorded(question entities.Question) (entities.Decision, bool) {
	decision, found := r.evidence.Decisions[question.ID]
	return decision, found && question.Scope == entities.QuestionScopeDemand
}

// advise names the recommended option and the value a delegation applies.
func (r *questionRun) advise(classified entities.ClassifiedQuestion) entities.QuestionAdvice {
	question := classified.Question
	named, _ := question.Option(question.Recommendation.Option)
	advice := entities.QuestionAdvice{Option: named.ID, Value: named.Value, Source: entities.QuestionRecommendationFromCatalog, Strategy: question.Recommendation.Strategy, Text: question.Recommendation.Text}
	for _, known := range r.knownValues(classified) {
		option, offered := question.OptionWithValue(known.value)
		if offered {
			advice.Option, advice.Value, advice.Source = option.ID, option.Value, known.source
			break
		}
	}
	advice.DelegatedOption, advice.DelegatedValue = questionDelegatedValue(classified, advice)
	return advice
}

// questionKnownValue is a value something other than the plugin default assigns to the policy.
type questionKnownValue struct {
	value  string
	source string
}

// knownValues lists, strongest first, the values that become the recommendation: what
// discovery found without settling the policy, then what a profile or another layer assigns.
func (r *questionRun) knownValues(classified entities.ClassifiedQuestion) []questionKnownValue {
	known := []questionKnownValue{}
	if classified.Finding.Found {
		known = append(known, questionKnownValue{value: classified.Finding.Value, source: entities.QuestionRecommendationFromFinding})
	}
	if classified.PolicyLayer != "" && classified.PolicyLayer != entities.LayerPlugin {
		known = append(known, questionKnownValue{value: classified.CurrentValue, source: entities.QuestionRecommendationFromLayer})
	}
	return known
}

// queueFollowUps marks the questions that follow from an option that was chosen.
func (r *questionRun) queueFollowUps() {
	for _, parent := range r.catalog.Questions {
		answered := r.verdicts[parent.ID]
		if !answered.Answered {
			continue
		}
		for _, followUp := range parent.FollowUps {
			child, classified := r.verdicts[followUp.Question]
			chosen := followUp.WhenOption == "" || followUp.WhenOption == answered.SelectedOption
			if classified && chosen && child.FollowUpOf == "" {
				child.FollowUpOf = parent.ID
				r.verdicts[followUp.Question] = child
			}
		}
	}
}

func (r *questionRun) facts(classified entities.ClassifiedQuestion) entities.Facts {
	if classified.Question.Policy == "" {
		return r.evidence.Facts
	}
	confidence := questionConfidenceLow
	if classified.PolicyStatus == entities.StatusDetected && !classified.Protected {
		confidence = questionConfidenceHigh
	}
	return r.evidence.Facts.Merge(entities.Facts{
		questionPolicyStatusFact:     string(classified.PolicyStatus),
		questionPolicyLockedFact:     strconv.FormatBool(classified.Locked),
		questionPolicyConfidenceFact: confidence,
	})
}

var questionAnsweredStatuses = map[entities.PolicyStatus]bool{entities.StatusConfirmed: true, entities.StatusDelegated: true}

var questionSettledStates = map[entities.QuestionState]bool{entities.QuestionSkip: true, entities.QuestionDefer: true, entities.QuestionNotApplicable: true}

// questionStanding returns how the value of the policy was obtained, as the rules read it.
// A value that only the plugin or a profile assigns is a default: it recommends, it does not answer.
func questionStanding(effective entities.EffectivePolicy) entities.PolicyStatus {
	if effective.Layer == entities.LayerPlugin || effective.Layer == entities.LayerProfile {
		return entities.StatusDefault
	}
	return effective.Status
}

// questionDelegatedValue returns what a delegation records. A protected policy never
// changes through a recommendation. A contextual recommendation that nothing decided
// leaves the compiled value.
func questionDelegatedValue(classified entities.ClassifiedQuestion, advice entities.QuestionAdvice) (string, string) {
	question := classified.Question
	if question.Policy == "" {
		return advice.Option, advice.Value
	}
	compiled, _ := question.OptionWithValue(classified.CurrentValue)
	if classified.Protected {
		return compiled.ID, classified.CurrentValue
	}
	if advice.Source != entities.QuestionRecommendationFromCatalog || advice.Strategy == entities.QuestionRecommendationFixed {
		return advice.Option, advice.Value
	}
	return compiled.ID, classified.CurrentValue
}

func questionApplicabilityRule(run *questionRun, classified entities.ClassifiedQuestion) (entities.QuestionState, string, bool) {
	for _, requirement := range classified.Question.Applicability {
		if requirement.Condition != "" && !run.evidence.Evaluator.Holds(requirement.Condition, run.evidence.Facts) {
			return entities.QuestionNotApplicable, questionReasonApplicability + requirement.Condition, true
		}
	}
	return "", "", false
}

func questionDemandDecisionRule(run *questionRun, classified entities.ClassifiedQuestion) (entities.QuestionState, string, bool) {
	if classified.Question.Scope != entities.QuestionScopeDemand {
		return "", "", false
	}
	decision, recorded := run.recorded(classified.Question)
	if !recorded {
		return entities.QuestionNotApplicable, questionReasonNotOpened, true
	}
	if !decision.Open() {
		return entities.QuestionSkip, questionReasonRecorded + decision.ID, true
	}
	return "", "", false
}

func questionSkipRule(run *questionRun, classified entities.ClassifiedQuestion) (entities.QuestionState, string, bool) {
	facts := run.facts(classified)
	for _, condition := range classified.Question.SkipWhen {
		if condition != questionConditionDetected && run.evidence.Evaluator.Holds(condition, facts) {
			return entities.QuestionSkip, questionReasonSkipped + condition, true
		}
	}
	return "", "", false
}

func questionDependencyRule(run *questionRun, classified entities.ClassifiedQuestion) (entities.QuestionState, string, bool) {
	dependencies := run.catalog.DependenciesOf(classified.Question.ID)
	waiting := []string{}
	for _, dependency := range dependencies {
		required, declared := run.classify(dependency.Requires)
		if !declared || !required.Settled {
			waiting = questionAppendUnique(waiting, dependency.Requires)
			continue
		}
		if dependency.WhenOption == "" || dependency.WhenOption == required.SelectedOption {
			return "", "", false
		}
	}
	if len(dependencies) == 0 {
		return "", "", false
	}
	if len(waiting) > 0 {
		return entities.QuestionWait, questionReasonWaiting + strings.Join(waiting, questionListSeparator), true
	}
	return entities.QuestionNotApplicable, questionReasonUnsatisfied, true
}

func questionDetectionRule(run *questionRun, classified entities.ClassifiedQuestion) (entities.QuestionState, string, bool) {
	listed := classified.Question.Skips(questionConditionDetected)
	if listed && !classified.Protected && run.evidence.Evaluator.Holds(questionConditionDetected, run.facts(classified)) {
		return entities.QuestionSkip, questionReasonSkipped + questionConditionDetected, true
	}
	return "", "", false
}

func questionCriticalRule(_ *questionRun, classified entities.ClassifiedQuestion) (entities.QuestionState, string, bool) {
	return entities.QuestionAsk, questionReasonCritical, classified.Question.Critical()
}

func questionThresholdRule(run *questionRun, classified entities.ClassifiedQuestion) (entities.QuestionState, string, bool) {
	return entities.QuestionAsk, questionReasonThreshold + run.threshold, entities.QuestionSeverityReaches(classified.Question.Severity, run.threshold)
}

func questionProtectedRule(_ *questionRun, classified entities.ClassifiedQuestion) (entities.QuestionState, string, bool) {
	return entities.QuestionDefer, questionReasonProtected, classified.Protected
}

func questionDelegationRule(_ *questionRun, _ entities.ClassifiedQuestion) (entities.QuestionState, string, bool) {
	return entities.QuestionDelegate, questionReasonDelegated, true
}

func questionInScopes(question entities.Question, scopes []entities.QuestionScope) bool {
	for _, scope := range scopes {
		if question.Scope == scope {
			return true
		}
	}
	return false
}

func questionOrder(candidates []entities.ClassifiedQuestion) []entities.ClassifiedQuestion {
	ordered := append([]entities.ClassifiedQuestion{}, candidates...)
	sort.SliceStable(ordered, func(left int, right int) bool {
		return questionPrecedes(ordered[left], ordered[right])
	})
	return ordered
}

func questionPrecedes(left entities.ClassifiedQuestion, right entities.ClassifiedQuestion) bool {
	leftRank, rightRank := questionRank(left), questionRank(right)
	for index := range leftRank {
		if leftRank[index] != rightRank[index] {
			return leftRank[index] < rightRank[index]
		}
	}
	return left.Question.ID < right.Question.ID
}

// questionRank is the order of a question: severity, follow up of a chosen option before
// unrelated questions, order of the questionnaire in the catalog, number.
func questionRank(classified entities.ClassifiedQuestion) []int {
	unrelated := map[bool]int{true: 1, false: 0}[classified.FollowUpOf == ""]
	question := classified.Question
	return []int{entities.QuestionSeverityRank(question.Severity), unrelated, question.Order, question.Number()}
}

// questionTake fills a batch in order. A question that requires one already taken, or
// that was held, is left for the next batch.
func questionTake(catalog entities.QuestionCatalog, ordered []entities.ClassifiedQuestion, held map[string]bool, limit int) []entities.ClassifiedQuestion {
	batch, inside := []entities.ClassifiedQuestion{}, map[string]bool{}
	for _, candidate := range ordered {
		id := candidate.Question.ID
		if len(batch) >= limit || held[id] || questionRequiresAny(catalog, id, inside) {
			continue
		}
		batch, inside[id] = append(batch, candidate), true
	}
	return batch
}

func questionRequiresAny(catalog entities.QuestionCatalog, id string, inside map[string]bool) bool {
	for _, dependency := range catalog.DependenciesOf(id) {
		if inside[dependency.Requires] {
			return true
		}
	}
	return false
}

// questionDependentsInside returns the questions of a batch that require a question taken after them.
func questionDependentsInside(catalog entities.QuestionCatalog, batch []entities.ClassifiedQuestion) []string {
	inside := map[string]bool{}
	for _, classified := range batch {
		inside[classified.Question.ID] = true
	}
	blocked := []string{}
	for _, classified := range batch {
		if questionRequiresAny(catalog, classified.Question.ID, inside) {
			blocked = append(blocked, classified.Question.ID)
		}
	}
	return blocked
}

func questionAppendUnique(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}
