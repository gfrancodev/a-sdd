package policies_test

import (
	"reflect"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	questionTestPolicy     = "git.workflow"
	questionTestOther      = "git.merge"
	questionTestProtected  = "git.push"
	questionTestGit        = "git-repository"
	questionTestSensitive  = "security-sensitive"
	questionTestConfirmed  = "policy-already-confirmed"
	questionTestLocked     = "policy-inherited-and-locked"
	questionTestDetected   = "policy-detected-with-high-confidence"
	questionTestFirst      = "GOV-GIT-001"
	questionTestSecond     = "GOV-GIT-002"
	questionTestThird      = "GOV-GIT-003"
	questionTestDemandOne  = "DEM-ARCH-001"
	questionTestDemandTwo  = "DEM-ARCH-002"
	questionTestOptionA    = "first"
	questionTestOptionB    = "second"
	questionTestValueA     = "value-a"
	questionTestValueB     = "value-b"
	questionTestOrderFirst = 10
	questionTestOrderLater = 20
)

func questionTestEvaluator() policies.ConditionEvaluator {
	equals := func(field string, value string) *entities.ConditionNode {
		return &entities.ConditionNode{Operator: "equals", Field: field, Value: value}
	}
	detected := &entities.ConditionNode{Operator: "all", Children: []entities.ConditionNode{*equals("question.policy-status", "detected"), *equals("question.policy-confidence", "high")}}
	return policies.NewConditionEvaluator(entities.ConditionSet{Conditions: map[string]entities.Condition{
		questionTestGit:       {ID: questionTestGit, Root: equals("project.vcs", "git")},
		questionTestSensitive: {ID: questionTestSensitive, Root: equals("demand.security-sensitive", "true")},
		questionTestConfirmed: {ID: questionTestConfirmed, Root: &entities.ConditionNode{Operator: "in", Field: "question.policy-status", Values: "confirmed delegated"}},
		questionTestLocked:    {ID: questionTestLocked, Root: equals("question.policy-locked", "true")},
		questionTestDetected:  {ID: questionTestDetected, Root: detected},
	}})
}

// questionTestPolicyState is the standing of one policy in the governance of a test.
type questionTestPolicyState struct {
	value     string
	layer     entities.GovernanceLayer
	status    entities.PolicyStatus
	protected bool
	locked    bool
}

func questionTestGovernance(threshold string, states map[string]questionTestPolicyState) entities.EffectiveGovernance {
	governance := entities.EffectiveGovernance{Policies: map[string]entities.EffectivePolicy{
		policies.QuestionAskThresholdPolicy: {Definition: entities.PolicyDefinition{ID: policies.QuestionAskThresholdPolicy}, Value: threshold, Layer: entities.LayerPlugin, Status: entities.StatusDefault},
	}}
	for id, state := range states {
		governance.Policies[id] = entities.EffectivePolicy{Definition: entities.PolicyDefinition{ID: id, Protected: state.protected}, Value: state.value, Layer: state.layer, Status: state.status, Locked: state.locked}
	}
	return governance
}

func questionTestDefault() questionTestPolicyState {
	return questionTestPolicyState{value: questionTestValueB, layer: entities.LayerPlugin, status: entities.StatusDefault}
}

func questionTestQuestion(id string, policy string, severity string) entities.Question {
	return entities.Question{
		ID: id, Questionnaire: "onboarding.git", Domain: "git", Scope: entities.QuestionScopeOnboarding, Order: questionTestOrderFirst,
		Policy: policy, Severity: severity, Persistence: entities.QuestionPersistenceRepository, Authority: entities.DecisionAuthorityOwner,
		SkipWhen:       []string{questionTestConfirmed, questionTestLocked, questionTestDetected},
		Options:        []entities.QuestionOption{{ID: questionTestOptionA, Value: questionTestValueA}, {ID: questionTestOptionB, Value: questionTestValueB}},
		Recommendation: entities.QuestionRecommendation{Strategy: entities.QuestionRecommendationFixed, Option: questionTestOptionA, Text: "take the first"},
	}
}

