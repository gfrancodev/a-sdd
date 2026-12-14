package discovery

import (
	"context"
	"strconv"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	initializeFirst    = "run asdd init"
	payloadFindings    = "findings"
	payloadFingerprint = "fingerprint"
)

// discoveryOpenings are the states a discovery of the project starts a new recognition from.
var discoveryOpenings = map[string]string{StateUninitialized: transitionBeginDiscovery, StateDrifted: transitionRediscover}

// DiscoverInput names the scope to recognize: machine, harness, project or all.
type DiscoverInput struct {
	Scope string
}

// DiscoverResult is what a discovery found and where it left the project.
type DiscoverResult struct {
	Recognition Recognition
	Project     bool
	State       string
	Transitions []services.TransitionOutcome
	Announced   bool
}

// Settled reports whether no gate refused a transition of the project.
func (r DiscoverResult) Settled() bool {
	for _, outcome := range r.Transitions {
		if !outcome.Moved {
			return false
		}
	}
	return true
}

// DiscoverUseCase runs the detectors of the selected scopes and records what they find.
// The machine and the harness can be recognized anywhere; the project needs its record.
type DiscoverUseCase struct {
	project    interfaces.ProjectRepository
	recognizer *Recognizer
	lifecycle  *ProjectLifecycle
	selector   policies.DiscoveryScopeSelector
}

// NewDiscoverUseCase creates the use case.
func NewDiscoverUseCase(project interfaces.ProjectRepository, recognizer *Recognizer, lifecycle *ProjectLifecycle) *DiscoverUseCase {
	return &DiscoverUseCase{project: project, recognizer: recognizer, lifecycle: lifecycle}
}

// Execute discovers the selected scopes.
func (u *DiscoverUseCase) Execute(ctx context.Context, input DiscoverInput) (DiscoverResult, error) {
	scopes, err := u.plan(ctx, input)
	if err != nil {
		return DiscoverResult{}, err
	}
	result, err := u.open(ctx, scopes)
	if err != nil {
		return DiscoverResult{}, err
	}
	result, err = u.recognize(ctx, scopes, result)
	if err != nil {
		return DiscoverResult{}, err
	}
	return u.settle(ctx, result)
}

func (u *DiscoverUseCase) plan(ctx context.Context, input DiscoverInput) ([]entities.DiscoveryScope, error) {
	scopes, err := u.selector.Select(input.Scope)
	if err != nil {
		return nil, err
	}
	if u.selector.Includes(scopes, entities.DiscoveryScopeProject) && !u.project.Initialized(ctx) {
		return nil, domainerrors.New(domainerrors.ProjectNotInitialized, initializeFirst)
	}
	return scopes, nil
}

func (u *DiscoverUseCase) open(ctx context.Context, scopes []entities.DiscoveryScope) (DiscoverResult, error) {
	result := DiscoverResult{Project: u.selector.Includes(scopes, entities.DiscoveryScopeProject), Transitions: []services.TransitionOutcome{}}
	if !result.Project {
		return result, nil
	}
	outcomes, err := u.lifecycle.Open(ctx, discoveryOpenings)
	result.Transitions = outcomes
	return result, err
}

func (u *DiscoverUseCase) recognize(ctx context.Context, scopes []entities.DiscoveryScope, result DiscoverResult) (DiscoverResult, error) {
	recognition, err := u.recognizer.Recognize(ctx, scopes)
	result.Recognition = recognition
	return result, err
}

func (u *DiscoverUseCase) settle(ctx context.Context, result DiscoverResult) (DiscoverResult, error) {
	if !result.Project {
		return result, nil
	}
	outcomes, err := u.lifecycle.Settle(ctx)
	if err != nil {
		return DiscoverResult{}, err
	}
	result.Transitions = append(result.Transitions, outcomes...)
	record, _ := result.Recognition.Record(entities.DiscoveryScopeProject)
	result.Announced, err = u.lifecycle.Announce(ctx, result.Transitions, map[string]string{payloadFindings: strconv.Itoa(len(record.Findings)), payloadFingerprint: record.Fingerprint})
	if err != nil {
		return DiscoverResult{}, err
	}
	result.State, err = u.lifecycle.Project(ctx)
	return result, err
}
