package policies

import (
	"sort"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const discoveryAspectSeparator = "."

// DiscoveryFindingReconciler merges what several detectors yield into one record per finding.
type DiscoveryFindingReconciler struct {
	confidence DiscoveryConfidence
}

// Reconcile returns one finding per identifier, sorted by identifier. A merged finding takes
// the highest confidence, names the first detector in document order that reached it, lists
// the source of every detector that matched and keeps the most cautious strategy. Findings
// of an exclusive aspect that share the highest confidence are recorded as conflicting.
func (r DiscoveryFindingReconciler) Reconcile(matches []entities.DiscoveryMatch, parameters entities.DiscoveryReconciliation) []entities.DiscoveryFinding {
	merged := map[string]entities.DiscoveryFinding{}
	for _, match := range r.ordered(matches) {
		for _, yield := range match.Detector.Findings {
			merged[yield.ID] = r.merge(merged, match, yield)
		}
	}
	findings := make([]entities.DiscoveryFinding, 0, len(merged))
	for _, finding := range merged {
		finding.Status = r.confidence.Status(finding.Confidence)
		findings = append(findings, finding)
	}
	sort.Slice(findings, func(left int, right int) bool { return findings[left].ID < findings[right].ID })
	return r.markConflicts(findings, parameters.ExclusiveAspects)
}

func (DiscoveryFindingReconciler) ordered(matches []entities.DiscoveryMatch) []entities.DiscoveryMatch {
	ordered := append([]entities.DiscoveryMatch{}, matches...)
	sort.SliceStable(ordered, func(left int, right int) bool { return ordered[left].Detector.Order < ordered[right].Detector.Order })
	return ordered
}

func (r DiscoveryFindingReconciler) merge(merged map[string]entities.DiscoveryFinding, match entities.DiscoveryMatch, yield entities.DiscoveryFindingYield) entities.DiscoveryFinding {
	candidate := entities.DiscoveryFinding{ID: yield.ID, Domain: match.Detector.Domain, Detector: match.Detector.ID, Confidence: r.confidence.Name(r.confidence.Rank(yield.Confidence)), Strategy: yield.Strategy, Version: match.Version, Description: yield.Description, Sources: discoveryAppendSources(nil, match.Sources)}
	current, known := merged[yield.ID]
	if !known {
		return candidate
	}
	sources := discoveryAppendSources(current.Sources, match.Sources)
	strategy := r.confidence.Cautious(current.Strategy, yield.Strategy)
	if r.confidence.Rank(candidate.Confidence) > r.confidence.Rank(current.Confidence) {
		current, candidate = candidate, current
	}
	if current.Version == "" {
		current.Version = candidate.Version
	}
	current.Sources, current.Strategy = sources, strategy
	return current
}

func (r DiscoveryFindingReconciler) markConflicts(findings []entities.DiscoveryFinding, aspects []string) []entities.DiscoveryFinding {
	for _, aspect := range aspects {
		strongest, holders := 0, []int{}
		for index, finding := range findings {
			if !strings.HasPrefix(finding.ID, aspect+discoveryAspectSeparator) {
				continue
			}
			rank := r.confidence.Rank(finding.Confidence)
			if rank > strongest {
				strongest, holders = rank, []int{}
			}
			if rank == strongest {
				holders = append(holders, index)
			}
		}
		if len(holders) < 2 {
			continue
		}
		for _, index := range holders {
			findings[index].Status = entities.DiscoveryStatusConflicting
		}
	}
	return findings
}