func questionTestDemandQuestion(id string, severity string) entities.Question {
	question := questionTestQuestion(id, "", severity)
	question.Scope, question.Persistence, question.SkipWhen = entities.QuestionScopeDemand, entities.QuestionPersistenceDemand, nil
	question.Options = []entities.QuestionOption{{ID: questionTestOptionA}, {ID: questionTestOptionB}}
	return question
}

func questionTestEvidence(governance entities.EffectiveGovernance) policies.QuestionEvidence {
	return policies.QuestionEvidence{
		Governance: governance, Findings: map[string]entities.PolicyAssignment{}, Facts: entities.Facts{"project.vcs": "git"},
		Evaluator: questionTestEvaluator(), Decisions: map[string]entities.Decision{},
		Scopes: []entities.QuestionScope{entities.QuestionScopeOnboarding, entities.QuestionScopeDemand},
	}
}

func questionTestVerdict(t *testing.T, catalog entities.QuestionCatalog, evidence policies.QuestionEvidence, id string) entities.ClassifiedQuestion {
	t.Helper()
	classified, found := policies.QuestionSelector{}.Classify(catalog, evidence).Find(id)
	if !found {
		t.Fatalf("the board does not hold %s", id)
	}
	return classified
}

func TestQuestionSelectorPolicyStanding(t *testing.T) {
	cases := []struct {
		name      string
		severity  string
		threshold string
		state     questionTestPolicyState
		adjust    func(question *entities.Question, evidence *policies.QuestionEvidence)
		expected  entities.QuestionState
	}{
		{name: "a critical question is asked whatever the threshold", severity: entities.QuestionSeverityCritical, threshold: entities.QuestionSeverityCritical, state: questionTestDefault(), expected: entities.QuestionAsk},
		{name: "a question below the threshold is delegated", severity: entities.QuestionSeverityHigh, threshold: entities.QuestionSeverityCritical, state: questionTestDefault(), expected: entities.QuestionDelegate},
		{name: "a question that reaches the threshold is asked", severity: entities.QuestionSeverityHigh, threshold: entities.QuestionSeverityHigh, state: questionTestDefault(), expected: entities.QuestionAsk},
		{name: "a question above a low threshold is asked", severity: entities.QuestionSeverityMedium, threshold: entities.QuestionSeverityLow, state: questionTestDefault(), expected: entities.QuestionAsk},
		{name: "an unknown threshold asks everything", severity: entities.QuestionSeverityLow, threshold: "", state: questionTestDefault(), expected: entities.QuestionAsk},
		{name: "a protected policy below the threshold is deferred", severity: entities.QuestionSeverityHigh, threshold: entities.QuestionSeverityCritical, state: questionTestPolicyState{value: questionTestValueB, layer: entities.LayerPlugin, status: entities.StatusDefault, protected: true}, expected: entities.QuestionDefer},
		{name: "a protected critical question is asked", severity: entities.QuestionSeverityCritical, threshold: entities.QuestionSeverityCritical, state: questionTestPolicyState{value: questionTestValueB, layer: entities.LayerPlugin, status: entities.StatusDefault, protected: true}, expected: entities.QuestionAsk},
		{name: "a confirmed policy is skipped", severity: entities.QuestionSeverityCritical, threshold: entities.QuestionSeverityCritical, state: questionTestPolicyState{value: questionTestValueA, layer: entities.LayerRepository, status: entities.StatusConfirmed}, expected: entities.QuestionSkip},
		{name: "a delegated policy is skipped", severity: entities.QuestionSeverityCritical, threshold: entities.QuestionSeverityCritical, state: questionTestPolicyState{value: questionTestValueA, layer: entities.LayerRepository, status: entities.StatusDelegated}, expected: entities.QuestionSkip},
		{name: "a locked policy is skipped", severity: entities.QuestionSeverityCritical, threshold: entities.QuestionSeverityCritical, state: questionTestPolicyState{value: questionTestValueA, layer: entities.LayerOrganization, status: entities.StatusDefault, locked: true}, expected: entities.QuestionSkip},
		{name: "a value of the profile is a default, not an answer", severity: entities.QuestionSeverityCritical, threshold: entities.QuestionSeverityCritical, state: questionTestPolicyState{value: questionTestValueA, layer: entities.LayerProfile, status: entities.StatusConfirmed}, expected: entities.QuestionAsk},
		{name: "a detected policy is skipped", severity: entities.QuestionSeverityCritical, threshold: entities.QuestionSeverityCritical, state: questionTestPolicyState{value: questionTestValueA, layer: entities.LayerRepository, status: entities.StatusDetected}, expected: entities.QuestionSkip},
		{name: "an inferred policy is still asked", severity: entities.QuestionSeverityCritical, threshold: entities.QuestionSeverityCritical, state: questionTestPolicyState{value: questionTestValueA, layer: entities.LayerRepository, status: entities.StatusInferred}, expected: entities.QuestionAsk},
		{name: "a protected policy is never settled by detection", severity: entities.QuestionSeverityCritical, threshold: entities.QuestionSeverityCritical, state: questionTestPolicyState{value: questionTestValueB, layer: entities.LayerRepository, status: entities.StatusDetected, protected: true}, expected: entities.QuestionAsk},
		{
			name: "detection skips only the questions that list the condition", severity: entities.QuestionSeverityCritical, threshold: entities.QuestionSeverityCritical,
			state: questionTestPolicyState{value: questionTestValueA, layer: entities.LayerRepository, status: entities.StatusDetected},
			adjust: func(question *entities.Question, _ *policies.QuestionEvidence) {
				question.SkipWhen = []string{questionTestLocked}
			},
			expected: entities.QuestionAsk,
		},
		{
			name: "a question whose applicability fails does not apply", severity: entities.QuestionSeverityCritical, threshold: entities.QuestionSeverityCritical, state: questionTestDefault(),
			adjust: func(question *entities.Question, evidence *policies.QuestionEvidence) {
				question.Applicability = []entities.QuestionRequirement{{Condition: questionTestGit}}
				evidence.Facts = entities.Facts{"project.vcs": "none"}
			},
			expected: entities.QuestionNotApplicable,
		},
		{
			name: "a question whose applicability holds is classified", severity: entities.QuestionSeverityCritical, threshold: entities.QuestionSeverityCritical, state: questionTestDefault(),
			adjust: func(question *entities.Question, _ *policies.QuestionEvidence) {
				question.Applicability = []entities.QuestionRequirement{{Condition: questionTestGit}}
			},
			expected: entities.QuestionAsk,
		},
		{
			name: "a condition that cannot be evaluated does not hold", severity: entities.QuestionSeverityCritical, threshold: entities.QuestionSeverityCritical, state: questionTestDefault(),
			adjust: func(question *entities.Question, _ *policies.QuestionEvidence) {
				question.Applicability = []entities.QuestionRequirement{{Condition: questionTestSensitive}}
			},
			expected: entities.QuestionNotApplicable,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			question := questionTestQuestion(questionTestFirst, questionTestPolicy, test.severity)
			evidence := questionTestEvidence(questionTestGovernance(test.threshold, map[string]questionTestPolicyState{questionTestPolicy: test.state}))
			if test.adjust != nil {
				test.adjust(&question, &evidence)
			}
			verdict := questionTestVerdict(t, entities.QuestionCatalog{Questions: []entities.Question{question}}, evidence, questionTestFirst)
			if verdict.State != test.expected {
				t.Fatalf("got %s (%s), expected %s", verdict.State, verdict.Reason, test.expected)
			}
			if verdict.Reason == "" {
				t.Fatal("every verdict states its reason")
			}
		})
	}
}

