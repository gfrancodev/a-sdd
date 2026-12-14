package workspace

import (
	"context"
	"path/filepath"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	huskyDirectory          = ".husky"
	huskyGeneratedDirectory = "_"
)

// hookManagerSignatures are the files that reveal a hook manager in the project root.
var hookManagerSignatures = []struct {
	manager string
	paths   []string
}{
	{policies.HookManagerHusky, []string{huskyDirectory}},
	{policies.HookManagerLefthook, []string{"lefthook.yml", "lefthook.yaml", ".lefthook.yml", ".lefthook.yaml"}},
	{policies.HookManagerPreCommit, []string{".pre-commit-config.yaml"}},
}

// SynchronizeHooksInput asks to install or reconcile the Git hooks that call the runtime.
// A dry run plans and writes nothing. Chain is the consent to edit hooks that are files of
// the project.
type SynchronizeHooksInput struct {
	DryRun bool
	Chain  bool
}

// HookSynchronization is what hook synchronization found and did.
type HookSynchronization struct {
	Directory     string
	Configured    string
	Scope         string
	Managers      []string
	DryRun        bool
	Installations []entities.HookInstallation
}

// hookSurvey is where the hooks live and who else manages them.
type hookSurvey struct {
	location  entities.HooksLocation
	directory string
	external  bool
	versioned bool
	husky     bool
	managers  []string
}

// SynchronizeHooksUseCase installs the pre-commit, commit-msg and pre-push hooks of Git so
// that they call asdd hook run. It detects husky, lefthook, pre-commit and core.hooksPath,
// never replaces a hook it did not write, chains into one when it may, and reports each hook.
type SynchronizeHooksUseCase struct {
	reader    interfaces.WorkingCopyReader
	files     interfaces.HookFiles
	inspector interfaces.LocalResourceInspector
	locator   *Locator
	rules     policies.WorkspaceHookRules
}

// NewSynchronizeHooksUseCase creates the use case.
func NewSynchronizeHooksUseCase(reader interfaces.WorkingCopyReader, files interfaces.HookFiles, inspector interfaces.LocalResourceInspector, locator *Locator) *SynchronizeHooksUseCase {
	return &SynchronizeHooksUseCase{reader: reader, files: files, inspector: inspector, locator: locator}
}

// Execute synchronizes the hooks.
func (u *SynchronizeHooksUseCase) Execute(ctx context.Context, input SynchronizeHooksInput) (HookSynchronization, error) {
	survey, err := u.survey(ctx)
	if err != nil {
		return HookSynchronization{}, err
	}
	synchronization, err := u.plan(ctx, survey, input)
	if err != nil {
		return synchronization, err
	}
	return u.apply(ctx, synchronization)
}

// survey locates the hooks directory and the hook managers of the project.
func (u *SynchronizeHooksUseCase) survey(ctx context.Context) (hookSurvey, error) {
	if !u.reader.Repository(ctx) {
		return hookSurvey{}, domainerrors.New(domainerrors.NotARepository, "Git hooks need a Git repository")
	}
	location, err := u.reader.HooksLocation(ctx)
	if err != nil {
		return hookSurvey{}, err
	}
	survey := hookSurvey{location: location, directory: location.Directory}
	if filepath.Base(location.Directory) == huskyGeneratedDirectory && filepath.Base(filepath.Dir(location.Directory)) == huskyDirectory {
		survey.directory, survey.husky = filepath.Dir(location.Directory), true
	}
	insideRepository := u.locator.Inside(survey.directory, location.CommonDirectory)
	survey.external = !insideRepository && !u.locator.Inside(survey.directory, u.locator.Root())
	survey.versioned = !insideRepository && !survey.external
	survey.managers = u.managers(location)
	return survey, nil
}

func (u *SynchronizeHooksUseCase) managers(location entities.HooksLocation) []string {
	found := []string{}
	if location.Configured != "" {
		found = append(found, policies.HookManagerHooksPath)
	}
	for _, signature := range hookManagerSignatures {
		for _, path := range signature.paths {
			if u.inspector.PathExists(filepath.Join(u.locator.Root(), path)) {
				found = append(found, signature.manager)
				break
			}
		}
	}
	return found
}

// plan decides, for every hook the runtime installs, what synchronization does with it.
func (u *SynchronizeHooksUseCase) plan(ctx context.Context, survey hookSurvey, input SynchronizeHooksInput) (HookSynchronization, error) {
	synchronization := HookSynchronization{
		Directory: survey.directory, Configured: survey.location.Configured, Scope: survey.location.Scope, Managers: survey.managers, DryRun: input.DryRun,
	}
	runtime := u.files.Runtime()
	for _, binding := range u.rules.Bindings() {
		slot := entities.HookSlot{
			Hook: binding.Hook, Event: binding.Event, Path: filepath.Join(survey.directory, binding.Hook), Line: u.rules.Line(binding),
			External: survey.external, Versioned: survey.versioned, ChainAsked: input.Chain,
		}
		content, exists, err := u.files.Read(ctx, slot.Path)
		if err != nil {
			return synchronization, err
		}
		slot.Exists, slot.Content, slot.Manager = exists, content, u.rules.Manager(content)
		if !exists && survey.husky {
			slot.Manager = policies.HookManagerHusky
		}
		installation := u.rules.Plan(slot, u.rules.Script(binding, runtime, u.locator.Root()), u.rules.Block(binding, runtime, u.locator.Root()))
		synchronization.Installations = append(synchronization.Installations, installation)
	}
	return synchronization, nil
}

// apply writes the hooks the plan changes, unless it is a dry run.
func (u *SynchronizeHooksUseCase) apply(ctx context.Context, synchronization HookSynchronization) (HookSynchronization, error) {
	if synchronization.DryRun {
		return synchronization, nil
	}
	for _, installation := range synchronization.Installations {
		if !installation.Write {
			continue
		}
		if err := u.files.Write(ctx, installation.Path, installation.Content); err != nil {
			return synchronization, err
		}
	}
	return synchronization, nil
}
