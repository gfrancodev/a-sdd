package policies

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// AdapterDeploymentPlan is what a deployment does to the directory and what it records.
type AdapterDeploymentPlan struct {
	Actions  []entities.AdapterAction
	Manifest entities.AdapterManifest
}

// AdapterDeploymentPlanner decides what a deployment creates, replaces, updates, removes
// and restores. It never touches a file the previous deployment did not record.
type AdapterDeploymentPlanner struct{}

// Plan compares the files to write with what the previous deployment recorded and with
// what exists in the directory. A file that exists and was not recorded is replaced after a
// backup. A recorded file that is no longer part of the package is removed, or restored
// from its backup.
func (p AdapterDeploymentPlanner) Plan(manifest entities.AdapterManifest, files []entities.AdapterFile, previous entities.AdapterManifest, existing map[string]bool) AdapterDeploymentPlan {
	ordered := append([]entities.AdapterFile{}, files...)
	sort.Slice(ordered, func(left int, right int) bool { return ordered[left].Path < ordered[right].Path })
	plan := AdapterDeploymentPlan{Manifest: manifest}
	kept := map[string]bool{}
	for _, file := range ordered {
		record, action := p.record(file, previous, existing)
		kept[file.Path] = true
		plan.Manifest.Files = append(plan.Manifest.Files, record)
		plan.Actions = append(plan.Actions, entities.AdapterAction{Path: file.Path, Action: action})
	}
	plan.Actions = append(plan.Actions, p.Removal(p.dropped(previous, kept))...)
	return plan
}

// Removal returns what removing a deployment does: every recorded file is removed, and the
// ones that replaced a file of the user are restored from the backup.
func (AdapterDeploymentPlanner) Removal(manifest entities.AdapterManifest) []entities.AdapterAction {
	actions := []entities.AdapterAction{}
	for _, file := range manifest.Files {
		actions = append(actions, entities.AdapterAction{Path: file.Path, Action: adapterRemovalAction[file.Replaced]})
	}
	return actions
}

// Checksum returns the SHA-256 of a content in hexadecimal.
func (AdapterDeploymentPlanner) Checksum(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

var adapterRemovalAction = map[bool]string{false: entities.AdapterActionRemove, true: entities.AdapterActionRestore}

func (p AdapterDeploymentPlanner) record(file entities.AdapterFile, previous entities.AdapterManifest, existing map[string]bool) (entities.AdapterDeployedFile, string) {
	record := entities.AdapterDeployedFile{Path: file.Path, Checksum: p.Checksum(file.Content), Executable: file.Executable}
	if owned, found := previous.File(file.Path); found {
		record.Replaced = owned.Replaced
		return record, entities.AdapterActionUpdate
	}
	if existing[file.Path] {
		record.Replaced = true
		return record, entities.AdapterActionReplace
	}
	return record, entities.AdapterActionCreate
}

func (AdapterDeploymentPlanner) dropped(previous entities.AdapterManifest, kept map[string]bool) entities.AdapterManifest {
	dropped := entities.AdapterManifest{}
	for _, file := range previous.Files {
		if !kept[file.Path] {
			dropped.Files = append(dropped.Files, file)
		}
	}
	return dropped
}