func TestQuestionSelectorDependencies(t *testing.T) {
	confirmed := func(value string) questionTestPolicyState {
		return questionTestPolicyState{value: value, layer: entities.LayerRepository, status: entities.StatusConfirmed}
	}
	cases := []struct {
		name         string
		states       map[string]questionTestPolicyState
		dependencies []entities.QuestionDependency
		expected     entities.QuestionState
	}{
		{
			name:         "a question waits while its required question is asked",
			states:       map[string]questionTestPolicyState{questionTestPolicy: questionTestDefault(), questionTestOther: questionTestDefault()},
			dependencies: []entities.QuestionDependency{{Question: questionTestSecond, Requires: questionTestFirst}},
			expected:     entities.QuestionWait,
		},
		{
			name:         "a settled required question satisfies a dependency without an option",
			states:       map[string]questionTestPolicyState{questionTestPolicy: confirmed(questionTestValueA), questionTestOther: questionTestDefault()},
			dependencies: []entities.QuestionDependency{{Question: questionTestSecond, Requires: questionTestFirst}},
			expected:     entities.QuestionAsk,
		},
		{
			name:         "the selected option is the one whose value is the effective value",
			states:       map[string]questionTestPolicyState{questionTestPolicy: confirmed(questionTestValueA), questionTestOther: questionTestDefault()},
			dependencies: []entities.QuestionDependency{{Question: questionTestSecond, Requires: questionTestFirst, WhenOption: questionTestOptionA}},
			expected:     entities.QuestionAsk,
		},
		{
			name:         "every required question settled and none satisfied makes the question not applicable",
			states:       map[string]questionTestPolicyState{questionTestPolicy: confirmed(questionTestValueB), questionTestOther: questionTestDefault()},
			dependencies: []entities.QuestionDependency{{Question: questionTestSecond, Requires: questionTestFirst, WhenOption: questionTestOptionA}},
			expected:     entities.QuestionNotApplicable,
		},
		{
			name:   "dependencies are alternatives: one satisfied is enough",
			states: map[string]questionTestPolicyState{questionTestPolicy: confirmed(questionTestValueB), questionTestOther: questionTestDefault()},
			dependencies: []entities.QuestionDependency{
				{Question: questionTestSecond, Requires: questionTestFirst, WhenOption: questionTestOptionA},
				{Question: questionTestSecond, Requires: questionTestFirst, WhenOption: questionTestOptionB},
			},
			expected: entities.QuestionAsk,
		},
		{
			name:   "a satisfied dependency wins over one that still waits",
			states: map[string]questionTestPolicyState{questionTestPolicy: confirmed(questionTestValueA), questionTestOther: questionTestDefault(), questionTestProtected: questionTestDefault()},
			dependencies: []entities.QuestionDependency{
				{Question: questionTestSecond, Requires: questionTestThird},
				{Question: questionTestSecond, Requires: questionTestFirst, WhenOption: questionTestOptionA},
			},
			expected: entities.QuestionAsk,
		},
		{
			name:   "an unsatisfied dependency does not hide one that still waits",
			states: map[string]questionTestPolicyState{questionTestPolicy: confirmed(questionTestValueB), questionTestOther: questionTestDefault(), questionTestProtected: questionTestDefault()},
			dependencies: []entities.QuestionDependency{
				{Question: questionTestSecond, Requires: questionTestFirst, WhenOption: questionTestOptionA},
				{Question: questionTestSecond, Requires: questionTestThird},
			},
			expected: entities.QuestionWait,
		},
		{
			name:         "a required question the catalog does not declare keeps the question waiting",
			states:       map[string]questionTestPolicyState{questionTestPolicy: questionTestDefault(), questionTestOther: questionTestDefault()},
			dependencies: []entities.QuestionDependency{{Question: questionTestSecond, Requires: "GOV-GIT-999"}},
			expected:     entities.QuestionWait,
		},
		{
			name:   "a cycle of dependencies fails closed",
			states: map[string]questionTestPolicyState{questionTestPolicy: questionTestDefault(), questionTestOther: questionTestDefault()},
			dependencies: []entities.QuestionDependency{
				{Question: questionTestSecond, Requires: questionTestFirst},
				{Question: questionTestFirst, Requires: questionTestSecond},
			},
			expected: entities.QuestionWait,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			catalog := entities.QuestionCatalog{Dependencies: test.dependencies, Questions: []entities.Question{
				questionTestQuestion(questionTestFirst, questionTestPolicy, entities.QuestionSeverityCritical),
				questionTestQuestion(questionTestSecond, questionTestOther, entities.QuestionSeverityCritical),
				questionTestQuestion(questionTestThird, questionTestProtected, entities.QuestionSeverityCritical),
			}}
			verdict := questionTestVerdict(t, catalog, questionTestEvidence(questionTestGovernance(entities.QuestionSeverityCritical, test.states)), questionTestSecond)
			if verdict.State != test.expected {
				t.Fatalf("got %s (%s), expected %s", verdict.State, verdict.Reason, test.expected)
			}
		})
	}
}

