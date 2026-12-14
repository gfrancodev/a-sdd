package cli

import (
	"fmt"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/validation"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

func registerValidationCommands(root *cobra.Command, current *session) {
	root.AddCommand(&cobra.Command{
		Use:   "validate",
		Short: "Validate the plugin sources: schemas, assertions, references, flows, glossary coverage",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			report, err := current.container.ValidatePlugin.Execute(command.Context())
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.ValidationReportMapper{}.ToResponse(report)); err != nil {
				return err
			}
			if !report.Passed() {
				return domainerrors.New(domainerrors.PluginInvalid, fmt.Sprintf("%d blocking issues", report.BlockingCount()))
			}
			return nil
		},
	})
	specification := &cobra.Command{Use: "spec", Short: "Work with specification documents"}
	specification.AddCommand(&cobra.Command{
		Use:   "validate <file>",
		Short: "Validate one A-SDD document against the schema of its root element",
		Args:  cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			report, err := current.container.ValidateDocument.Execute(command.Context(), validation.ValidateDocumentInput{Path: arguments[0]})
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.ValidationReportMapper{}.ToResponse(report)); err != nil {
				return err
			}
			if !report.Passed() {
				return domainerrors.New(domainerrors.DocumentInvalid, fmt.Sprintf("%d blocking issues", report.BlockingCount()))
			}
			return nil
		},
	})
	root.AddCommand(specification)
}
