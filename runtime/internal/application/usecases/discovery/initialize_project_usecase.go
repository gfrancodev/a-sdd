package discovery

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	// DefaultProfile is the profile of a project initialized without one: the one with the
	// least reach, where the agent commits locally and never pushes.
	DefaultProfile = "personal"

	projectRecordFile   = "project.xml"
	ignoreFile          = ".gitignore"
	ignoreContent       = "state/\nlocal/\n"
	defaultBranchPrefix = "git.default-branch."
	providerPrefix      = "git.provider."
)

// initializationOpenings are the states initialization starts the first recognition from.
var initializationOpenings = map[string]string{StateUninitialized: transitionBeginDiscovery}

// initializationContinues are the states in which initialization still has work to do.
var initializationContinues = map[string]bool{StateDiscovering: true, StateConfiguring: true}

// InitializeProjectInput names the project and the profile its governance starts from.
type InitializeProjectInput struct {
	Profile string
	Name    string
}

// InitializeProjectResult is what initialization created and where it left the project.
type InitializeProjectResult struct {
	Record      entities.ProjectRecord
	Created     bool
	Written     []string
	Recognized  bool
	Recognition Recognition
	State       string
	Transitions []services.TransitionOutcome
}

// Ready reports whether the project accepts demands.
func (r InitializeProjectResult) Ready() bool {
	return r.State == StateReady
}

// InitializeProjectUseCase makes a project adopt A-SDD: it creates the state directory,
// recognizes machine, harness and project, compiles governance and moves the project to
// ready when its gates pass. It writes only under the state directory, never replaces a
// file that exists and can run again at any point.
type InitializeProjectUseCase struct {
	protocol    interfaces.ProtocolRepository
	project     interfaces.ProjectRepository
	state       interfaces.WorkspaceStore
	revisions   interfaces.RevisionProvider
	recognizer  *Recognizer
	lifecycle   *ProjectLifecycle
	clock       interfaces.Clock
	projectRoot string
	factory     factories.DiscoveryFactory
}

// NewInitializeProjectUseCase creates the use case. The state store is the directory of the
// project the runtime owns.
func NewInitializeProjectUseCase(protocol interfaces.ProtocolRepository, project interfaces.ProjectRepository, state interfaces.WorkspaceStore, revisions interfaces.RevisionProvider, recognizer *Recognizer, lifecycle *ProjectLifecycle, clock interfaces.Clock, projectRoot string) *InitializeProjectUseCase {
	return &InitializeProjectUseCase{protocol: protocol, project: project, state: state, revisions: revisions, recognizer: recognizer, lifecycle: lifecycle, clock: clock, projectRoot: projectRoot}
}

// Execute initializes the project.
func (u *InitializeProjectUseCase) Execute(ctx context.Context, input InitializeProjectInput) (InitializeProjectResult, error) {
	result, err := u.establish(ctx, input)
	if err != nil {
		return InitializeProjectResult{}, err
	}
	result, err = u.open(ctx, result)
	if err != nil {
		return InitializeProjectResult{}, err
	}
	result, err = u.recognize(ctx, result)
	if err != nil {
		return InitializeProjectResult{}, err
	}
	result, err = u.settle(ctx, result)
	if err != nil {
		return InitializeProjectResult{}, err
	}
	return u.conclude(ctx, result)
}