func TestQuestionSelectorSettledStates(t *testing.T) {
	protected := questionTestPolicyState{value: questionTestValueB, layer: entities.LayerPlugin, status: entities.StatusDefault, protected: true}
	catalog := entities.QuestionCatalog{
		Questions: []entities.Question{
			questionTestQuestion(questionTestFirst, questionTestProtected, entities.QuestionSeverityHigh),
			questionTestQuestion(questionTestSecond, questionTestOther, entities.QuestionSeverityCritical),
			questionTestQuestion(questionTestThird, questionTestPolicy, entities.QuestionSeverityHigh),
		},
		Dependencies: []entities.QuestionDependency{
			{Question: questionTestSecond, Requires: questionTestFirst, WhenOption: questionTestOptionB},
			{Question: questionTestThird, Requires: questionTestSecond},
		},
	}
	governance := questionTestGovernance(entities.QuestionSeverityCritical, map[string]questionTestPolicyState{questionTestProtected: protected, questionTestOther: questionTestDefault(), questionTestPolicy: questionTestDefault()})
	board := policies.QuestionSelector{}.Classify(catalog, questionTestEvidence(governance))

	deferred, _ := board.Find(questionTestFirst)
	if deferred.State != entities.QuestionDefer || !deferred.Settled || deferred.SelectedOption != questionTestOptionB {
		t.Fatalf("a deferred question is settled with the option of the compiled value, got %+v", deferred)
	}
	asked, _ := board.Find(questionTestSecond)
	if asked.State != entities.QuestionAsk || asked.Settled {
		t.Fatalf("the dependent of a deferred question is asked and not settled, got %s settled=%t", asked.State, asked.Settled)
	}
	waiting, _ := board.Find(questionTestThird)
	if waiting.State != entities.QuestionWait || waiting.Settled {
		t.Fatalf("a question waits for an asked question, got %s", waiting.State)
	}
	if unresolved := board.UnresolvedCritical(entities.QuestionScopeOnboarding); !reflect.DeepEqual(unresolved, []string{questionTestSecond}) {
		t.Fatalf("only the critical question that is asked or waits is unresolved, got %v", unresolved)
	}
	if pending := board.InState(entities.QuestionAsk, entities.QuestionDefer); len(pending) != 2 || !pending[0].Pending() || waiting.Pending() {
		t.Fatalf("asked and deferred questions are pending, waiting ones are not, got %d", len(pending))
	}
}

