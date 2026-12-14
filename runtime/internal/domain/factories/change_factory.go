package factories

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	changePrefix           = "CHG-"
	changeIdentifierFormat = "CHG-%03d"
	changeReasonLabel      = " Reason: "
	changeRequirementLabel = " Requirements affected: "
	changeTaskLabel        = " Tasks affected: "
	changeListSeparator    = " "
	changeSentenceEnd      = "."
)

// ChangeFactory builds change requests for the change control register of a demand.
type ChangeFactory struct{}

// Propose builds a proposed change request with the next identifier of the register. The
// description carries the reason and the impact names the requirements and tasks affected.
func (f ChangeFactory) Propose(register entities.ChangeRegister, proposal entities.ChangeProposal, authority string, at string) entities.ChangeRecord {
	return entities.ChangeRecord{
		ID: f.identifier(register), Type: proposal.Type, Status: policies.ChangeProposed, Authority: authority, CreatedAt: at,
		Description: f.sentence(proposal.Description) + changeReasonLabel + f.sentence(proposal.Reason),
		Impact:      strings.TrimSpace(f.sentence(proposal.Impact) + f.listed(changeRequirementLabel, proposal.Requirements) + f.listed(changeTaskLabel, proposal.Tasks)),
	}
}

func (ChangeFactory) identifier(register entities.ChangeRegister) string {
	highest := 0
	for _, change := range register.Changes {
		number, err := strconv.Atoi(strings.TrimPrefix(change.ID, changePrefix))
		if err == nil && number > highest {
			highest = number
		}
	}
	return fmt.Sprintf(changeIdentifierFormat, highest+1)
}

func (ChangeFactory) sentence(text string) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" || strings.HasSuffix(trimmed, changeSentenceEnd) {
		return trimmed
	}
	return trimmed + changeSentenceEnd
}

func (ChangeFactory) listed(label string, references []string) string {
	if len(references) == 0 {
		return ""
	}
	return label + strings.Join(references, changeListSeparator) + changeSentenceEnd
}
