package factories

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	debtPrefix           = "DEBT-"
	debtIdentifierFormat = "DEBT-%03d"
)

// DebtFactory builds the entries of a technical debt register.
type DebtFactory struct{}

// Record builds a debt entry with the next identifier of the register.
func (DebtFactory) Record(register entities.DebtRegister, item entities.DebtItem) entities.DebtItem {
	highest := 0
	for _, existing := range register.Items {
		number, err := strconv.Atoi(strings.TrimPrefix(existing.ID, debtPrefix))
		if err == nil && number > highest {
			highest = number
		}
	}
	item.ID, item.Demand = fmt.Sprintf(debtIdentifierFormat, highest+1), register.Demand
	item.Description, item.Remediation = strings.TrimSpace(item.Description), strings.TrimSpace(item.Remediation)
	return item
}
