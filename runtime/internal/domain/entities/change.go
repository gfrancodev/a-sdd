package entities

// ChangeRecord is one request to change an approved specification or its plan.
type ChangeRecord struct {
	ID          string
	Type        string
	Status      string
	Authority   string
	CreatedAt   string
	Description string
	Impact      string
	Resolution  string
}

// ChangeRegister is the change control register of a demand.
type ChangeRegister struct {
	Demand  string
	Changes []ChangeRecord
}

// Change returns a change request by identifier.
func (r ChangeRegister) Change(id string) (ChangeRecord, bool) {
	for _, change := range r.Changes {
		if change.ID == id {
			return change, true
		}
	}
	return ChangeRecord{}, false
}

// Replace returns the register with one change request replaced by its new version.
func (r ChangeRegister) Replace(updated ChangeRecord) ChangeRegister {
	changes := []ChangeRecord{}
	for _, change := range r.Changes {
		if change.ID == updated.ID {
			change = updated
		}
		changes = append(changes, change)
	}
	r.Changes = changes
	return r
}

// ChangeProposal is what an agent states when it requests a change.
type ChangeProposal struct {
	Type         string
	Description  string
	Reason       string
	Impact       string
	Requirements []string
	Tasks        []string
}
