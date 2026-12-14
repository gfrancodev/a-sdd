package xmlstore

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	discoveryDetectorsGlob       = "discovery/detectors/*.xml"
	discoveryRequirementsPath    = "discovery/requirements.xml"
	discoveryWatchListPath       = "discovery/fingerprints/project.xml"
	discoveryReconciliationPath  = "discovery/fingerprints/reconciliation.xml"
	discoveryRefinementPrefix    = "refinement."
	discoveryExclusiveAspectsKey = "exclusive-aspects"
)

// DiscoveryCatalog implements the discovery catalog port over the plugin sources.
type DiscoveryCatalog struct {
	resources interfaces.ResourceStore
}

// NewDiscoveryCatalog creates the catalog.
func NewDiscoveryCatalog(resources interfaces.ResourceStore) *DiscoveryCatalog {
	return &DiscoveryCatalog{resources: resources}
}

// Detectors returns every detector, numbered in document order across the files sorted by path.
func (c *DiscoveryCatalog) Detectors(ctx context.Context) ([]entities.DiscoveryDetector, error) {
	paths, err := c.resources.List(ctx, discoveryDetectorsGlob)
	if err != nil {
		return nil, err
	}
	detectors := []entities.DiscoveryDetector{}
	for _, path := range paths {
		model := discoveryDetectorsModel{}
		if err := decodeResource(ctx, c.resources, path, &model); err != nil {
			return nil, err
		}
		detectors = append(detectors, discoveryDetectorsFromModel(model, len(detectors))...)
	}
	return detectors, nil
}

// Requirements returns the tools the plugin needs from the machine.
func (c *DiscoveryCatalog) Requirements(ctx context.Context) ([]entities.DiscoveryRequirement, error) {
	model := discoveryRequirementsModel{}
	if err := decodeResource(ctx, c.resources, discoveryRequirementsPath, &model); err != nil {
		return nil, err
	}
	requirements := []entities.DiscoveryRequirement{}
	for _, item := range model.Requirements {
		requirements = append(requirements, entities.DiscoveryRequirement{ID: item.ID, Detector: item.Detector, Level: item.Level, MinimumVersion: item.MinimumVersion, Enables: strings.Fields(item.Enables), Description: clean(item.Text)})
	}
	return requirements, nil
}

// FingerprintPatterns returns the watch list of files governance is derived from.
func (c *DiscoveryCatalog) FingerprintPatterns(ctx context.Context) ([]string, error) {
	model := discoveryFingerprintsModel{}
	if err := decodeResource(ctx, c.resources, discoveryWatchListPath, &model); err != nil {
		return nil, err
	}
	patterns := []string{}
	for _, item := range model.Fingerprints {
		patterns = append(patterns, item.Path)
	}
	return patterns, nil
}

// Reconciliation returns the parameters that settle yields that disagree.
func (c *DiscoveryCatalog) Reconciliation(ctx context.Context) (entities.DiscoveryReconciliation, error) {
	model := protocolPolicyModel{}
	if err := decodeResource(ctx, c.resources, discoveryReconciliationPath, &model); err != nil {
		return entities.DiscoveryReconciliation{}, err
	}
	reconciliation := entities.DiscoveryReconciliation{Refinements: map[string][]string{}, ExclusiveAspects: []string{}}
	for _, parameter := range model.Parameters {
		if policy, refines := strings.CutPrefix(parameter.ID, discoveryRefinementPrefix); refines {
			reconciliation.Refinements[policy] = strings.Fields(parameter.Value)
		}
		if parameter.ID == discoveryExclusiveAspectsKey {
			reconciliation.ExclusiveAspects = strings.Fields(parameter.Value)
		}
	}
	return reconciliation, nil
}

func discoveryDetectorsFromModel(model discoveryDetectorsModel, offset int) []entities.DiscoveryDetector {
	detectors := []entities.DiscoveryDetector{}
	for _, item := range model.Detectors {
		detector := entities.DiscoveryDetector{ID: item.ID, Set: model.ID, Domain: model.Domain, Scope: entities.DiscoveryScope(model.Scope), Description: clean(item.Description), Mode: item.Match.Mode, Order: offset + len(detectors)}
		for _, matcher := range item.Match.Matchers {
			detector.Matchers = append(detector.Matchers, entities.DiscoveryMatcher{Kind: matcher.Kind, Name: matcher.Name, Path: matcher.Path, Pattern: matcher.Pattern, NotPattern: matcher.NotPattern, Pointer: matcher.Pointer, VersionArgument: matcher.VersionArgument, VersionPattern: matcher.VersionPattern})
		}
		for _, finding := range item.Yields.Findings {
			detector.Findings = append(detector.Findings, entities.DiscoveryFindingYield{ID: finding.ID, Confidence: finding.Confidence, Strategy: finding.Strategy, Description: clean(finding.Text)})
		}
		for _, capability := range item.Yields.Capabilities {
			detector.Capabilities = append(detector.Capabilities, entities.DiscoveryCapabilityYield{ID: capability.ID, Confidence: capability.Confidence, Priority: capability.Priority, Command: capability.Command})
		}
		for _, policy := range item.Yields.Policies {
			detector.Policies = append(detector.Policies, entities.DiscoveryPolicyYield{ID: policy.ID, Value: policy.Value, Confidence: policy.Confidence})
		}
		detectors = append(detectors, detector)
	}
	return detectors
}
