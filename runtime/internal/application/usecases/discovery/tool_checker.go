package discovery

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	toolNotDeclared   = "the plugin declares no detector "
	toolNotFound      = "not found on this machine"
	toolFound         = "found: "
	toolVersion       = ", version "
	toolVersionUnread = "found, but its version could not be read; the minimum is "
	toolVersionOld    = " is older than the minimum "
	toolSeparator     = ", "
	toolsReady        = "every required tool runs"
	toolsMissing      = "required tools that do not run: "
)

// ToolChecker probes the tools the plugin needs from the machine, now, without reading
// what an earlier discovery recorded. It never installs anything.
type ToolChecker struct {
	catalog  interfaces.DiscoveryCatalog
	engine   *DetectorEngine
	evidence *services.EvidenceService
	version  policies.DiscoveryVersion
}

// NewToolChecker creates the checker.
func NewToolChecker(catalog interfaces.DiscoveryCatalog, engine *DetectorEngine, evidence *services.EvidenceService) *ToolChecker {
	return &ToolChecker{catalog: catalog, engine: engine, evidence: evidence}
}

// Observe returns what the machine shows for every requirement, in document order.
func (c *ToolChecker) Observe(ctx context.Context) ([]entities.DiscoveryToolObservation, error) {
	requirements, err := c.catalog.Requirements(ctx)
	if err != nil {
		return nil, err
	}
	detectors, err := c.catalog.Detectors(ctx)
	if err != nil {
		return nil, err
	}
	firewall, err := c.evidence.Firewall(ctx)
	if err != nil {
		return nil, err
	}
	declared := map[string]entities.DiscoveryDetector{}
	for _, detector := range detectors {
		declared[detector.ID] = detector
	}
	observations := []entities.DiscoveryToolObservation{}
	for _, requirement := range requirements {
		detector, known := declared[requirement.Detector]
		if !known {
			observations = append(observations, entities.DiscoveryToolObservation{Requirement: requirement, Observed: toolNotDeclared + requirement.Detector})
			continue
		}
		matches := c.engine.Evaluate(ctx, []entities.DiscoveryDetector{detector}, firewall)
		observations = append(observations, c.observe(requirement, matches))
	}
	return observations, nil
}

// Probe answers the workspace check of the environment gate: every required tool runs.
func (c *ToolChecker) Probe(ctx context.Context, _ interfaces.ProbeInput) (bool, string, error) {
	observations, err := c.Observe(ctx)
	if err != nil {
		return false, "", err
	}
	missing := []string{}
	for _, observation := range observations {
		if observation.Requirement.Level == entities.DiscoveryLevelRequired && !observation.Satisfied {
			missing = append(missing, observation.Requirement.ID+" ("+observation.Observed+")")
		}
	}
	if len(missing) > 0 {
		return false, toolsMissing + strings.Join(missing, toolSeparator), nil
	}
	return true, toolsReady, nil
}

func (c *ToolChecker) observe(requirement entities.DiscoveryRequirement, matches []entities.DiscoveryMatch) entities.DiscoveryToolObservation {
	observation := entities.DiscoveryToolObservation{Requirement: requirement, Known: true, Observed: toolNotFound}
	if len(matches) == 0 {
		return observation
	}
	observation.Available, observation.Version = true, matches[0].Version
	seen := []string{}
	for _, source := range matches[0].Sources {
		if source.Executable != "" && !contains(seen, source.Executable) {
			seen = append(seen, source.Executable)
		}
	}
	observation.Observed = toolFound + strings.Join(seen, toolSeparator)
	if observation.Version != "" {
		observation.Observed += toolVersion + observation.Version
	}
	observation.Runs = requirement.MinimumVersion == "" || observation.Version != ""
	observation.Satisfied = observation.Runs && c.version.Satisfies(observation.Version, requirement.MinimumVersion)
	if !observation.Runs {
		observation.Observed = toolVersionUnread + requirement.MinimumVersion
	}
	if observation.Runs && !observation.Satisfied {
		observation.Observed = requirement.ID + " " + observation.Version + toolVersionOld + requirement.MinimumVersion
	}
	return observation
}

func contains(values []string, value string) bool {
	for _, existing := range values {
		if existing == value {
			return true
		}
	}
	return false
}
