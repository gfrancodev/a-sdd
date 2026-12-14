package policies

import (
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	DebtOpen     = "open"
	DebtAccepted = "accepted"
	DebtResolved = "resolved"

	DebtPreexisting = "preexisting"
	DebtIntroduced  = "introduced"

	debtSeverities = "critical high medium low informational"
	debtOrigins    = "preexisting introduced"
	debtStatuses   = "open accepted resolved"
)

// DebtRules holds the rules of the technical debt register: what an entry must state and
// who may accept living with a debt.
type DebtRules struct{}

// Check refuses an entry without a reason, with an unknown risk, origin or decision, and an
// acceptance that does not come from the owner.
func (DebtRules) Check(item entities.DebtItem, authority string) error {
	if strings.TrimSpace(item.Description) == "" {
		return domainerrors.New(domainerrors.ArgumentInvalid, "a debt needs a description of the shortcoming and why it stays")
	}
	checks := []struct {
		value   string
		allowed string
		name    string
	}{
		{value: item.Severity, allowed: debtSeverities, name: "severity"},
		{value: item.Origin, allowed: debtOrigins, name: "origin"},
		{value: item.Status, allowed: debtStatuses, name: "decision"},
	}
	for _, check := range checks {
		if !specificationContains(strings.Fields(check.allowed), check.value) {
			return domainerrors.New(domainerrors.ArgumentInvalid, check.name+" is one of: "+check.allowed)
		}
	}
	if item.Status == DebtAccepted && authority != ChangeAuthorityOwner {
		return domainerrors.New(domainerrors.AuthorityRequired, "only the owner accepts living with a debt; ask the owner and record it with --authority user")
	}
	return nil
}
