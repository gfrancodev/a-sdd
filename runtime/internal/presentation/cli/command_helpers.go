package cli

import (
	"strings"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/spf13/cobra"
)

const pairSeparator = "="

// pairs turns repeated key=value flags into a map.
func pairs(values []string) (map[string]string, error) {
	parsed := map[string]string{}
	for _, value := range values {
		key, content, found := strings.Cut(value, pairSeparator)
		if !found || key == "" {
			return nil, domainerrors.New(domainerrors.ArgumentInvalid, "expected key=value, got "+value)
		}
		parsed[key] = content
	}
	return parsed, nil
}

// group returns the command that holds the subcommands of a context, creating it under
// the root on first use. Several contexts can attach subcommands to the same group.
func (s *session) group(root *cobra.Command, use string, short string) *cobra.Command {
	if existing, created := s.groups[use]; created {
		return existing
	}
	created := &cobra.Command{Use: use, Short: short}
	s.groups[use] = created
	root.AddCommand(created)
	return created
}

// refusal returns the failure of a command whose result was printed but did not succeed.
func refusal(refused bool, identifier domainerrors.Identifier, detail string) error {
	if !refused {
		return nil
	}
	return domainerrors.New(identifier, detail)
}
