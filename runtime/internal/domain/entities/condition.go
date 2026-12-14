package entities

// Verdict is the result of evaluating a condition.
type Verdict string

const (
	VerdictTrue    Verdict = "true"
	VerdictFalse   Verdict = "false"
	VerdictUnknown Verdict = "unknown"
)

// ConditionNode is one operator of a condition tree.
type ConditionNode struct {
	Operator string
	Field    string
	Value    string
	Values   string
	Pattern  string
	Ref      string
	Children []ConditionNode
}

// Condition is a named condition of the protocol.
type Condition struct {
	ID          string
	Evaluation  string
	Description string
	Root        *ConditionNode
}

// ConditionSet indexes conditions by identifier.
type ConditionSet struct {
	Conditions map[string]Condition
}

// Facts are the observed values conditions are evaluated against.
type Facts map[string]string

// Merge returns the facts extended with more facts, the later ones winning.
func (f Facts) Merge(others ...Facts) Facts {
	merged := Facts{}
	for key, value := range f {
		merged[key] = value
	}
	for _, other := range others {
		for key, value := range other {
			merged[key] = value
		}
	}
	return merged
}
