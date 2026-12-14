package adapter

import (
	"os"
	"path/filepath"
)

// projectMarkers are the entries that mark a project root, in the order the runtime uses.
var projectMarkers = []string{".sdd", ".git"}

// projectVariables are the variables the harnesses export with the project of the session.
var projectVariables = []string{"CLAUDE_PROJECT_DIR", "CURSOR_PROJECT_DIR", "GROK_WORKSPACE_ROOT"}

// EnvironmentProjectLocator finds the project of a harness event from the directory in
// the payload, then from the variables the harness exports.
type EnvironmentProjectLocator struct{}

// NewEnvironmentProjectLocator creates the locator.
func NewEnvironmentProjectLocator() EnvironmentProjectLocator { return EnvironmentProjectLocator{} }

// Locate returns the closest ancestor of the directory that holds a project marker, or
// the directory itself when no ancestor does. Empty when no directory is known.
func (l EnvironmentProjectLocator) Locate(directory string) string {
	start := l.start(directory)
	if start == "" {
		return ""
	}
	for current := start; ; current = filepath.Dir(current) {
		if marked(current) {
			return current
		}
		if filepath.Dir(current) == current {
			return start
		}
	}
}

func (EnvironmentProjectLocator) start(directory string) string {
	candidates := append([]string{directory}, harnessDirectories()...)
	for _, candidate := range candidates {
		if filepath.IsAbs(candidate) {
			return filepath.Clean(candidate)
		}
	}
	return ""
}

func harnessDirectories() []string {
	directories := make([]string, 0, len(projectVariables))
	for _, variable := range projectVariables {
		directories = append(directories, os.Getenv(variable))
	}
	return directories
}

func marked(directory string) bool {
	for _, marker := range projectMarkers {
		if _, err := os.Stat(filepath.Join(directory, marker)); err == nil {
			return true
		}
	}
	return false
}