func (u *InitializeProjectUseCase) establish(ctx context.Context, input InitializeProjectInput) (InitializeProjectResult, error) {
	result := InitializeProjectResult{Written: []string{}, Transitions: []services.TransitionOutcome{}}
	if u.project.Initialized(ctx) {
		record, err := u.project.Record(ctx)
		if err == nil && input.Profile != "" && input.Profile != record.Profile {
			err = domainerrors.New(domainerrors.ArgumentInvalid, "the project already uses the profile "+record.Profile+"; its record is never replaced")
		}
		result.Record = record
		return u.ignore(ctx, result, err)
	}
	profile := input.Profile
	if profile == "" {
		profile = DefaultProfile
	}
	if _, err := u.protocol.Profile(ctx, profile); err != nil {
		return InitializeProjectResult{}, domainerrors.New(domainerrors.DiscoveryProfileUnknown, profile)
	}
	name := input.Name
	if strings.TrimSpace(name) == "" {
		name = filepath.Base(u.projectRoot)
	}
	result.Record, result.Created = u.factory.NewProject(name, profile, u.revisions.Repository(ctx), u.clock.Now().Format(services.TimeFormat)), true
	result.Written = append(result.Written, projectRecordFile)
	return u.ignore(ctx, result, u.project.SaveRecord(ctx, result.Record))
}

// ignore writes the ignore file of the state directory when it does not exist.
func (u *InitializeProjectUseCase) ignore(ctx context.Context, result InitializeProjectResult, err error) (InitializeProjectResult, error) {
	if err != nil || u.state.Exists(ctx, ignoreFile) {
		return result, err
	}
	result.Written = append(result.Written, ignoreFile)
	return result, u.state.Write(ctx, ignoreFile, []byte(ignoreContent))
}

func (u *InitializeProjectUseCase) open(ctx context.Context, result InitializeProjectResult) (InitializeProjectResult, error) {
	outcomes, err := u.lifecycle.Open(ctx, initializationOpenings)
	if err != nil {
		return InitializeProjectResult{}, err
	}
	result.Transitions = outcomes
	result.State, err = u.lifecycle.State(ctx)
	return result, err
}

func (u *InitializeProjectUseCase) recognize(ctx context.Context, result InitializeProjectResult) (InitializeProjectResult, error) {
	if !initializationContinues[result.State] {
		return result, nil
	}
	recognition, err := u.recognizer.Recognize(ctx, entities.DiscoveryScopes)
	result.Recognition, result.Recognized = recognition, true
	return result, err
}

func (u *InitializeProjectUseCase) settle(ctx context.Context, result InitializeProjectResult) (InitializeProjectResult, error) {
	if !result.Recognized {
		return result, nil
	}
	outcomes, err := u.lifecycle.Settle(ctx)
	if err != nil {
		return InitializeProjectResult{}, err
	}
	result.Transitions = append(result.Transitions, outcomes...)
	record, _ := result.Recognition.Record(entities.DiscoveryScopeProject)
	_, err = u.lifecycle.Announce(ctx, result.Transitions, map[string]string{payloadFindings: strconv.Itoa(len(record.Findings)), payloadFingerprint: record.Fingerprint})
	return result, err
}

// conclude writes into the record what this run learned. A record that existed before the
// run only receives the state; a record this run created also receives the default branch
// and the provider that were detected.
func (u *InitializeProjectUseCase) conclude(ctx context.Context, result InitializeProjectResult) (InitializeProjectResult, error) {
	state, err := u.lifecycle.State(ctx)
	if err != nil {
		return InitializeProjectResult{}, err
	}
	result.State, result.Record.State = state, state
	if !result.Created {
		_, err := u.lifecycle.Project(ctx)
		return result, err
	}
	record, _ := result.Recognition.Record(entities.DiscoveryScopeProject)
	result.Record.DefaultBranch, result.Record.Provider = u.detected(record, defaultBranchPrefix), u.detected(record, providerPrefix)
	return result, u.project.SaveRecord(ctx, result.Record)
}

// detected returns the value of an aspect that exactly one finding states as detected.
func (u *InitializeProjectUseCase) detected(record entities.DiscoveryRecord, prefix string) string {
	values := []string{}
	for _, finding := range record.Findings {
		if strings.HasPrefix(finding.ID, prefix) && finding.Status == entities.DiscoveryStatusDetected {
			values = append(values, strings.TrimPrefix(finding.ID, prefix))
		}
	}
	if len(values) != 1 {
		return ""
	}
	return values[0]
}
