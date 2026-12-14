package policies

import (
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	questionActorUser            = "user"
	questionDetailOffers         = " offers: "
	questionDetailCustom         = " accepts a custom value only when it is valid for "
	questionDetailLocked         = " is locked by the layer "
	questionDetailLockedValue    = " with value "
	questionDetailOwnerAnswers   = " is answered by its authority, the "
	questionDetailRecordAnswer   = "; ask the person and record the answer with --authority user"
	questionDetailOwnerDelegates = " is delegated only by the word of its authority, the "
	questionDetailRecordWord     = "; record it with --authority user"
	questionDetailException      = " is protected: a demand never changes it, its question is answered for the project"
	questionDetailState          = " is "
	questionDetailBecause        = ": "
)

// questionHumanAuthorities are the authorities a person holds. The user of the session
// speaks for them, the agent never does.
var questionHumanAuthorities = map[string]bool{
	entities.DecisionAuthorityUser:         true,
	entities.DecisionAuthorityOwner:        true,
	entities.DecisionAuthorityMaintainer:   true,
	entities.DecisionAuthorityOrganization: true,
}

var questionDelegableByWord = map[entities.QuestionState]bool{entities.QuestionAsk: true, entities.QuestionDelegate: true, entities.QuestionDefer: true}

var questionReservedStates = map[entities.QuestionState]bool{entities.QuestionAsk: true, entities.QuestionDefer: true}

// QuestionAnswer is a value accepted as the answer to a question.
type QuestionAnswer struct {
	Option string
	Value  string
	Custom bool
}

// QuestionRules decide who may settle a question and with which value.
type QuestionRules struct {
	compiler GovernanceCompiler
}

// Resolve turns what was given, an option, the value of an option or a custom value,
// into an accepted answer.
func (r QuestionRules) Resolve(classified entities.ClassifiedQuestion, definition entities.PolicyDefinition, given string) (QuestionAnswer, error) {
	question := classified.Question
	if option, offered := question.Option(given); offered {
		return QuestionAnswer{Option: option.ID, Value: option.Value}, nil
	}
	if option, offered := question.OptionWithValue(given); offered {
		return QuestionAnswer{Option: option.ID, Value: option.Value}, nil
	}
	if !question.AllowCustom || strings.TrimSpace(given) == "" {
		return QuestionAnswer{}, domainerrors.New(domainerrors.OptionUnknown, question.ID+questionDetailOffers+strings.Join(questionOptionIdentifiers(question), questionListSeparator))
	}
	if question.Policy != "" && !r.compiler.ValidValue(definition, given) {
		return QuestionAnswer{}, domainerrors.New(domainerrors.PolicyValueInvalid, question.ID+questionDetailCustom+question.Policy)
	}
	return QuestionAnswer{Value: given, Custom: true}, nil
}

// MayAnswer refuses an answer to a locked policy and an answer that does not come from
// the authority of the question.
func (QuestionRules) MayAnswer(classified entities.ClassifiedQuestion, actor string) error {
	question := classified.Question
	if classified.Locked {
		return domainerrors.New(domainerrors.PolicyLocked, question.Policy+questionDetailLocked+string(classified.PolicyLayer)+questionDetailLockedValue+classified.CurrentValue)
	}
	if questionHumanAuthorities[question.Authority] && actor != questionActorUser {
		return domainerrors.New(domainerrors.AuthorityRequired, question.ID+questionDetailOwnerAnswers+question.Authority+questionDetailRecordAnswer)
	}
	return nil
}

// MayDelegate refuses a delegation the rules reserve: the agent delegates only what the
// ask threshold already delegated, the authority delegates any question that is pending.
func (QuestionRules) MayDelegate(classified entities.ClassifiedQuestion, actor string) error {
	question := classified.Question
	if classified.Locked {
		return domainerrors.New(domainerrors.PolicyLocked, question.Policy+questionDetailLocked+string(classified.PolicyLayer)+questionDetailLockedValue+classified.CurrentValue)
	}
	state := question.ID + questionDetailState + string(classified.State) + questionDetailBecause + classified.Reason
	if actor == questionActorUser && !questionDelegableByWord[classified.State] {
		return domainerrors.New(domainerrors.QuestionNotPending, state)
	}
	if actor != questionActorUser && questionReservedStates[classified.State] {
		return domainerrors.New(domainerrors.AuthorityRequired, question.ID+questionDetailOwnerDelegates+question.Authority+questionDetailBecause+classified.Reason+questionDetailRecordWord)
	}
	if actor != questionActorUser && classified.State != entities.QuestionDelegate {
		return domainerrors.New(domainerrors.QuestionNotPending, state)
	}
	return nil
}

// MayExcept refuses an answer of a demand that would change a protected policy. Only
// the question of the project changes it.
func (QuestionRules) MayExcept(classified entities.ClassifiedQuestion, value string, project entities.EffectiveGovernance) error {
	question := classified.Question
	inherited, _ := project.Value(question.Policy)
	if question.Persistence == entities.QuestionPersistenceDemand && classified.Protected && value != inherited {
		return domainerrors.New(domainerrors.AuthorityRequired, question.Policy+questionDetailException)
	}
	return nil
}

// Remaining returns the pending questions one delegation may settle at once. The agent
// takes what the threshold delegated. The word of the authority also covers the questions
// that would be asked, except the critical ones, which are delegated one by one.
func (QuestionRules) Remaining(board entities.QuestionBoard, actor string) []entities.ClassifiedQuestion {
	remaining := board.InState(entities.QuestionDelegate)
	if actor != questionActorUser {
		return remaining
	}
	for _, asked := range board.InState(entities.QuestionAsk) {
		if !asked.Question.Critical() {
			remaining = append(remaining, asked)
		}
	}
	return remaining
}

func questionOptionIdentifiers(question entities.Question) []string {
	identifiers := []string{}
	for _, option := range question.Options {
		identifiers = append(identifiers, option.ID)
	}
	return identifiers
}
