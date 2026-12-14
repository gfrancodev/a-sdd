package cli

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/control"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/evidence"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

const (
	flagTask    = "task"
	flagPayload = "payload"
)

// scopeFlags adds the flags that name the demand and the task a control applies to.
func scopeFlags(command *cobra.Command, scope *control.ControlScope) {
	command.PersistentFlags().StringVar(&scope.Demand, flagDemand, "", "demand, defaults to the active one")
	command.PersistentFlags().StringVar(&scope.Task, flagTask, "", "task the control applies to")
}

func registerControlCommands(root *cobra.Command, current *session) {
	hookCommands(root, current)
	gateCommands(root, current)
	capabilityCommands(root, current)
	guardCommands(root, current)
	evidenceCommands(root, current)
}

func hookCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "hook", "List and run the hooks of lifecycle events")
	scope := control.ControlScope{}
	scopeFlags(commands, &scope)
	payload := []string{}
	run := &cobra.Command{
		Use: "run <event>", Short: "Emit a lifecycle event and run its hooks", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			parsed, err := pairs(payload)
			if err != nil {
				return err
			}
			result, err := current.container.Control.RunHooks.Execute(command.Context(), control.RunHooksInput{Event: arguments[0], Scope: scope, Payload: parsed})
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.HookRunMapper{}.ToResponse(result)); err != nil {
				return err
			}
			return refusal(result.Blocked(), domainerrors.HookBlocked, "a blocking hook of "+arguments[0]+" failed")
		},
	}
	run.Flags().StringArrayVar(&payload, flagPayload, nil, "payload of the event as key=value, repeatable")
	commands.AddCommand(run, &cobra.Command{
		Use: "list", Short: "List every hook and whether governance enables it", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			listing, err := current.container.Control.ListHooks.Execute(command.Context(), scope)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.HookListMapper{}.ToResponse(listing))
		},
	})
}

func gateCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "gate", "List and evaluate gates")
	scope := control.ControlScope{}
	scopeFlags(commands, &scope)
	commands.AddCommand(&cobra.Command{
		Use: "list", Short: "List the gates the protocol declares", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			gates, err := current.container.Control.ListGates.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.GateMapper{}.ToList(gates))
		},
	}, &cobra.Command{
		Use: "evaluate <gate>", Short: "Evaluate one gate without moving anything", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			result, err := current.container.Control.EvaluateGate.Execute(command.Context(), control.EvaluateGateInput{Gate: arguments[0], Scope: scope})
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.GateMapper{}.ToResponse(result)); err != nil {
				return err
			}
			return refusal(!result.Passed(), domainerrors.GateFailed, arguments[0])
		},
	})
}

func capabilityCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "capability", "List, resolve and run capabilities")
	scope := control.ControlScope{}
	scopeFlags(commands, &scope)
	payload := []string{}
	run := &cobra.Command{
		Use: "run <capability>", Short: "Perform a capability and record the evidence", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			parsed, err := pairs(payload)
			if err != nil {
				return err
			}
			result, err := current.container.Control.RunCapability.Execute(command.Context(), control.RunCapabilityInput{Capability: arguments[0], Scope: scope, Payload: parsed})
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.CapabilityRunMapper{}.ToResponse(result)); err != nil {
				return err
			}
			if err := refusal(!result.Run.Resolved, domainerrors.CapabilityUnresolved, arguments[0]); err != nil {
				return err
			}
			return refusal(result.Run.Status == entities.OutcomeFailed, domainerrors.CapabilityFailed, arguments[0]+": "+result.Evidence.Summary)
		},
	}
	run.Flags().StringArrayVar(&payload, flagPayload, nil, "input of the capability as key=value, repeatable")
	commands.AddCommand(run, &cobra.Command{
		Use: "list", Short: "List every capability with the provider that performs it", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			catalog, err := current.container.Control.ListCapabilities.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.CapabilityMapper{}.ToList(catalog))
		},
	}, &cobra.Command{
		Use: "resolve <capability>", Short: "Tell which provider performs a capability in this project", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			resolved, err := current.container.Control.ResolveCapability.Execute(command.Context(), arguments[0])
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.CapabilityMapper{}.ToResponse(resolved)); err != nil {
				return err
			}
			return refusal(!resolved.Resolved, domainerrors.CapabilityUnresolved, arguments[0])
		},
	})
}

func guardCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "guard", "Ask the runtime whether an action of the agent is allowed")
	scope := control.ControlScope{}
	scopeFlags(commands, &scope)
	input := control.GuardToolUseInput{}
	toolUse := &cobra.Command{
		Use: "tool-use", Short: "Judge a command or a file access: allow, ask or deny", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			input.Scope, input.Owner = scope, taskOwner(input.Owner)
			decision, err := current.container.Control.GuardToolUse.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.GuardDecisionMapper{}.ToResponse(decision)); err != nil {
				return err
			}
			return refusal(decision.Decision == policies.GuardDeny, domainerrors.GuardDenied, decision.Guard+": "+decision.Reason)
		},
	}
	toolUse.Flags().StringVar(&input.Command, "command", "", "command line the tool is about to run")
	toolUse.Flags().StringVar(&input.Path, "path", "", "file the tool is about to read or write")
	toolUse.Flags().StringVar(&input.Access, "access", policies.AccessRead, "read or write")
	toolUse.Flags().StringVar(&input.Owner, "owner", "", "who makes the call, defaults to ASDD_AGENT; its leases are renewed")
	commands.AddCommand(toolUse, &cobra.Command{
		Use: "completion", Short: "Judge whether the agent may stop now", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			decision, err := current.container.Control.GuardCompletion.Execute(command.Context(), scope)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.GuardDecisionMapper{}.ToResponse(decision)); err != nil {
				return err
			}
			return refusal(decision.Decision == policies.GuardDeny, domainerrors.GuardDenied, decision.Reason)
		},
	})
}

func evidenceCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "evidence", "Read and record evidence")
	scope := control.ControlScope{}
	scopeFlags(commands, &scope)
	input := evidence.AttestInput{}
	attest := &cobra.Command{
		Use: "attest <subject>", Short: "Record what was observed about a criterion that no command can prove", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			input.Demand, input.Task, input.Subject = scope.Demand, scope.Task, arguments[0]
			recorded, err := current.container.Control.Attest.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.EvidenceMapper{}.ToResponse(recorded))
		},
	}
	attest.Flags().StringVar(&input.Observation, "observation", "", "what was observed, with how it was observed")
	attest.Flags().StringVar(&input.Status, "status", entities.OutcomePassed, "passed or failed")
	attest.Flags().StringVar(&input.Authority, flagAuthority, services.ActorAgent, "who attests: agent or user")
	commands.AddCommand(attest, &cobra.Command{
		Use: "list", Short: "List the evidence of the demand, newest first", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			records, err := current.container.Control.ListEvidence.Execute(command.Context(), evidence.ListEvidenceInput{Demand: scope.Demand, Task: scope.Task})
			if err != nil {
				return err
			}
			return current.printer.Print(responses.EvidenceMapper{}.ToList(records))
		},
	}, &cobra.Command{
		Use: "show <evidence>", Short: "Show one evidence with its stored output", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			detail, err := current.container.Control.ShowEvidence.Execute(command.Context(), evidence.ShowEvidenceInput{Demand: scope.Demand, ID: arguments[0]})
			if err != nil {
				return err
			}
			return current.printer.Print(responses.EvidenceMapper{}.ToDetail(detail))
		},
	})
}