func TestQuestionSelectorDemandQuestions(t *testing.T) {
	open := entities.Decision{ID: "DEC-001", Status: entities.DecisionUnresolved, Question: questionTestDemandOne}
	chosen := entities.Decision{ID: "DEC-001", Status: entities.DecisionConfirmed, Question: questionTestDemandOne, Selected: entities.DecisionSelection{Present: true, Ref: questionTestOptionB}}
	provisional := entities.Decision{ID: "DEC-002", Status: entities.DecisionInferred, Question: questionTestDemandTwo}
	dependency := []entities.QuestionDependency{{Question: questionTestDemandTwo, Requires: questionTestDemandOne, WhenOption: questionTestOptionB}}
	cases := []struct {
		name      string
		severity  string
		decisions map[string]entities.Decision
		question  string
		expected  entities.QuestionState
	}{
		{name: "a demand question the analysis did not open does not apply", severity: entities.QuestionSeverityCritical, decisions: map[string]entities.Decision{}, question: questionTestDemandOne, expected: entities.QuestionNotApplicable},
		{name: "an open critical decision makes the question asked", severity: entities.QuestionSeverityCritical, decisions: map[string]entities.Decision{questionTestDemandOne: open}, question: questionTestDemandOne, expected: entities.QuestionAsk},
		{name: "an open decision below the threshold is delegated", severity: entities.QuestionSeverityMedium, decisions: map[string]entities.Decision{questionTestDemandOne: open}, question: questionTestDemandOne, expected: entities.QuestionDelegate},
		{name: "a recorded decision answers the question", severity: entities.QuestionSeverityCritical, decisions: map[string]entities.Decision{questionTestDemandOne: chosen}, question: questionTestDemandOne, expected: entities.QuestionSkip},
		{name: "a question without a policy is settled only by its decision", severity: entities.QuestionSeverityCritical, decisions: map[string]entities.Decision{questionTestDemandTwo: provisional}, question: questionTestDemandTwo, expected: entities.QuestionWait},
		{name: "the option of the decision satisfies the dependency", severity: entities.QuestionSeverityCritical, decisions: map[string]entities.Decision{questionTestDemandOne: chosen, questionTestDemandTwo: provisional}, question: questionTestDemandTwo, expected: entities.QuestionAsk},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			catalog := entities.QuestionCatalog{Dependencies: dependency, Questions: []entities.Question{
				questionTestDemandQuestion(questionTestDemandOne, test.severity), questionTestDemandQuestion(questionTestDemandTwo, test.severity),
			}}
			evidence := questionTestEvidence(questionTestGovernance(entities.QuestionSeverityCritical, nil))
			evidence.Decisions = test.decisions
			verdict := questionTestVerdict(t, catalog, evidence, test.question)
			if verdict.State != test.expected {
				t.Fatalf("got %s (%s), expected %s", verdict.State, verdict.Reason, test.expected)
			}
		})
	}
}

