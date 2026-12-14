package policies

import (
	"regexp"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	decisionActorUser             = "user"
	decisionActorAgent            = "agent"
	decisionDetailActor           = "the authority that records is agent or user, got "
	decisionDetailDelegates       = " is delegated only by the word of the user; record it with --authority user"
	decisionDetailByQuestion      = " records the question "
	decisionDetailUseGovernance   = ", which sets a governance policy; settle it with asdd governance answer or asdd governance delegate"
	decisionMinimumCritical       = 2
	decisionDetailTitle           = "a decision needs a title phrased as a question"
	decisionDetailContext         = "a decision needs a context that says what goes wrong if it is answered badly"
	decisionDetailDomain          = "the category must be an identifier such as architecture or security, got "
	decisionDetailSeverity        = "the criticality must be critical, high, medium, low or informational, got "
	decisionDetailAuthority       = "the authority must be user, owner, maintainer, organization, agent or runtime, got "
	decisionDetailAlternative     = "an option needs an identifier that is a name and a text, got "
	decisionDetailDuplicate       = "the option is listed twice: "
	decisionDetailRecommendation  = "the recommendation is not one of the options: "
	decisionDetailCritical        = "a critical decision needs at least two options, each with what it gives and what it costs"
	decisionDetailReference       = "not a valid reference: "
	decisionDetailOwner           = " belongs to the "
	decisionDetailRecordAnswer    = "; ask the person and record the answer with --authority user"
	decisionDetailSettled         = " is already "
	decisionDetailReopen          = "; only the user reopens it by deciding again with --authority user"
	decisionDetailOffers          = " offers: "
	decisionDetailNoRecommended   = " records no recommendation to apply; resolve it by naming an option"
	decisionDetailEmptySelection  = "name what was selected"
	decisionDetailNoRoute         = "the state machine of decisions has no path from "
	decisionDetailRouteTo         = " to "
	decisionIdentifierExpression  = `^[a-z][a-z0-9]*([.\-][a-z0-9]+)*$`
	decisionRecordExpression      = `^[A-Z][A-Z0-9]*(-[A-Z0-9]+)*$`
	decisionAlternativeExpression = `^[A-Za-z_][A-Za-z0-9._\-]*$`
)

var (
	decisionIdentifierPattern  = regexp.MustCompile(decisionIdentifierExpression)
	decisionRecordPattern      = regexp.MustCompile(decisionRecordExpression)
	decisionAlternativePattern = regexp.MustCompile(decisionAlternativeExpression)
)

var decisionSeverities = map[string]bool{"critical": true, "high": true, "medium": true, "low": true, "informational": true}

var decisionAuthorities = map[string]bool{
	entities.DecisionAuthorityUser: true, entities.DecisionAuthorityOwner: true, entities.DecisionAuthorityMaintainer: true,
	entities.DecisionAuthorityOrganization: true, entities.DecisionAuthorityAgent: true, entities.DecisionAuthorityRuntime: true,
}

// DecisionRules hold the rules of the decision register that do not depend on infrastructure.
type DecisionRules struct{}

// decisionCheck is one requirement a new decision must meet.
type decisionCheck func(decision entities.Decision) (string, bool)

var decisionChecks []decisionCheck

func init() {
	decisionChecks = []decisionCheck{
		func(decision entities.Decision) (string, bool) { return decisionDetailTitle, decision.Title != "" },
		func(decision entities.Decision) (string, bool) { return decisionDetailContext, decision.Context != "" },
		func(decision entities.Decision) (string, bool) {
			return decisionDetailDomain + decision.Domain, decisionIdentifierPattern.MatchString(decision.Domain)
		},
		func(decision entities.Decision) (string, bool) {
			return decisionDetailSeverity + decision.Severity, decisionSeverities[decision.Severity]
		},
		func(decision entities.Decision) (string, bool) {
			return decisionDetailAuthority + decision.Authority, decisionAuthorities[decision.Authority]
		},
		decisionAlternativesWellFormed,
		decisionRecommendationListed,
		func(decision entities.Decision) (string, bool) {
			return decisionDetailCritical, !decision.Critical() || decisionComparable(decision)
		},
		decisionReferencesWellFormed,
	}
}

// Check refuses a decision the register schema or the quality bar of decisions would not accept.
func (DecisionRules) Check(decision entities.Decision) error {
	for _, check := range decisionChecks {
		if detail, met := check(decision); !met {
			return domainerrors.New(domainerrors.DecisionInvalid, detail)
		}
	}
	return nil
}

// MayDecide refuses the agent when the decision belongs to a person, and refuses it a
// change to a decision that is already confirmed or delegated.
func (DecisionRules) MayDecide(decision entities.Decision, actor string) error {
	if questionHumanAuthorities[decision.Authority] && actor != decisionActorUser {
		return domainerrors.New(domainerrors.AuthorityRequired, decision.ID+decisionDetailOwner+decision.Authority+decisionDetailRecordAnswer)
	}
	if decision.Resolved() && actor != decisionActorUser {
		return domainerrors.New(domainerrors.DecisionSettled, decision.ID+decisionDetailSettled+string(decision.Status)+decisionDetailReopen)
	}
	return nil
}

