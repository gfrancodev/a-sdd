package resources

import (
	"os"
	"path/filepath"
)

const (
	projectDirectory        = ".sdd"
	gitDirectory            = ".git"
	homeDirectory           = ".a-sdd"
	homeEnvironment         = "ASDD_HOME"
	pluginRootEnvironment   = "ASDD_PLUGIN_ROOT"
	projectRootEnvironment  = "ASDD_PROJECT_ROOT"
	fallbackWorkingLocation = "."
)

// Locations resolves the directories the runtime works with.
type Locations struct{}

// PluginRoot returns the explicit plugin root, or empty when the embedded sources must be used.
func (Locations) PluginRoot(flag string) string {
	root := firstNonEmpty(flag, os.Getenv(pluginRootEnvironment))
	if root == "" {
		return ""
	}
	return absolute(root)
}

// ProjectRoot returns the project root: the explicit one, or the closest ancestor of the
// working directory that holds a .sdd or .git entry, or the working directory itself.
func (Locations) ProjectRoot(flag string) string {
	start := firstNonEmpty(flag, os.Getenv(projectRootEnvironment))
	if start != "" {
		return absolute(start)
	}
	working, err := os.Getwd()
	if err != nil {
		return absolute(fallbackWorkingLocation)
	}
	for current := working; ; current = filepath.Dir(current) {
		if exists(filepath.Join(current, projectDirectory)) || exists(filepath.Join(current, gitDirectory)) {
			return current
		}
		if filepath.Dir(current) == current {
			return working
		}
	}
}

// ProjectState returns the .sdd directory of a project root.
func (Locations) ProjectState(projectRoot string) string {
	return filepath.Join(projectRoot, projectDirectory)
}

// Home returns the machine level directory of the runtime.
func (Locations) Home() string {
	if configured := os.Getenv(homeEnvironment); configured != "" {
		return absolute(configured)
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return absolute(homeDirectory)
	}
	return filepath.Join(userHome, homeDirectory)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func absolute(path string) string {
	resolved, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return resolved
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
