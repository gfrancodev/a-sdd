package discovery

import "os"

// ProcessEnvironment implements the environment port over the variables of the process.
// It answers presence only, so the value of a variable never reaches a finding.
type ProcessEnvironment struct{}

// Defined reports whether the variable exists and is not empty.
func (ProcessEnvironment) Defined(name string) bool {
	return os.Getenv(name) != ""
}