func TestQuestionSelectorScopes(t *testing.T) {
	catalog := entities.QuestionCatalog{Questions: []entities.Question{
		questionTestQuestion(questionTestFirst, questionTestPolicy, entities.QuestionSeverityCritical),
		questionTestDemandQuestion(questionTestDemandOne, entities.QuestionSeverityCritical),
	}}
	evidence := questionTestEvidence(questionTestGovernance(entities.QuestionSeverityCritical, map[string]questionTestPolicyState{questionTestPolicy: questionTestDefault()}))
	evidence.Scopes = []entities.QuestionScope{entities.QuestionScopeOnboarding}
	evidence.Decisions = map[string]entities.Decision{questionTestFirst: {ID: "DEC-009", Status: entities.DecisionConfirmed, Question: questionTestFirst}}
	board := policies.QuestionSelector{}.Classify(catalog, evidence)

	if len(board.Questions) != 1 || board.Questions[0].Question.ID != questionTestFirst {
		t.Fatalf("the project scope holds only onboarding questions, got %d", len(board.Questions))
	}
	if board.Questions[0].State != entities.QuestionAsk || board.Questions[0].Decision != "" {
		t.Fatalf("a register never settles an onboarding question, governance does: got %s", board.Questions[0].State)
	}
	if _, found := board.Find(questionTestDemandOne); found {
		t.Fatal("a demand question is not part of the project scope")
	}
}

