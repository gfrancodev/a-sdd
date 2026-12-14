package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"path"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	// DeploymentStateDirectory holds, inside the directory of a deployment, the manifest
	// of what was written and the backups of what was replaced.
	DeploymentStateDirectory = ".asdd-install"

	manifestFile        = "manifest.json"
	backupDirectory     = "backup"
	locationPlaceholder = "{location}"
	jsonIndent          = "  "
)

// deploymentRequest is one package to write under a base directory.
type deploymentRequest struct {
	Manifest     entities.AdapterManifest
	Base         string
	Prefix       string
	Files        []entities.AdapterFile
	DryRun       bool
	Instructions []string
}

type applier func(ctx context.Context, base string, harness string, file entities.AdapterFile) error

// PackageDeployer writes a package under a directory and removes it again. It records
// every file it writes, keeps a backup of every file it replaces, and removes only what
// it recorded.
type PackageDeployer struct {
	store    interfaces.AdapterDeploymentStore
	planner  policies.AdapterDeploymentPlanner
	appliers map[string]applier
}

// NewPackageDeployer creates the deployer.
func NewPackageDeployer(store interfaces.AdapterDeploymentStore) *PackageDeployer {
	deployer := &PackageDeployer{store: store}
	deployer.appliers = map[string]applier{
		entities.AdapterActionCreate:  deployer.write,
		entities.AdapterActionUpdate:  deployer.write,
		entities.AdapterActionReplace: deployer.replace,
		entities.AdapterActionRemove:  deployer.remove,
		entities.AdapterActionRestore: deployer.restore,
	}
	return deployer
}

// Deploy writes the files of the request and the manifest of what was written.
func (d *PackageDeployer) Deploy(ctx context.Context, request deploymentRequest) (entities.AdapterDeployment, error) {
	files := prefixed(request.Files, request.Prefix)
	previous, _, err := d.manifest(ctx, request.Base, request.Manifest.Harness)
	if err != nil {
		return entities.AdapterDeployment{}, err
	}
	existing, err := d.existing(ctx, request.Base, files)
	if err != nil {
		return entities.AdapterDeployment{}, err
	}
	plan := d.planner.Plan(request.Manifest, files, previous, existing)
	deployment := entities.AdapterDeployment{
		Harness: request.Manifest.Harness, Scope: request.Manifest.Scope, Directory: request.Base, Location: path.Join(request.Base, request.Prefix),
		DryRun: request.DryRun, Actions: plan.Actions, Instructions: located(request.Instructions, path.Join(request.Base, request.Prefix)),
	}
	if request.DryRun {
		return deployment, nil
	}
	if err := d.apply(ctx, request.Base, request.Manifest.Harness, plan.Actions, files); err != nil {
		return entities.AdapterDeployment{}, err
	}
	return deployment, d.record(ctx, request.Base, plan.Manifest)
}

// Remove deletes what the manifest of the harness lists and restores the backups.
func (d *PackageDeployer) Remove(ctx context.Context, base string, harness string) (entities.AdapterDeployment, error) {
	manifest, found, err := d.manifest(ctx, base, harness)
	if err != nil {
		return entities.AdapterDeployment{}, err
	}
	if !found {
		return entities.AdapterDeployment{}, domainerrors.New(domainerrors.InstallManifestMissing, harness+" in "+base)
	}
	actions := d.planner.Removal(manifest)
	if err := d.apply(ctx, base, harness, actions, nil); err != nil {
		return entities.AdapterDeployment{}, err
	}
	if err := d.store.Remove(ctx, base, manifestPath(harness)); err != nil {
		return entities.AdapterDeployment{}, err
	}
	return entities.AdapterDeployment{Harness: harness, Scope: manifest.Scope, Directory: base, Location: base, Actions: actions}, nil
}

func (d *PackageDeployer) apply(ctx context.Context, base string, harness string, actions []entities.AdapterAction, files []entities.AdapterFile) error {
	contents := map[string]entities.AdapterFile{}
	for _, file := range files {
		contents[file.Path] = file
	}
	for _, action := range actions {
		file, known := contents[action.Path]
		if !known {
			file = entities.AdapterFile{Path: action.Path}
		}
		if err := d.appliers[action.Action](ctx, base, harness, file); err != nil {
			return err
		}
	}
	return nil
}

