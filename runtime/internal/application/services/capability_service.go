package services

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	providerCommand        = "command"
	providerBuiltin        = "builtin"
	defaultProviderTimeout = 15 * time.Minute
	cognitiveSummary       = "performed by an agent; the result must be attested"
	TimeFormat             = time.RFC3339
)

// CapabilityService resolves capabilities to providers and performs them.
type CapabilityService struct {
	protocol    interfaces.ProtocolRepository
	project     interfaces.ProjectRepository
	runner      interfaces.ProcessRunner
	clock       interfaces.Clock
	builtins    map[string]interfaces.Builtin
	projectRoot string
}

// NewCapabilityService creates the service. Builtins are indexed by the reference of their provider.
func NewCapabilityService(protocol interfaces.ProtocolRepository, project interfaces.ProjectRepository, runner interfaces.ProcessRunner, clock interfaces.Clock, builtins map[string]interfaces.Builtin, projectRoot string) *CapabilityService {
	return &CapabilityService{protocol: protocol, project: project, runner: runner, clock: clock, builtins: builtins, projectRoot: projectRoot}
}

// Catalog returns every capability, with the providers of the plugin and of the project merged.
func (s *CapabilityService) Catalog(ctx context.Context) ([]entities.Capability, error) {
	declared, err := s.protocol.Capabilities(ctx)
	if err != nil {
		return nil, err
	}
	resolved, err := s.project.Capabilities(ctx)
	if err != nil {
		return nil, err
	}
	merged := map[string]entities.Capability{}
	for _, capability := range append(declared, resolved...) {
		existing, known := merged[capability.ID]
		if !known {
			merged[capability.ID] = capability
			continue
		}
		existing.Providers = append(existing.Providers, capability.Providers...)
		merged[capability.ID] = existing
	}
	catalog := []entities.Capability{}
	for _, capability := range merged {
		catalog = append(catalog, capability)
	}
	sort.Slice(catalog, func(left int, right int) bool { return catalog[left].ID < catalog[right].ID })
	return catalog, nil
}

// Resolve returns a capability and its best provider.
func (s *CapabilityService) Resolve(ctx context.Context, id string) (entities.Capability, entities.Provider, bool, error) {
	catalog, err := s.Catalog(ctx)
	if err != nil {
		return entities.Capability{}, entities.Provider{}, false, err
	}
	for _, capability := range catalog {
		if capability.ID != id {
			continue
		}
		provider, resolved := capability.Best()
		return capability, provider, resolved, nil
	}
	return entities.Capability{}, entities.Provider{}, false, domainerrors.New(domainerrors.CapabilityUnknown, id)
}

// Run performs a capability with its best provider.
func (s *CapabilityService) Run(ctx context.Context, id string, input interfaces.BuiltinInput) (entities.CapabilityRun, error) {
	_, provider, resolved, err := s.Resolve(ctx, id)
	if err != nil {
		return entities.CapabilityRun{}, err
	}
	run := entities.CapabilityRun{Capability: id, Provider: provider, Resolved: resolved, Status: entities.OutcomeNotVerified, StartedAt: s.clock.Now().Format(TimeFormat)}
	if !resolved {
		run.Summary = "no provider performs " + id + " in this project"
		return run, nil
	}
	strategies := map[string]func(context.Context, entities.CapabilityRun, interfaces.BuiltinInput) (entities.CapabilityRun, error){
		providerCommand: s.runCommand,
		providerBuiltin: s.runBuiltin,
	}
	strategy, automatic := strategies[provider.Type]
	if !automatic {
		run.Summary = cognitiveSummary
		return run, nil
	}
	return strategy(ctx, run, input)
}

func (s *CapabilityService) runCommand(ctx context.Context, run entities.CapabilityRun, _ interfaces.BuiltinInput) (entities.CapabilityRun, error) {
	timeout := defaultProviderTimeout
	if run.Provider.TimeoutSeconds > 0 {
		timeout = time.Duration(run.Provider.TimeoutSeconds) * time.Second
	}
	result, err := s.runner.Run(ctx, interfaces.ProcessRequest{Command: run.Provider.Command, Directory: filepath.Join(s.projectRoot, filepath.FromSlash(run.Provider.WorkingDirectory)), Timeout: timeout})
	run.ExitCode = result.ExitCode
	run.Output = string(result.Output)
	run.DurationMS = result.Duration.Milliseconds()
	run.Status = entities.OutcomeFailed
	if err != nil {
		run.Resolved = false
		run.Status = entities.OutcomeNotVerified
		run.Summary = "the command could not be started: " + run.Provider.Command[0]
		return run, nil
	}
	if result.TimedOut {
		run.Summary = fmt.Sprintf("timed out after %s", timeout)
		return run, nil
	}
	run.Summary = fmt.Sprintf("exit code %d", result.ExitCode)
	if result.ExitCode == 0 {
		run.Status = entities.OutcomePassed
	}
	return run, nil
}

func (s *CapabilityService) runBuiltin(ctx context.Context, run entities.CapabilityRun, input interfaces.BuiltinInput) (entities.CapabilityRun, error) {
	builtin, known := s.builtins[run.Provider.Reference]
	if !known {
		run.Resolved = false
		run.Summary = "the builtin " + run.Provider.Reference + " is not available in this build"
		return run, nil
	}
	started := s.clock.Now()
	result, err := builtin(ctx, input)
	if err != nil {
		return run, err
	}
	run.DurationMS = s.clock.Now().Sub(started).Milliseconds()
	run.Status = result.Status
	run.Summary = result.Summary
	run.Output = result.Output
	if run.Status == entities.OutcomeFailed {
		run.ExitCode = 1
	}
	return run, nil
}