func TestQuestionSelectorAdvice(t *testing.T) {
	inferred := entities.PolicyAssignment{ID: questionTestPolicy, Value: questionTestValueB, Status: entities.StatusInferred, Origin: "discovery"}
	cases := []struct {
		name      string
		strategy  string
		state     questionTestPolicyState
		finding   *entities.PolicyAssignment
		option    string
		source    string
		delegated string
	}{
		{name: "a fixed recommendation is the named option and the delegated value", strategy: entities.QuestionRecommendationFixed, state: questionTestDefault(), option: questionTestOptionA, source: entities.QuestionRecommendationFromCatalog, delegated: questionTestValueA},
		{name: "a contextual recommendation nothing decided leaves the compiled value", strategy: entities.QuestionRecommendationContextual, state: questionTestDefault(), option: questionTestOptionA, source: entities.QuestionRecommendationFromCatalog, delegated: questionTestValueB},
		{name: "a finding below high confidence becomes the recommendation", strategy: entities.QuestionRecommendationContextual, state: questionTestPolicyState{value: questionTestValueB, layer: entities.LayerRepository, status: entities.StatusInferred}, finding: &inferred, option: questionTestOptionB, source: entities.QuestionRecommendationFromFinding, delegated: questionTestValueB},
		{name: "a value of the profile becomes the recommendation", strategy: entities.QuestionRecommendationFixed, state: questionTestPolicyState{value: questionTestValueB, layer: entities.LayerProfile, status: entities.StatusConfirmed}, option: questionTestOptionB, source: entities.QuestionRecommendationFromLayer, delegated: questionTestValueB},
		{name: "a protected policy keeps its compiled value when delegated", strategy: entities.QuestionRecommendationFixed, state: questionTestPolicyState{value: questionTestValueB, layer: entities.LayerPlugin, status: entities.StatusDefault, protected: true}, option: questionTestOptionA, source: entities.QuestionRecommendationFromCatalog, delegated: questionTestValueB},
		{name: "what discovery found for a protected policy is only the recommendation", strategy: entities.QuestionRecommendationFixed, state: questionTestPolicyState{value: questionTestValueA, layer: entities.LayerPlugin, status: entities.StatusDefault, protected: true}, finding: &inferred, option: questionTestOptionB, source: entities.QuestionRecommendationFromFinding, delegated: questionTestValueA},
		{name: "a value no option offers does not replace the recommendation", strategy: entities.QuestionRecommendationFixed, state: questionTestPolicyState{value: "elsewhere", layer: entities.LayerRepository, status: entities.StatusInferred}, option: questionTestOptionA, source: entities.QuestionRecommendationFromCatalog, delegated: questionTestValueA},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			question := questionTestQuestion(questionTestFirst, questionTestPolicy, entities.QuestionSeverityCritical)
			question.Recommendation.Strategy = test.strategy
			evidence := questionTestEvidence(questionTestGovernance(entities.QuestionSeverityCritical, map[string]questionTestPolicyState{questionTestPolicy: test.state}))
			if test.finding != nil {
				evidence.Findings[questionTestPolicy] = *test.finding
			}
			verdict := questionTestVerdict(t, entities.QuestionCatalog{Questions: []entities.Question{question}}, evidence, questionTestFirst)
			advice := verdict.Advice
			if advice.Option != test.option || advice.Source != test.source || advice.DelegatedValue != test.delegated {
				t.Fatalf("got option %s from %s delegating %s, expected %s from %s delegating %s", advice.Option, advice.Source, advice.DelegatedValue, test.option, test.source, test.delegated)
			}
			if verdict.Finding.Found != (test.finding != nil) {
				t.Fatalf("the finding must be reported with the question, got %+v", verdict.Finding)
			}
		})
	}
}

func TestQuestionSelectorAdviceWithoutPolicy(t *testing.T) {
	question := questionTestDemandQuestion(questionTestDemandOne, entities.QuestionSeverityMedium)
	evidence := questionTestEvidence(questionTestGovernance(entities.QuestionSeverityCritical, nil))
	evidence.Decisions = map[string]entities.Decision{questionTestDemandOne: {ID: "DEC-001", Status: entities.DecisionUnresolved, Question: questionTestDemandOne}}
	verdict := questionTestVerdict(t, entities.QuestionCatalog{Questions: []entities.Question{question}}, evidence, questionTestDemandOne)

	if verdict.Advice.DelegatedOption != questionTestOptionA || verdict.Advice.DelegatedValue != "" || verdict.Decision != "DEC-001" {
		t.Fatalf("a question without a policy delegates its recommended option, got %+v", verdict.Advice)
	}
}

func questionTestCandidate(id string, severity string, order int, followUpOf string) entities.ClassifiedQuestion {
	question := questionTestQuestion(id, "", severity)
	question.Order = order
	return entities.ClassifiedQuestion{Question: question, State: entities.QuestionAsk, FollowUpOf: followUpOf}
}

func questionTestIdentifiers(questions []entities.ClassifiedQuestion) []string {
	identifiers := []string{}
	for _, classified := range questions {
		identifiers = append(identifiers, classified.Question.ID)
	}
	return identifiers
}

