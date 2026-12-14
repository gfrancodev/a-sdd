package studio

import (
	"io/fs"
	"strings"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

// joinModules joins the modules of the interface into one script, in dependency order, after the
// lines of the prelude. Each module becomes a function scope that returns its exports, and an
// import becomes a read of the module it names. The report and the served interface both use it.
func joinModules(assets fs.FS, prelude []string) (string, error) {
	ordered, err := orderModules(assets)
	if err != nil {
		return "", err
	}
	parts := append([]string{}, prelude...)
	for _, module := range ordered {
		text, err := fs.ReadFile(assets, module)
		if err != nil {
			return "", domainerrors.Wrap(domainerrors.StudioExportFailed, err, module)
		}
		transformed, err := transformModule(module, string(text))
		if err != nil {
			return "", err
		}
		parts = append(parts, transformed)
	}
	return strings.Join(parts, "\n"), nil
}

// orderModules walks the static imports from the entry module and refuses a cycle.
func orderModules(assets fs.FS) ([]string, error) {
	ordered, state := []string{}, map[string]string{}
	var visit func(module string, trail []string) error
	visit = func(module string, trail []string) error {
		if state[module] == exportModuleDone {
			return nil
		}
		if state[module] == exportModuleState {
			return domainerrors.New(domainerrors.StudioExportFailed, "import cycle: "+strings.Join(append(trail, module), " -> "))
		}
		state[module] = exportModuleState
		text, err := fs.ReadFile(assets, module)
		if err != nil {
			return domainerrors.Wrap(domainerrors.StudioExportFailed, err, module)
		}
		for _, dependency := range moduleDependencies(module, string(text)) {
			if err := visit(dependency, append(trail, module)); err != nil {
				return err
			}
		}
		state[module] = exportModuleDone
		ordered = append(ordered, module)
		return nil
	}
	return ordered, visit(exportEntry, nil)
}
