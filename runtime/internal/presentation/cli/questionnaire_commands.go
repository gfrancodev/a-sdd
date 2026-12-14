package cli

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/questionnaire"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

const (
	questionnaireFlagRationale = "rationale"
	questionnaireFlagRemaining = "remaining"
	questionnaireAuthorityHelp = "who recorded it: user when the person said so in this session, agent otherwise"
	questionnaireDelegateUsage = "name one question or pass --remaining, not both"
)

func init() {
	commandRegistrations = append(commandRegistrations, registerQuestionnaireCommands)
}

func registerQuestionnaireCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "governance", "Read and change the governance of the project")
	commands.AddCommand(questionnaireQuestionsCommand(current), questionnaireAnswerCommand(current), questionnaireDelegateCommand(current))
}

// questionnaireDemand reads the demand flag the governance group shares with its commands.
func questionnaireDemand(command *cobra.Command) string {
	demand, err := command.Flags().GetString(flagDemand)
	if err != nil {
		return ""
	}
	return demand
}

func questionnaireQuestionsCommand(current *session) *cobra.Command {
	input := questionnaire.ListQuestionsInput{}
	command := &cobra.Command{
		Use: "questions", Short: "Next batch of pending questions, each with options, recommendation, impact and delegated value", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			input.Demand = questionnaireDemand(command)
			useCases := current.container.Questionnaire()
			counts, err := useCases.Recount.Execute(command.Context(), questionnaire.RecountOpenInput{Demand: input.Demand})
			if err != nil {
				return err
			}
			batch, err := useCases.Questions.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.QuestionMapper{}.ToBatch(batch, counts))
		},
	}
	command.Flags().StringVar(&input.Questionnaire, "questionnaire", "", "only the questions of one questionnaire of the catalog")
	command.Flags().IntVar(&input.Maximum, "max", 0, "ask fewer questions than governance allows in one batch")
	command.Flags().BoolVar(&input.All, "all", false, "also list the questions that are settled or do not apply, with the reason")
	return command
}

func questionnaireAnswerCommand(current *session) *cobra.Command {
	input := questionnaire.AnswerQuestionInput{}
	command := &cobra.Command{
		Use: "answer <question> <option-or-value>", Short: "Record the answer of the authority of a question as confirmed", Args: cobra.ExactArgs(2),
		RunE: func(command *cobra.Command, arguments []string) error {
			input.Question, input.Value, input.Demand = arguments[0], arguments[1], questionnaireDemand(command)
			outcome, err := current.container.Questionnaire().Answer.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.QuestionMapper{}.ToOutcome(outcome))
		},
	}
	command.Flags().StringVar(&input.Authority, flagAuthority, services.ActorAgent, questionnaireAuthorityHelp)
	command.Flags().StringVar(&input.Rationale, questionnaireFlagRationale, "", "why the authority chose it")
	return command
}

func questionnaireDelegateCommand(current *session) *cobra.Command {
	authority, rationale, remaining := "", "", false
	command := &cobra.Command{
		Use: "delegate [question]", Short: "Record a question as delegated: the recommendation applies", Args: cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			if remaining == (len(arguments) == 1) {
				return domainerrors.New(domainerrors.ArgumentInvalid, questionnaireDelegateUsage)
			}
			outcome, err := questionnaireDelegate(command, current, append(arguments, "")[0], authority, rationale)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.QuestionMapper{}.ToOutcome(outcome))
		},
	}
	command.Flags().BoolVar(&remaining, questionnaireFlagRemaining, false, "every question the ask threshold delegated; with --authority user also the ones that would be asked, except the critical ones")
	command.Flags().StringVar(&authority, flagAuthority, services.ActorAgent, questionnaireAuthorityHelp)
	command.Flags().StringVar(&rationale, questionnaireFlagRationale, "", "why the choice was left to the agent")
	return command
}

// questionnaireDelegate delegates the named question, or every remaining one when none is named.
func questionnaireDelegate(command *cobra.Command, current *session, question string, authority string, rationale string) (questionnaire.QuestionOutcome, error) {
	useCases, demand := current.container.Questionnaire(), questionnaireDemand(command)
	if question == "" {
		return useCases.DelegateRemaining.Execute(command.Context(), questionnaire.DelegateRemainingInput{Authority: authority, Rationale: rationale, Demand: demand})
	}
	return useCases.Delegate.Execute(command.Context(), questionnaire.DelegateQuestionInput{Question: question, Authority: authority, Rationale: rationale, Demand: demand})
}
