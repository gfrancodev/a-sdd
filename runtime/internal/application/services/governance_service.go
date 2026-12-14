package services

import (
	"context"
	"sync"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// GovernanceService compiles the effective governance of a project or of a demand.
type GovernanceService struct {
	protocol interfaces.ProtocolRepository
	project  interfaces.ProjectRepository
	compiler policies.GovernanceCompiler
	mutex    sync.Mutex
	cache    map[string]entities.EffectiveGovernance
}

// NewGovernanceService creates the service.
func NewGovernanceService(protocol interfaces.ProtocolRepository, project interfaces.ProjectRepository) *GovernanceService {
	return &GovernanceService{protocol: protocol, project: project, cache: map[string]entities.EffectiveGovernance{}}
}

// Effective returns the compiled governance. The demand may be empty.
func (s *GovernanceService) Effective(ctx context.Context, demand string) (entities.EffectiveGovernance, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if cached, found := s.cache[demand]; found {
		return cached, nil
	}
	definitions, err := s.protocol.PolicyDefinitions(ctx)
	if err != nil {
		return entities.EffectiveGovernance{}, err
	}
	layers, profile, err := s.project.GovernanceLayers(ctx, demand)
	if err != nil {
		return entities.EffectiveGovernance{}, err
	}
	layers, err = s.withProfile(ctx, layers, profile)
	if err != nil {
		return entities.EffectiveGovernance{}, err
	}
	governance := s.compiler.Compile(definitions, layers)
	s.cache[demand] = governance
	return governance, nil
}

// Definition returns the definition of a policy.
func (s *GovernanceService) Definition(ctx context.Context, policy string) (entities.PolicyDefinition, bool, error) {
	governance, err := s.Effective(ctx, "")
	if err != nil {
		return entities.PolicyDefinition{}, false, err
	}
	effective, found := governance.Policies[policy]
	return effective.Definition, found, nil
}

// Invalidate forgets the compiled governance after a layer changed.
func (s *GovernanceService) Invalidate() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.cache = map[string]entities.EffectiveGovernance{}
}

func (s *GovernanceService) withProfile(ctx context.Context, layers []entities.GovernanceLayerDocument, profile string) ([]entities.GovernanceLayerDocument, error) {
	if profile == "" {
		return layers, nil
	}
	layer, err := s.protocol.Profile(ctx, profile)
	if err != nil {
		return nil, err
	}
	return append([]entities.GovernanceLayerDocument{layer}, layers...), nil
}
