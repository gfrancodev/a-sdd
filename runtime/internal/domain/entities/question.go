package entities

import (
	"strconv"
	"strings"
)

// QuestionScope says when a question is asked: while the project is configured or while a demand is refined.
type QuestionScope string

// QuestionState is the verdict of the selection rules for one question.
type QuestionState string

const (
	QuestionScopeOnboarding QuestionScope = "onboarding"
	QuestionScopeDemand     QuestionScope = "demand"

	QuestionAsk           QuestionState = "ask"
	QuestionDelegate      QuestionState = "delegate"
	QuestionDefer         QuestionState = "defer"
	QuestionWait          QuestionState = "wait"
	QuestionSkip          QuestionState = "skip"
	QuestionNotApplicable QuestionState = "not-applicable"

	QuestionPersistenceGlobal       = "global"
	QuestionPersistenceOrganization = "organization"
	QuestionPersistenceWorkspace    = "workspace"
	QuestionPersistenceRepository   = "repository"
	QuestionPersistenceDemand       = "demand"

	QuestionRecommendationFixed      = "fixed"
	QuestionRecommendationContextual = "contextual"

	QuestionRecommendationFromFinding = "finding"
	QuestionRecommendationFromLayer   = "layer"
	QuestionRecommendationFromCatalog = "catalog"

	QuestionSeverityCritical      = "critical"
	QuestionSeverityHigh          = "high"
	QuestionSeverityMedium        = "medium"
	QuestionSeverityLow           = "low"
	QuestionSeverityInformational = "informational"

	questionNumberSeparator = "-"
)

// questionSeverityRanks orders the severities, the most severe first.
var questionSeverityRanks = map[string]int{QuestionSeverityCritical: 0, QuestionSeverityHigh: 1, QuestionSeverityMedium: 2, QuestionSeverityLow: 3, QuestionSeverityInformational: 4}

// QuestionSeverityRank returns the position of a severity, the most severe first. An unknown
// severity ranks as critical, so that it is never delegated in silence.
func QuestionSeverityRank(severity string) int {
	return questionSeverityRanks[severity]
}

// QuestionSeverityReaches reports whether a severity is at or above a threshold. An unknown
// threshold is reached by every severity.
func QuestionSeverityReaches(severity string, threshold string) bool {
	limit, known := questionSeverityRanks[threshold]
	return !known || QuestionSeverityRank(severity) <= limit
}

// QuestionOption is one alternative offered by a question.
type QuestionOption struct {
	ID        string
	Value     string
	Label     string
	Benefits  []string
	TradeOffs []string
}

// QuestionRequirement is one condition a question needs to apply.
type QuestionRequirement struct {
	Condition string
	Text      string
}

// QuestionRecommendation names the option a question recommends and why.
type QuestionRecommendation struct {
	Strategy string
	Option   string
	Text     string
}

// QuestionFollowUp names a question that follows from an answer.
type QuestionFollowUp struct {
	Question   string
	WhenOption string
}

// Question is one declared decision the runtime may have to take to its authority.
type Question struct {
	ID             string
	Questionnaire  string
	Domain         string
	Scope          QuestionScope
	Order          int
	Policy         string
	Severity       string
	Persistence    string
	Authority      string
	Title          string
	Context        string
	Applicability  []QuestionRequirement
	Inspect        []string
	SkipWhen       []string
	Options        []QuestionOption
	AllowCustom    bool
	Recommendation QuestionRecommendation
	Impact         []string
	FollowUps      []QuestionFollowUp
}

// Critical reports whether the question blocks its gate while it has no answer.
func (q Question) Critical() bool {
	return q.Severity == QuestionSeverityCritical
}

// Number returns the number at the end of the identifier of the question.
func (q Question) Number() int {
	position := strings.LastIndex(q.ID, questionNumberSeparator)
	number, err := strconv.Atoi(q.ID[position+1:])
	if err != nil {
		return 0
	}
	return number
}

// Option returns an option by identifier.
func (q Question) Option(id string) (QuestionOption, bool) {
	for _, option := range q.Options {
		if option.ID == id {
			return option, true
		}
	}
	return QuestionOption{}, false
}

// OptionWithValue returns the option that sets a value of the policy of the question.
func (q Question) OptionWithValue(value string) (QuestionOption, bool) {
	for _, option := range q.Options {
		if q.Policy != "" && option.Value == value {
			return option, true
		}
	}
	return QuestionOption{}, false
}

