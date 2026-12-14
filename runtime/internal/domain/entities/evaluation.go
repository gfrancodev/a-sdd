package entities

// Outcomes of an evaluation scenario.
const (
	EvalPassed  = "passed"
	EvalFailed  = "failed"
	EvalSkipped = "skipped"
)

// EvalField expects a value at a path of the JSON a step printed.
type EvalField struct {
	Path   string
	Equals string
}

// EvalExpectation is what a step must produce.
type EvalExpectation struct {
	ExitCode int
	Contains []string
	Excludes []string
	Fields   []EvalField
}

// EvalStep is one command, or one prompt handed to a harness, with its expectation.
type EvalStep struct {
	ID          string
	Command     []string
	Prompt      string
	Input       string
	Expectation EvalExpectation
}

// EvalScenario is one behavior the runtime or an agent must show on a fixture.
type EvalScenario struct {
	ID          string
	Principle   string
	Description string
	Fixture     string
	Steps       []EvalStep
}

// NeedsHarness reports whether a step of the scenario hands a prompt to an agent.
func (s EvalScenario) NeedsHarness() bool {
	for _, step := range s.Steps {
		if step.Prompt != "" {
			return true
		}
	}
	return false
}

// EvalDataset groups the scenarios of one concern.
type EvalDataset struct {
	ID          string
	Description string
	Scenarios   []EvalScenario
}

// EvalHarness tells how to hand a prompt to a harness without a person.
type EvalHarness struct {
	ID             string
	Description    string
	Command        []string
	ModelArguments []string
}

// EvalModel names a model a harness can run.
type EvalModel struct {
	ID      string
	Harness string
	Name    string
}

// EvalMatrix is the set of harnesses and models the scenarios can be played with.
type EvalMatrix struct {
	Harnesses []EvalHarness
	Models    []EvalModel
}

// EvalStepOutcome is what one step produced and why it failed, when it did.
type EvalStepOutcome struct {
	Step     string
	Passed   bool
	ExitCode int
	Reasons  []string
	Output   string
}

// EvalResult is the outcome of one scenario.
type EvalResult struct {
	Dataset   string
	Scenario  string
	Principle string
	Status    string
	Step      string
	Reasons   []string
	Output    string
	Steps     int
}

// EvalRegression is a scenario that passed in the baseline and does not pass now.
type EvalRegression struct {
	Dataset  string
	Scenario string
	Was      string
	Now      string
}

// EvalReport is the outcome of one evaluation run.
type EvalReport struct {
	Harness     string
	Model       string
	Results     []EvalResult
	Regressions []EvalRegression
}

// Count returns how many scenarios ended in a status.
func (r EvalReport) Count(status string) int {
	total := 0
	for _, result := range r.Results {
		if result.Status == status {
			total++
		}
	}
	return total
}

// Passed reports whether no scenario failed and nothing regressed.
func (r EvalReport) Passed() bool {
	return r.Count(EvalFailed) == 0 && len(r.Regressions) == 0
}
