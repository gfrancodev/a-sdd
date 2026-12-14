package factories

import (
	"regexp"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	discoveryProtocolVersion   = "1.0"
	discoveryVersionControlGit = "git"
	discoveryVersionControlOff = "none"
	discoveryFallbackProject   = "project"
	discoveryInitialState      = "uninitialized"
	discoverySlugSeparator     = "-"
	discoveryDomainSeparator   = "."

	// DiscoveryAgentDetector names the agent as the source of a finding no detector yields.
	DiscoveryAgentDetector = "agent"
)

var (
	discoverySlugNoise  = regexp.MustCompile(`[^a-z0-9]+`)
	discoveryIdentifier = regexp.MustCompile(`^[a-z][a-z0-9]*([.\-][a-z0-9]+)*$`)
)

// DiscoveryRecordedFinding is what an agent states about something detectors cannot see.
type DiscoveryRecordedFinding struct {
	Subject    string
	Value      string
	Confidence string
	Strategy   string
	Evidence   []string
	Paths      []string
}

// DiscoveryFactory builds the records the discovery context creates.
type DiscoveryFactory struct{}

// NewProject builds the record of a project that adopts A-SDD.
func (DiscoveryFactory) NewProject(name string, profile string, repository bool, at string) entities.ProjectRecord {
	title := strings.TrimSpace(name)
	slug := strings.Trim(discoverySlugNoise.ReplaceAllString(strings.ToLower(title), discoverySlugSeparator), discoverySlugSeparator)
	if slug == "" {
		slug = discoveryFallbackProject
	}
	if title == "" {
		title = slug
	}
	record := entities.ProjectRecord{ID: slug, Name: title, Protocol: discoveryProtocolVersion, Profile: profile, State: discoveryInitialState, InitializedAt: at, VCS: discoveryVersionControlOff}
	if repository {
		record.VCS = discoveryVersionControlGit
	}
	return record
}

// NewRecordedFinding builds the finding an agent records. It is always inferred: only a
// detector declares a fact as detected and only a person confirms one.
func (DiscoveryFactory) NewRecordedFinding(input DiscoveryRecordedFinding) (entities.DiscoveryFinding, error) {
	subject, value := strings.TrimSpace(input.Subject), strings.Join(strings.Fields(input.Value), " ")
	if !discoveryIdentifier.MatchString(subject) {
		return entities.DiscoveryFinding{}, domainerrors.New(domainerrors.DiscoveryFindingInvalid, "the subject must be an identifier such as testing.framework, got "+input.Subject)
	}
	if value == "" {
		return entities.DiscoveryFinding{}, domainerrors.New(domainerrors.DiscoveryFindingInvalid, "the value is empty")
	}
	confidences := map[string]string{"": entities.DiscoveryConfidenceMedium, entities.DiscoveryConfidenceHigh: entities.DiscoveryConfidenceHigh, entities.DiscoveryConfidenceMedium: entities.DiscoveryConfidenceMedium, entities.DiscoveryConfidenceLow: entities.DiscoveryConfidenceLow}
	confidence, known := confidences[input.Confidence]
	if !known {
		return entities.DiscoveryFinding{}, domainerrors.New(domainerrors.DiscoveryFindingInvalid, "the confidence must be high, medium or low, got "+input.Confidence)
	}
	strategies := map[string]string{"": entities.DiscoveryStrategyNone, entities.DiscoveryStrategyNone: entities.DiscoveryStrategyNone, entities.DiscoveryStrategyAdopt: entities.DiscoveryStrategyAdopt, entities.DiscoveryStrategyComplement: entities.DiscoveryStrategyComplement, entities.DiscoveryStrategyImprove: entities.DiscoveryStrategyImprove}
	strategy, known := strategies[input.Strategy]
	if !known {
		return entities.DiscoveryFinding{}, domainerrors.New(domainerrors.DiscoveryFindingInvalid, "the strategy must be adopt, complement, improve or none, got "+input.Strategy)
	}
	sources := []entities.DiscoverySource{}
	for _, evidence := range input.Evidence {
		if text := strings.Join(strings.Fields(evidence), " "); text != "" {
			sources = append(sources, entities.DiscoverySource{Text: text})
		}
	}
	for _, location := range input.Paths {
		if trimmed := strings.TrimSpace(location); trimmed != "" {
			sources = append(sources, entities.DiscoverySource{Path: trimmed, Text: "seen by the agent"})
		}
	}
	if len(sources) == 0 {
		return entities.DiscoveryFinding{}, domainerrors.New(domainerrors.DiscoveryFindingInvalid, "a finding needs evidence: what was seen and where")
	}
	domain, _, _ := strings.Cut(subject, discoveryDomainSeparator)
	return entities.DiscoveryFinding{ID: subject, Domain: domain, Detector: DiscoveryAgentDetector, Confidence: confidence, Status: entities.DiscoveryStatusInferred, Strategy: strategy, Description: value, Sources: sources}, nil
}