// Skips reports whether the question lists a skip condition.
func (q Question) Skips(condition string) bool {
	for _, listed := range q.SkipWhen {
		if listed == condition {
			return true
		}
	}
	return false
}

// QuestionDependency says that a question is asked only after another one, optionally
// only when one option of the other was selected.
type QuestionDependency struct {
	Question   string
	Requires   string
	WhenOption string
	Reason     string
}

// QuestionnaireReference is one questionnaire of the catalog.
type QuestionnaireReference struct {
	ID          string
	Path        string
	Scope       QuestionScope
	Order       int
	Description string
}

// QuestionCatalog is every question the plugin declares, with the dependencies among them.
type QuestionCatalog struct {
	Questionnaires []QuestionnaireReference
	Questions      []Question
	Dependencies   []QuestionDependency
}

// Find returns a question by identifier.
func (c QuestionCatalog) Find(id string) (Question, bool) {
	for _, question := range c.Questions {
		if question.ID == id {
			return question, true
		}
	}
	return Question{}, false
}

// DependenciesOf returns the dependencies of a question.
func (c QuestionCatalog) DependenciesOf(id string) []QuestionDependency {
	dependencies := []QuestionDependency{}
	for _, dependency := range c.Dependencies {
		if dependency.Question == id {
			dependencies = append(dependencies, dependency)
		}
	}
	return dependencies
}

// Questionnaire returns a questionnaire of the catalog by identifier.
func (c QuestionCatalog) Questionnaire(id string) (QuestionnaireReference, bool) {
	for _, reference := range c.Questionnaires {
		if reference.ID == id {
			return reference, true
		}
	}
	return QuestionnaireReference{}, false
}

// QuestionFinding is a value discovery left for the policy of a question without settling it.
type QuestionFinding struct {
	Found  bool
	Value  string
	Status PolicyStatus
	Origin string
}

// QuestionAdvice is what the runtime recommends for a question and what a delegation applies.
type QuestionAdvice struct {
	Option          string
	Value           string
	Source          string
	Strategy        string
	Text            string
	DelegatedOption string
	DelegatedValue  string
}

// ClassifiedQuestion is a question with the verdict of the selection rules.
type ClassifiedQuestion struct {
	Question       Question
	State          QuestionState
	Reason         string
	Settled        bool
	Answered       bool
	SelectedOption string
	CurrentValue   string
	PolicyStatus   PolicyStatus
	PolicyLayer    GovernanceLayer
	Protected      bool
	Locked         bool
	Decision       string
	FollowUpOf     string
	Finding        QuestionFinding
	Advice         QuestionAdvice
}

// Pending reports whether the question still needs a decision: asked, delegated by the
// threshold or deferred.
func (c ClassifiedQuestion) Pending() bool {
	return c.State == QuestionAsk || c.State == QuestionDelegate || c.State == QuestionDefer
}

// Unresolved reports whether the question is asked or still waits for another question.
func (c ClassifiedQuestion) Unresolved() bool {
	return c.State == QuestionAsk || c.State == QuestionWait
}

// QuestionBoard is the verdict of the selection rules for every question of a scope.
type QuestionBoard struct {
	Demand     string
	Threshold  string
	Questions  []ClassifiedQuestion
	Governance EffectiveGovernance
}

// Find returns the verdict of one question.
func (b QuestionBoard) Find(id string) (ClassifiedQuestion, bool) {
	for _, classified := range b.Questions {
		if classified.Question.ID == id {
			return classified, true
		}
	}
	return ClassifiedQuestion{}, false
}

// InState returns the questions with one of the given verdicts, in the order of the board.
func (b QuestionBoard) InState(states ...QuestionState) []ClassifiedQuestion {
	selected := []ClassifiedQuestion{}
	for _, classified := range b.Questions {
		for _, state := range states {
			if classified.State == state {
				selected = append(selected, classified)
			}
		}
	}
	return selected
}

// UnresolvedCritical returns the identifiers of the critical questions of a scope that
// are asked or wait for another question.
func (b QuestionBoard) UnresolvedCritical(scope QuestionScope) []string {
	identifiers := []string{}
	for _, classified := range b.Questions {
		if classified.Question.Scope == scope && classified.Question.Critical() && classified.Unresolved() {
			identifiers = append(identifiers, classified.Question.ID)
		}
	}
	return identifiers
}
