package cli

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/discovery"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

const (
	discoveryFlagScope      = "scope"
	discoveryFlagProfile    = "profile"
	discoveryFlagName       = "name"
	discoveryFlagSubject    = "subject"
	discoveryFlagValue      = "value"
	discoveryFlagEvidence   = "evidence"
	discoveryFlagPath       = "path"
	discoveryFlagConfidence = "confidence"
	discoveryFlagStrategy   = "strategy"

	discoveryGatesRefused   = "a gate of the project refused the transition; see the failed checks above"
	discoveryDoctorBlocking = "a blocking check failed; see the checks above"
)

func init() {
	commandRegistrations = append(commandRegistrations, registerDiscoveryCommands)
}

func registerDiscoveryCommands(root *cobra.Command, current *session) {
	root.AddCommand(discoveryDiscoverCommand(current), discoveryInitializeCommand(current), discoveryDoctorCommand(current))
	current.group(root, "governance", "Read and change the governance of the project").AddCommand(discoveryDriftCommand(current))
}

func discoveryDiscoverCommand(current *session) *cobra.Command {
	input := discovery.DiscoverInput{}
	discover := &cobra.Command{
		Use: "discover", Short: "Recognize the machine, the harness and the project with the declared detectors", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			result, err := current.container.Discovery().Discover.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.DiscoveryMapper{}.ToResponse(result)); err != nil {
				return err
			}
			return refusal(!result.Settled(), domainerrors.GateFailed, discoveryGatesRefused)
		},
	}
	discover.Flags().StringVar(&input.Scope, discoveryFlagScope, policies.DiscoveryScopeAll, "what to recognize: machine, harness, project or all")
	discover.AddCommand(discoveryRecordCommand(current))
	return discover
}

func discoveryRecordCommand(current *session) *cobra.Command {
	input := discovery.RecordFindingInput{}
	record := &cobra.Command{
		Use: "record", Short: "Record a finding detectors cannot see, as inferred and with its evidence", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			result, err := current.container.Discovery().Record.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DiscoveryRecordedFindingMapper{}.ToResponse(result))
		},
	}
	record.Flags().StringVar(&input.Subject, discoveryFlagSubject, "", "identifier of what the finding is about, such as testing.framework")
	record.Flags().StringVar(&input.Value, discoveryFlagValue, "", "what was found")
	record.Flags().StringArrayVar(&input.Evidence, discoveryFlagEvidence, []string{}, "what was seen; repeat for each piece of evidence")
	record.Flags().StringArrayVar(&input.Paths, discoveryFlagPath, []string{}, "file where it was seen; repeat for each file")
	record.Flags().StringVar(&input.Confidence, discoveryFlagConfidence, "", "high, medium or low; medium when omitted")
	record.Flags().StringVar(&input.Strategy, discoveryFlagStrategy, "", "adopt, complement, improve or none; none when omitted")
	return record
}

func discoveryInitializeCommand(current *session) *cobra.Command {
	input := discovery.InitializeProjectInput{}
	initialize := &cobra.Command{
		Use: "init", Short: "Create the .sdd directory, recognize the project and make it ready", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			result, err := current.container.Discovery().Initialize.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.DiscoveryInitializationMapper{}.ToResponse(result)); err != nil {
				return err
			}
			return refusal(!result.Ready(), domainerrors.GateFailed, discoveryGatesRefused)
		},
	}
	initialize.Flags().StringVar(&input.Profile, discoveryFlagProfile, "", "governance profile of a new project; "+discovery.DefaultProfile+" when omitted")
	initialize.Flags().StringVar(&input.Name, discoveryFlagName, "", "name of a new project; the directory name when omitted")
	return initialize
}

func discoveryDoctorCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "doctor", Short: "Report the health of the machine, the harness, the plugin and the project", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			diagnosis, err := current.container.Discovery().Diagnose.Execute(command.Context())
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.DiscoveryDiagnosisMapper{}.ToResponse(diagnosis)); err != nil {
				return err
			}
			return refusal(!diagnosis.Healthy(), domainerrors.EnvironmentNotReady, discoveryDoctorBlocking)
		},
	}
}

func discoveryDriftCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "drift", Short: "Compare the recorded fingerprint of the project with its files", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			drift, err := current.container.Discovery().Drift.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DiscoveryDriftMapper{}.ToResponse(drift))
		},
	}
}