// Actor refuses an actor the runtime does not record decisions for.
func (DecisionRules) Actor(actor string) error {
	if actor != decisionActorUser && actor != decisionActorAgent {
		return domainerrors.New(domainerrors.ArgumentInvalid, decisionDetailActor+actor)
	}
	return nil
}

// MayDelegate refuses a delegation that does not come from the user: only an authority
// hands its decision to the agent.
func (DecisionRules) MayDelegate(decision entities.Decision, actor string) error {
	if actor != decisionActorUser {
		return domainerrors.New(domainerrors.AuthorityRequired, decision.ID+decisionDetailDelegates)
	}
	return nil
}

// SettledHere refuses a decision that records a question with a governance policy: the
// decision and the policy change together, through the commands of governance.
func (DecisionRules) SettledHere(decision entities.Decision) error {
	if decision.Question != "" && len(decision.Policies) > 0 {
		return domainerrors.New(domainerrors.DecisionAnsweredByQuestion, decision.ID+decisionDetailByQuestion+decision.Question+decisionDetailUseGovernance)
	}
	return nil
}

// Select returns the selection of an option. A decision that lists alternatives accepts
// only one of them. A decision without alternatives records the text that was given.
func (DecisionRules) Select(decision entities.Decision, option string) (entities.DecisionSelection, error) {
	if _, listed := decision.Alternative(option); listed {
		return entities.DecisionSelection{Present: true, Ref: option}, nil
	}
	if len(decision.Alternatives) > 0 {
		return entities.DecisionSelection{}, domainerrors.New(domainerrors.OptionUnknown, decision.ID+decisionDetailOffers+strings.Join(decisionAlternativeIdentifiers(decision), questionListSeparator))
	}
	if strings.TrimSpace(option) == "" {
		return entities.DecisionSelection{}, domainerrors.New(domainerrors.DecisionInvalid, decisionDetailEmptySelection)
	}
	return entities.DecisionSelection{Present: true, Text: strings.TrimSpace(option)}, nil
}

// Recommended returns the selection a delegation applies: the recommendation the decision records.
func (DecisionRules) Recommended(decision entities.Decision) (entities.DecisionSelection, error) {
	if !decision.Selected.Present {
		return entities.DecisionSelection{}, domainerrors.New(domainerrors.DecisionInvalid, decision.ID+decisionDetailNoRecommended)
	}
	return entities.DecisionSelection{Present: true, Ref: decision.Selected.Ref, Text: decision.Selected.Text}, nil
}

// Route returns the states to move through to reach a target: directly, or through the
// initial state when the decision is reopened and decided again. It explains why when
// the state machine has no path.
func (DecisionRules) Route(machine entities.StateMachine, current string, target string) ([]string, string) {
	if _, direct := machine.Find(current, target); direct {
		return []string{target}, ""
	}
	_, reopens := machine.Find(current, machine.Initial())
	_, decides := machine.Find(machine.Initial(), target)
	if reopens && decides {
		return []string{machine.Initial(), target}, ""
	}
	return nil, decisionDetailNoRoute + current + decisionDetailRouteTo + target
}

func decisionAlternativesWellFormed(decision entities.Decision) (string, bool) {
	seen := map[string]bool{}
	for _, alternative := range decision.Alternatives {
		if !decisionAlternativePattern.MatchString(alternative.ID) || alternative.Name == "" {
			return decisionDetailAlternative + alternative.ID, false
		}
		if seen[alternative.ID] {
			return decisionDetailDuplicate + alternative.ID, false
		}
		seen[alternative.ID] = true
	}
	return "", true
}

func decisionRecommendationListed(decision entities.Decision) (string, bool) {
	_, listed := decision.Alternative(decision.Selected.Ref)
	return decisionDetailRecommendation + decision.Selected.Ref, decision.Selected.Ref == "" || listed
}

// decisionComparable reports whether a decision offers a real choice: two alternatives
// or more, each with a benefit and a trade off.
func decisionComparable(decision entities.Decision) bool {
	for _, alternative := range decision.Alternatives {
		if len(alternative.Benefits) == 0 || len(alternative.TradeOffs) == 0 {
			return false
		}
	}
	return len(decision.Alternatives) >= decisionMinimumCritical
}

func decisionReferencesWellFormed(decision entities.Decision) (string, bool) {
	for _, task := range append(append([]string{}, decision.Tasks...), decision.Question) {
		if task != "" && !decisionRecordPattern.MatchString(task) {
			return decisionDetailReference + task, false
		}
	}
	for _, policy := range decision.Policies {
		if !decisionIdentifierPattern.MatchString(policy) {
			return decisionDetailReference + policy, false
		}
	}
	return "", true
}

func decisionAlternativeIdentifiers(decision entities.Decision) []string {
	identifiers := []string{}
	for _, alternative := range decision.Alternatives {
		identifiers = append(identifiers, alternative.ID)
	}
	return identifiers
}
