package policies

import "github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"

const (
	discoveryRankHigh   = 3
	discoveryRankMedium = 2
	discoveryRankLow    = 1
)

var discoveryConfidenceRanks = map[string]int{
	entities.DiscoveryConfidenceHigh:   discoveryRankHigh,
	entities.DiscoveryConfidenceMedium: discoveryRankMedium,
	entities.DiscoveryConfidenceLow:    discoveryRankLow,
}

var discoveryConfidenceNames = map[int]string{
	discoveryRankHigh:   entities.DiscoveryConfidenceHigh,
	discoveryRankMedium: entities.DiscoveryConfidenceMedium,
	discoveryRankLow:    entities.DiscoveryConfidenceLow,
}

var discoveryStrategyCaution = map[string]int{
	entities.DiscoveryStrategyNone:       0,
	entities.DiscoveryStrategyAdopt:      1,
	entities.DiscoveryStrategyComplement: 2,
	entities.DiscoveryStrategyImprove:    3,
}

// DiscoveryConfidence orders confidences and settles what follows from them.
// A confidence the vocabulary does not know counts as low.
type DiscoveryConfidence struct{}

// Rank returns the order of a confidence, the highest number being the strongest.
func (DiscoveryConfidence) Rank(confidence string) int {
	rank, known := discoveryConfidenceRanks[confidence]
	if !known {
		return discoveryRankLow
	}
	return rank
}

// Name returns the confidence of a rank.
func (DiscoveryConfidence) Name(rank int) string {
	name, known := discoveryConfidenceNames[rank]
	if !known {
		return entities.DiscoveryConfidenceLow
	}
	return name
}

// Status returns the status a yield of this confidence is recorded with: only a declaring
// fact makes a value detected, everything weaker is inferred.
func (c DiscoveryConfidence) Status(confidence string) string {
	if c.Rank(confidence) == discoveryRankHigh {
		return entities.DiscoveryStatusDetected
	}
	return entities.DiscoveryStatusInferred
}

// Cautious returns the more cautious of two adoption strategies.
func (DiscoveryConfidence) Cautious(left string, right string) string {
	if discoveryStrategyCaution[right] > discoveryStrategyCaution[left] {
		return right
	}
	return left
}

func discoveryAppendSources(sources []entities.DiscoverySource, added []entities.DiscoverySource) []entities.DiscoverySource {
	seen := map[entities.DiscoverySource]bool{}
	for _, source := range sources {
		seen[source] = true
	}
	merged := append([]entities.DiscoverySource{}, sources...)
	for _, source := range added {
		if seen[source] {
			continue
		}
		seen[source] = true
		merged = append(merged, source)
	}
	return merged
}

func discoveryAppendText(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}
