package cli

import (
	stderrors "errors"
	"io"
	"strings"

	asdd "github.com/gfrancodev/a-sdd"
	"github.com/gfrancodev/a-sdd/runtime/internal/composition"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/spf13/cobra"
)

// session carries what every command needs after the global flags are parsed.
type session struct {
	options   composition.Options
	json      bool
	printer   *Printer
	container *composition.Container
	groups    map[string]*cobra.Command
}

// Run executes the command line and returns the process exit code.
func Run(arguments []string, output io.Writer, errors io.Writer) int {
	current := &session{printer: &Printer{output: output, errors: errors, format: formatText}, groups: map[string]*cobra.Command{}}
	root := newRootCommand(current)
	root.SetArgs(arguments)
	root.SetOut(output)
	root.SetErr(errors)
	err := root.Execute()
	current.close()
	if err == nil {
		return 0
	}
	return current.printer.Fail(asDomainError(err))
}

func (s *session) close() {
	if s.container != nil {
		_ = s.container.Close()
	}
}

func newRootCommand(current *session) *cobra.Command {
	root := &cobra.Command{
		Use:           "asdd",
		Short:         "A-SDD runtime: deterministic governance for agentic software engineering",
		Version:       version(),
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRun: func(_ *cobra.Command, _ []string) {
			if current.json {
				current.printer.format = formatJSON
			}
			current.container = composition.NewContainer(current.options)
		},
	}
	root.PersistentFlags().StringVar(&current.options.PluginRoot, "plugin-root", "", "read the plugin sources from this directory instead of the embedded ones")
	root.PersistentFlags().StringVar(&current.options.ProjectRoot, "project", "", "project root, defaults to the closest ancestor with .sdd or .git")
	root.PersistentFlags().BoolVar(&current.json, "json", false, "write JSON instead of text")
	for _, register := range commandRegistrations {
		register(root, current)
	}
	return root
}

// commandRegistrations lists the functions that attach commands to the root. The kernel
// commands are listed here; every other bounded context appends its own entry from an
// init function in its own file, so contexts never edit this list.
var commandRegistrations = []func(root *cobra.Command, current *session){
	registerValidationCommands,
	registerGovernanceCommands,
	registerDemandCommands,
	registerTaskCommands,
	registerControlCommands,
}

func version() string {
	content, err := asdd.Assets.ReadFile("VERSION")
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(content))
}

func asDomainError(err error) error {
	var domainError *domainerrors.DomainError
	if stderrors.As(err, &domainError) {
		return err
	}
	return domainerrors.Wrap(domainerrors.ArgumentInvalid, err, err.Error())
}
