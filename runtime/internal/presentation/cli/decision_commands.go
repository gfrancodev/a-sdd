package cli

import (
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/decision"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/questionnaire"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

const (
	decisionFlagRationale  = "rationale"
	decisionDemandHelp     = "demand of the register, defaults to the active one"
	decisionAuthorityHelp  = "who recorded it: user when the person said so in this session, agent otherwise"
	decisionPairExpected   = "expected option=text, got "
	decisionOptionUnlisted = "no --option declares "
	decisionOptionRepeated = "the option is declared twice: "
	decisionDefaultOwner   = entities.DecisionAuthorityUser
)

func init() { commandRegistrations = append(commandRegistrations, registerDecisionCommands) }

func registerDecisionCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "decision", "Keep the decision register of a demand")
	commands.AddCommand(decisionAddCommand(current), decisionOpenCommand(current), decisionListCommand(current), decisionResolveCommand(current), decisionDelegateCommand(current))
}

func decisionAddCommand(current *session) *cobra.Command {
	input := decision.AddDecisionInput{}
	options, benefits, tradeOffs := []string{}, []string{}, []string{}
	command := &cobra.Command{
		Use: "add", Short: "Register an open choice of the demand: options with what each gives and costs, one recommendation", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			alternatives, err := decisionAlternatives(options, benefits, tradeOffs)
			if err != nil {
				return err
			}
			input.Options = alternatives
			outcome, err := current.container.Questionnaire().AddDecision.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DecisionMapper{}.ToOutcome(outcome))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", decisionDemandHelp)
	command.Flags().StringVar(&input.Category, "category", "", "domain of the decision, such as architecture, data or security")
	command.Flags().StringVar(&input.Question, "question", "", "the choice, phrased as a question")
	command.Flags().StringVar(&input.Context, "context", "", "why it matters and what goes wrong when it is answered badly")
	command.Flags().StringArrayVar(&options, "option", nil, "one alternative as identifier=name, repeatable")
	command.Flags().StringArrayVar(&benefits, "benefit", nil, "what an option gives, as identifier=text, repeatable")
	command.Flags().StringArrayVar(&tradeOffs, "trade-off", nil, "what an option costs, as identifier=text, repeatable")
	command.Flags().StringVar(&input.Recommendation, "recommend", "", "identifier of the recommended option, recorded as provisional")
	command.Flags().StringVar(&input.Criticality, "criticality", "", "critical, high, medium, low or informational")
	command.Flags().StringVar(&input.Authority, flagAuthority, decisionDefaultOwner, "who must decide: user, owner, maintainer, organization, agent or runtime")
	command.Flags().StringVar(&input.Rationale, decisionFlagRationale, "", "why the recommended option is recommended")
	command.Flags().StringArrayVar(&input.Evidence, "evidence", nil, "a fact that supports the recommendation, repeatable")
	command.Flags().StringArrayVar(&input.Tasks, flagTask, nil, "a task the decision affects, repeatable")
	command.Flags().StringArrayVar(&input.Policies, "policy", nil, "a governance policy the decision affects, repeatable")
	return command
}

func decisionOpenCommand(current *session) *cobra.Command {
	input := questionnaire.OpenQuestionInput{}
	command := &cobra.Command{
		Use: "open <question>", Short: "Register a demand question of the catalog as an open decision of the demand", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			input.Question = arguments[0]
			outcome, err := current.container.Questionnaire().OpenDecision.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DecisionMapper{}.ToOutcome(outcome))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", decisionDemandHelp)
	return command
}

func decisionListCommand(current *session) *cobra.Command {
	input := decision.ListDecisionsInput{}
	command := &cobra.Command{
		Use: "list", Short: "List the decisions of the demand", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			listing, err := current.container.Questionnaire().ListDecisions.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DecisionMapper{}.ToList(listing))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", decisionDemandHelp)
	command.Flags().BoolVar(&input.Open, "open", false, "only the decisions that are unresolved, conflicting or inferred")
	return command
}

func decisionResolveCommand(current *session) *cobra.Command {
	input := decision.ResolveDecisionInput{}
	command := &cobra.Command{
		Use: "resolve <decision> <option>", Short: "Record the choice of the authority of a decision as confirmed", Args: cobra.ExactArgs(2),
		RunE: func(command *cobra.Command, arguments []string) error {
			input.Decision, input.Option = arguments[0], arguments[1]
			outcome, err := current.container.Questionnaire().ResolveDecision.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DecisionMapper{}.ToOutcome(outcome))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", decisionDemandHelp)
	command.Flags().StringVar(&input.Rationale, decisionFlagRationale, "", "why the option was chosen")
	command.Flags().StringVar(&input.Authority, flagAuthority, services.ActorAgent, decisionAuthorityHelp)
	return command
}

func decisionDelegateCommand(current *session) *cobra.Command {
	input := decision.DelegateDecisionInput{}
	command := &cobra.Command{
		Use: "delegate <decision>", Short: "Record that the authority left the decision to the agent: the recommendation applies", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			input.Decision = arguments[0]
			outcome, err := current.container.Questionnaire().DelegateDecision.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DecisionMapper{}.ToOutcome(outcome))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", decisionDemandHelp)
	command.Flags().StringVar(&input.Rationale, decisionFlagRationale, "", "why the choice was left to the agent")
	command.Flags().StringVar(&input.Authority, flagAuthority, services.ActorAgent, decisionAuthorityHelp)
	return command
}

// decisionAlternatives builds the options of a decision from the repeated flags, in the
// order the options were declared.
func decisionAlternatives(options []string, benefits []string, tradeOffs []string) ([]entities.DecisionAlternative, error) {
	alternatives, positions := []entities.DecisionAlternative{}, map[string]int{}
	for _, option := range options {
		identifier, name, err := decisionPair(option)
		if err != nil {
			return nil, err
		}
		if _, repeated := positions[identifier]; repeated {
			return nil, domainerrors.New(domainerrors.ArgumentInvalid, decisionOptionRepeated+identifier)
		}
		positions[identifier] = len(alternatives)
		alternatives = append(alternatives, entities.DecisionAlternative{ID: identifier, Name: name})
	}
	for _, benefit := range benefits {
		position, text, err := decisionOptionText(positions, benefit)
		if err != nil {
			return nil, err
		}
		alternatives[position].Benefits = append(alternatives[position].Benefits, text)
	}
	for _, tradeOff := range tradeOffs {
		position, text, err := decisionOptionText(positions, tradeOff)
		if err != nil {
			return nil, err
		}
		alternatives[position].TradeOffs = append(alternatives[position].TradeOffs, text)
	}
	return alternatives, nil
}

func decisionOptionText(positions map[string]int, value string) (int, string, error) {
	identifier, text, err := decisionPair(value)
	if err != nil {
		return 0, "", err
	}
	position, declared := positions[identifier]
	if !declared {
		return 0, "", domainerrors.New(domainerrors.ArgumentInvalid, decisionOptionUnlisted+identifier)
	}
	return position, text, nil
}

func decisionPair(value string) (string, string, error) {
	identifier, text, found := strings.Cut(value, pairSeparator)
	identifier, text = strings.TrimSpace(identifier), strings.TrimSpace(text)
	if !found || identifier == "" || text == "" {
		return "", "", domainerrors.New(domainerrors.ArgumentInvalid, decisionPairExpected+value)
	}
	return identifier, text, nil
}
