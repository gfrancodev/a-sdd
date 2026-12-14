package entities

// DebtItem is one known shortcoming of the project.
type DebtItem struct {
	ID          string
	Severity    string
	Origin      string
	Demand      string
	Status      string
	Description string
	Locations   []string
	Remediation string
}

// DebtRegister is the technical debt register kept with a demand.
type DebtRegister struct {
	Demand string
	Items  []DebtItem
}
