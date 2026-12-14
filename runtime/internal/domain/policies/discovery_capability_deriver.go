package policies

import (
	"sort"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	discoveryProviderCommand  = "command"
	discoveryCommandSeparator = "\x1f"
)

// discoveryCapabilityCandidate is one command a matching detector proposes for a capability.
type discoveryCapabilityCandidate struct {
	detector   string
	order      int
	position   int
	priority   int
	confidence string
	command    []string
}

// DiscoveryCapabilityDeriver turns the commands detectors found into the capability register
// of the project. A provider a person declared is never changed, removed or outranked: a
// capability that has one keeps exactly what the person wrote.
type DiscoveryCapabilityDeriver struct {
	confidence DiscoveryConfidence
}

// Derive returns the register after detection. Providers of origin discovery are replaced by
// what the detectors yield now, ordered by priority, then confidence, then document order.
// A capability the plugin does not declare is reported and left out.
func (d DiscoveryCapabilityDeriver) Derive(matches []entities.DiscoveryMatch, declared []entities.Capability, recorded []entities.Capability) entities.DiscoveryCapabilityDerivation {
	candidates := d.candidates(matches)
	catalog := discoveryCapabilityIndex(declared)
	derivation := entities.DiscoveryCapabilityDerivation{Capabilities: []entities.Capability{}, Outcomes: []entities.DiscoveryCapabilityOutcome{}}
	settled := map[string]bool{}
	for _, capability := range recorded {
		settled[capability.ID] = true
		kept, outcome := d.settle(capability, candidates[capability.ID])
		derivation.Outcomes = discoveryAppendOutcome(derivation.Outcomes, outcome, len(candidates[capability.ID]))
		if len(kept.Providers) > 0 {
			derivation.Capabilities = append(derivation.Capabilities, kept)
		}
	}
	for _, id := range discoveryCandidateOrder(candidates) {
		if settled[id] {
			continue
		}
		definition, known := catalog[id]
		if !known {
			derivation.Outcomes = append(derivation.Outcomes, d.outcome(id, entities.DiscoveryCapabilityUnknown, candidates[id]))
			continue
		}
		fresh := entities.Capability{ID: id, Category: definition.Category, Evidence: definition.Evidence, Providers: d.providers(candidates[id])}
		derivation.Capabilities = append(derivation.Capabilities, fresh)
		derivation.Outcomes = append(derivation.Outcomes, d.outcome(id, entities.DiscoveryCapabilityDerived, candidates[id]))
	}
	sort.SliceStable(derivation.Outcomes, func(left int, right int) bool {
		return derivation.Outcomes[left].Capability < derivation.Outcomes[right].Capability
	})
	derivation.Changed = !discoveryCapabilitiesEqual(recorded, derivation.Capabilities)
	return derivation
}

func (d DiscoveryCapabilityDeriver) settle(capability entities.Capability, candidates []discoveryCapabilityCandidate) (entities.Capability, entities.DiscoveryCapabilityOutcome) {
	owned := []entities.Provider{}
	for _, provider := range capability.Providers {
		if provider.Origin != entities.DiscoveryOriginProvider {
			owned = append(owned, provider)
		}
	}
	if len(owned) > 0 {
		capability.Providers = owned
		return capability, d.outcome(capability.ID, entities.DiscoveryCapabilityKept, candidates)
	}
	capability.Providers = d.providers(candidates)
	return capability, d.outcome(capability.ID, entities.DiscoveryCapabilityDerived, candidates)
}

func (d DiscoveryCapabilityDeriver) candidates(matches []entities.DiscoveryMatch) map[string][]discoveryCapabilityCandidate {
	grouped := map[string][]discoveryCapabilityCandidate{}
	for _, match := range matches {
		for position, yield := range match.Detector.Capabilities {
			if len(yield.Command) == 0 {
				continue
			}
			grouped[yield.ID] = append(grouped[yield.ID], discoveryCapabilityCandidate{detector: match.Detector.ID, order: match.Detector.Order, position: position, priority: yield.Priority, confidence: d.confidence.Name(d.confidence.Rank(yield.Confidence)), command: yield.Command})
		}
	}
	for id, candidates := range grouped {
		grouped[id] = d.ranked(candidates)
	}
	return grouped
}

func (d DiscoveryCapabilityDeriver) ranked(candidates []discoveryCapabilityCandidate) []discoveryCapabilityCandidate {
	sort.SliceStable(candidates, func(left int, right int) bool {
		if candidates[left].priority != candidates[right].priority {
			return candidates[left].priority > candidates[right].priority
		}
		if d.confidence.Rank(candidates[left].confidence) != d.confidence.Rank(candidates[right].confidence) {
			return d.confidence.Rank(candidates[left].confidence) > d.confidence.Rank(candidates[right].confidence)
		}
		if candidates[left].order != candidates[right].order {
			return candidates[left].order < candidates[right].order
		}
		return candidates[left].position < candidates[right].position
	})
	seen := map[string]bool{}
	distinct := []discoveryCapabilityCandidate{}
	for _, candidate := range candidates {
		signature := strings.Join(candidate.command, discoveryCommandSeparator)
		if seen[signature] {
			continue
		}
		seen[signature] = true
		distinct = append(distinct, candidate)
	}
	return distinct
}

func (DiscoveryCapabilityDeriver) providers(candidates []discoveryCapabilityCandidate) []entities.Provider {
	providers := make([]entities.Provider, 0, len(candidates))
	for _, candidate := range candidates {
		providers = append(providers, entities.Provider{Type: discoveryProviderCommand, Priority: candidate.priority, Origin: entities.DiscoveryOriginProvider, Confidence: candidate.confidence, Command: append([]string{}, candidate.command...)})
	}
	return providers
}

func (DiscoveryCapabilityDeriver) outcome(id string, action string, candidates []discoveryCapabilityCandidate) entities.DiscoveryCapabilityOutcome {
	outcome := entities.DiscoveryCapabilityOutcome{Capability: id, Action: action, Candidates: len(candidates)}
	if len(candidates) > 0 {
		outcome.Detector, outcome.Command = candidates[0].detector, candidates[0].command
	}
	return outcome
}

func discoveryAppendOutcome(outcomes []entities.DiscoveryCapabilityOutcome, outcome entities.DiscoveryCapabilityOutcome, candidates int) []entities.DiscoveryCapabilityOutcome {
	if candidates == 0 {
		return outcomes
	}
	return append(outcomes, outcome)
}

func discoveryCandidateOrder(candidates map[string][]discoveryCapabilityCandidate) []string {
	order := make([]string, 0, len(candidates))
	for id := range candidates {
		order = append(order, id)
	}
	sort.Strings(order)
	return order
}

func discoveryCapabilityIndex(capabilities []entities.Capability) map[string]entities.Capability {
	index := map[string]entities.Capability{}
	for _, capability := range capabilities {
		index[capability.ID] = capability
	}
	return index
}

func discoveryCapabilitiesEqual(left []entities.Capability, right []entities.Capability) bool {
	return discoveryCapabilitySignature(left) == discoveryCapabilitySignature(right)
}

func discoveryCapabilitySignature(capabilities []entities.Capability) string {
	builder := strings.Builder{}
	for _, capability := range capabilities {
		builder.WriteString(capability.ID + discoveryCommandSeparator + capability.Category + "\n")
		for _, provider := range capability.Providers {
			builder.WriteString(strings.Join([]string{provider.Type, provider.Reference, provider.Origin, provider.Confidence, strconv.Itoa(provider.Priority), strings.Join(provider.Command, " ")}, discoveryCommandSeparator) + "\n")
		}
	}
	return builder.String()
}