func (d *PackageDeployer) write(ctx context.Context, base string, _ string, file entities.AdapterFile) error {
	return d.store.Write(ctx, base, file)
}

// replace keeps the file of the user as a backup before it writes the file of the package.
func (d *PackageDeployer) replace(ctx context.Context, base string, harness string, file entities.AdapterFile) error {
	original, _, err := d.store.Read(ctx, base, file.Path)
	if err != nil {
		return err
	}
	original.Path = backupPath(harness, file.Path)
	if err := d.store.Write(ctx, base, original); err != nil {
		return err
	}
	return d.store.Write(ctx, base, file)
}

func (d *PackageDeployer) remove(ctx context.Context, base string, _ string, file entities.AdapterFile) error {
	return d.store.Remove(ctx, base, file.Path)
}

// restore puts the file of the user back and drops the backup.
func (d *PackageDeployer) restore(ctx context.Context, base string, harness string, file entities.AdapterFile) error {
	original, found, err := d.store.Read(ctx, base, backupPath(harness, file.Path))
	if err != nil {
		return err
	}
	if !found {
		return d.store.Remove(ctx, base, file.Path)
	}
	original.Path = file.Path
	if err := d.store.Write(ctx, base, original); err != nil {
		return err
	}
	return d.store.Remove(ctx, base, backupPath(harness, file.Path))
}

func (d *PackageDeployer) existing(ctx context.Context, base string, files []entities.AdapterFile) (map[string]bool, error) {
	existing := map[string]bool{}
	for _, file := range files {
		_, found, err := d.store.Read(ctx, base, file.Path)
		if err != nil {
			return nil, err
		}
		existing[file.Path] = found
	}
	return existing, nil
}

// Installed returns the manifest of a harness installed in a directory, when there is one.
func (d *PackageDeployer) Installed(ctx context.Context, base string, harness string) (entities.AdapterManifest, bool, error) {
	return d.manifest(ctx, base, harness)
}

func (d *PackageDeployer) manifest(ctx context.Context, base string, harness string) (entities.AdapterManifest, bool, error) {
	stored, found, err := d.store.Read(ctx, base, manifestPath(harness))
	if err != nil || !found {
		return entities.AdapterManifest{}, false, err
	}
	manifest := entities.AdapterManifest{}
	if err := json.Unmarshal(stored.Content, &manifest); err != nil {
		return entities.AdapterManifest{}, false, domainerrors.Wrap(domainerrors.InstallFailed, err, "the manifest of "+harness+" in "+base+" is not readable")
	}
	return manifest, true, nil
}

func (d *PackageDeployer) record(ctx context.Context, base string, manifest entities.AdapterManifest) error {
	buffer := &bytes.Buffer{}
	encoder := json.NewEncoder(buffer)
	encoder.SetIndent("", jsonIndent)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(manifest); err != nil {
		return domainerrors.Wrap(domainerrors.InstallFailed, err, manifest.Harness)
	}
	return d.store.Write(ctx, base, entities.AdapterFile{Path: manifestPath(manifest.Harness), Content: buffer.Bytes()})
}

func manifestPath(harness string) string {
	return path.Join(DeploymentStateDirectory, harness, manifestFile)
}

func backupPath(harness string, file string) string {
	return path.Join(DeploymentStateDirectory, harness, backupDirectory, file)
}

func prefixed(files []entities.AdapterFile, prefix string) []entities.AdapterFile {
	placed := make([]entities.AdapterFile, 0, len(files))
	for _, file := range files {
		file.Path = path.Join(prefix, file.Path)
		placed = append(placed, file)
	}
	return placed
}

func located(instructions []string, location string) []string {
	texts := make([]string, 0, len(instructions))
	for _, instruction := range instructions {
		texts = append(texts, strings.ReplaceAll(instruction, locationPlaceholder, location))
	}
	return texts
}