func TestQuestionSelectorBatch(t *testing.T) {
	candidates := []entities.ClassifiedQuestion{
		questionTestCandidate("GOV-QA-002", entities.QuestionSeverityHigh, questionTestOrderLater, ""),
		questionTestCandidate("GOV-QA-001", entities.QuestionSeverityCritical, questionTestOrderLater, ""),
		questionTestCandidate("GOV-GIT-010", entities.QuestionSeverityCritical, questionTestOrderFirst, ""),
		questionTestCandidate("GOV-GIT-002", entities.QuestionSeverityCritical, questionTestOrderFirst, ""),
		questionTestCandidate("GOV-QA-007", entities.QuestionSeverityCritical, questionTestOrderLater, "GOV-GIT-001"),
		questionTestCandidate("GOV-GIT-003", entities.QuestionSeverityHigh, questionTestOrderFirst, ""),
	}
	cases := []struct {
		name         string
		limit        int
		dependencies []entities.QuestionDependency
		expected     []string
	}{
		{name: "severity, then follow up, then questionnaire order, then number", limit: 6, expected: []string{"GOV-QA-007", "GOV-GIT-002", "GOV-GIT-010", "GOV-QA-001", "GOV-GIT-003", "GOV-QA-002"}},
		{name: "the batch is cut to the limit", limit: 2, expected: []string{"GOV-QA-007", "GOV-GIT-002"}},
		{name: "a zero limit asks nothing", limit: 0, expected: []string{}},
		{
			name: "a question whose required question is in the batch waits and the batch is refilled", limit: 3,
			dependencies: []entities.QuestionDependency{{Question: "GOV-GIT-010", Requires: "GOV-GIT-002"}},
			expected:     []string{"GOV-QA-007", "GOV-GIT-002", "GOV-QA-001"},
		},
		{
			name: "a chain of dependencies leaves only its first question", limit: 4,
			dependencies: []entities.QuestionDependency{{Question: "GOV-GIT-010", Requires: "GOV-GIT-002"}, {Question: "GOV-QA-001", Requires: "GOV-GIT-010"}},
			expected:     []string{"GOV-QA-007", "GOV-GIT-002", "GOV-QA-001", "GOV-GIT-003"},
		},
		{
			name: "a question ordered before the one it requires waits too", limit: 6,
			dependencies: []entities.QuestionDependency{{Question: "GOV-GIT-002", Requires: "GOV-GIT-010"}},
			expected:     []string{"GOV-QA-007", "GOV-GIT-010", "GOV-QA-001", "GOV-GIT-003", "GOV-QA-002"},
		},
		{
			name: "a required question outside the batch holds nothing", limit: 2,
			dependencies: []entities.QuestionDependency{{Question: "GOV-GIT-002", Requires: "GOV-QA-002"}},
			expected:     []string{"GOV-QA-007", "GOV-GIT-002"},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			batch := policies.QuestionSelector{}.Batch(entities.QuestionCatalog{Dependencies: test.dependencies}, candidates, test.limit)
			if identifiers := questionTestIdentifiers(batch); !reflect.DeepEqual(identifiers, test.expected) {
				t.Fatalf("got %v, expected %v", identifiers, test.expected)
			}
		})
	}
}

func TestQuestionSelectorQueuesFollowUps(t *testing.T) {
	parent := questionTestQuestion(questionTestFirst, questionTestPolicy, entities.QuestionSeverityCritical)
	parent.FollowUps = []entities.QuestionFollowUp{{Question: questionTestSecond, WhenOption: questionTestOptionA}, {Question: questionTestThird, WhenOption: questionTestOptionB}}
	catalog := entities.QuestionCatalog{Questions: []entities.Question{
		parent, questionTestQuestion(questionTestSecond, questionTestOther, entities.QuestionSeverityCritical), questionTestQuestion(questionTestThird, questionTestProtected, entities.QuestionSeverityCritical),
	}}
	states := map[string]questionTestPolicyState{
		questionTestPolicy: {value: questionTestValueA, layer: entities.LayerRepository, status: entities.StatusConfirmed},
		questionTestOther:  questionTestDefault(), questionTestProtected: questionTestDefault(),
	}
	board := policies.QuestionSelector{}.Classify(catalog, questionTestEvidence(questionTestGovernance(entities.QuestionSeverityCritical, states)))

	chosen, _ := board.Find(questionTestSecond)
	other, _ := board.Find(questionTestThird)
	if chosen.FollowUpOf != questionTestFirst || other.FollowUpOf != "" {
		t.Fatalf("only the follow up of the chosen option is queued, got %q and %q", chosen.FollowUpOf, other.FollowUpOf)
	}
}
