package policies

import (
	"sort"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	// DiscoveryOriginPrefix starts the origin of every policy value discovery wrote.
	DiscoveryOriginPrefix = "discovery"
	// DiscoveryStaleOrigin starts the origin of a detected value whose evidence vanished.
	DiscoveryStaleOrigin = "discovery:stale"
	// DiscoveryGovernanceDomain is the domain of the findings that report policy values.
	DiscoveryGovernanceDomain = "governance"
	// DiscoveryGovernancePrefix starts the identifier of a finding that reports a policy value.
	DiscoveryGovernancePrefix = "governance."
	// DiscoveryReconciler names the runtime as the source of a finding no detector yields now.
	DiscoveryReconciler = "reconciliation"

	discoveryOriginSeparator   = ":"
	discoveryDetectorSeparator = ","
	discoveryCorroboration     = 2
)

// DiscoveryGovernanceInput is what the reconciliation of detected policy values reads.
type DiscoveryGovernanceInput struct {
	Matches     []entities.DiscoveryMatch
	Definitions []entities.PolicyDefinition
	Layer       entities.GovernanceLayerDocument
	Effective   entities.EffectiveGovernance
	Parameters  entities.DiscoveryReconciliation
}

// discoveryPolicyValue is one value detectors yielded for a policy, with its combined confidence.
type discoveryPolicyValue struct {
	value     string
	rank      int
	order     int
	detectors []string
	domains   map[int]map[string]bool
	sources   []entities.DiscoverySource
}

// DiscoveryGovernanceDeriver reconciles the policy values detectors yield with the repository
// layer. A value a person confirmed or delegated is never replaced, a protected or locked
// policy is never settled, and only a value of high combined confidence is adopted.
type DiscoveryGovernanceDeriver struct {
	confidence DiscoveryConfidence
	compiler   GovernanceCompiler
}

// Derive returns the repository layer after reconciliation and what happened to each policy.
func (d DiscoveryGovernanceDeriver) Derive(input DiscoveryGovernanceInput) entities.DiscoveryGovernanceDerivation {
	values := d.values(input.Matches, input.Parameters)
	definitions := discoveryDefinitionIndex(input.Definitions)
	recorded := discoveryAssignmentIndex(input.Layer.Assignments)
	outcomes := []entities.DiscoveryPolicyOutcome{}
	settled := map[string]entities.PolicyAssignment{}
	for _, policy := range discoveryPolicyOrder(values, recorded) {
		outcome, assignment, written := d.decide(policy, values[policy], definitions, recorded, input.Effective)
		if outcome.Action == "" {
			continue
		}
		outcomes = append(outcomes, outcome)
		if written {
			settled[policy] = assignment
		}
	}
	layer := d.layer(input.Layer, settled)
	return entities.DiscoveryGovernanceDerivation{Layer: layer, Changed: !discoveryAssignmentsEqual(input.Layer.Assignments, layer.Assignments), Outcomes: outcomes}
}

// Findings reports the outcome of every policy as a finding, so that the owner sees why a
// value applies, which values were discarded and which ones wait for an answer.
func (d DiscoveryGovernanceDeriver) Findings(outcomes []entities.DiscoveryPolicyOutcome) []entities.DiscoveryFinding {
	findings := []entities.DiscoveryFinding{}
	for _, outcome := range outcomes {
		report, reported := discoveryPolicyReports[outcome.Action]
		if !reported || (outcome.Action == entities.DiscoveryPolicyKept && len(outcome.Alternatives) == 0) {
			continue
		}
		finding := entities.DiscoveryFinding{ID: DiscoveryGovernancePrefix + outcome.Policy, Domain: DiscoveryGovernanceDomain, Detector: discoveryFirstDetector(outcome), Confidence: d.confidence.Name(d.confidence.Rank(outcome.Confidence)), Status: report.status, Strategy: report.strategy, Description: outcome.Reason, Sources: discoveryAppendSources(nil, outcome.Sources)}
		if report.status == "" {
			finding.Status = d.confidence.Status(finding.Confidence)
		}
		for _, alternative := range outcome.Alternatives {
			finding.Sources = discoveryAppendSources(finding.Sources, alternative.Sources)
			finding.Sources = append(finding.Sources, entities.DiscoverySource{Text: "value " + alternative.Value + " at " + alternative.Confidence + " confidence from " + strings.Join(alternative.Detectors, ", ")})
		}
		findings = append(findings, finding)
	}
	return findings
}

// discoveryPolicyReport is how the outcome of a policy is written as a finding.
type discoveryPolicyReport struct {
	status   string
	strategy string
}

var discoveryPolicyReports = map[string]discoveryPolicyReport{
	entities.DiscoveryPolicyAdopted:     {status: entities.DiscoveryStatusDetected, strategy: entities.DiscoveryStrategyAdopt},
	entities.DiscoveryPolicyRecommended: {status: entities.DiscoveryStatusInferred, strategy: entities.DiscoveryStrategyAdopt},
	entities.DiscoveryPolicyNoted:       {status: entities.DiscoveryStatusInferred, strategy: entities.DiscoveryStrategyNone},
	entities.DiscoveryPolicyKept:        {status: entities.DiscoveryStatusConfirmed, strategy: entities.DiscoveryStrategyImprove},
	entities.DiscoveryPolicyProtected:   {strategy: entities.DiscoveryStrategyNone},
	entities.DiscoveryPolicyLocked:      {strategy: entities.DiscoveryStrategyNone},
	entities.DiscoveryPolicyConflicting: {status: entities.DiscoveryStatusConflicting, strategy: entities.DiscoveryStrategyNone},
	entities.DiscoveryPolicyRejected:    {strategy: entities.DiscoveryStrategyNone},
	entities.DiscoveryPolicyStale:       {status: entities.DiscoveryStatusInferred, strategy: entities.DiscoveryStrategyNone},
}

func (d DiscoveryGovernanceDeriver) decide(policy string, values []discoveryPolicyValue, definitions map[string]entities.PolicyDefinition, recorded map[string]entities.PolicyAssignment, effective entities.EffectiveGovernance) (entities.DiscoveryPolicyOutcome, entities.PolicyAssignment, bool) {
	current, assigned := recorded[policy]
	owned := assigned && discoveryOwned(current)
	outcome := d.outcome(policy, values)
	definition, defined := definitions[policy]
	if !defined {
		return d.close(outcome, entities.DiscoveryPolicyRejected, "No policy catalog defines "+policy+". The detected value is not applied."), entities.PolicyAssignment{}, false
	}
	if assigned && !owned {
		return d.keep(outcome, current), current, false
	}
	compiled := effective.Policies[policy]
	if compiled.Locked && compiled.Layer != entities.LayerRepository {
		return d.close(outcome, entities.DiscoveryPolicyLocked, "The "+string(compiled.Layer)+" layer locks "+policy+" with value "+compiled.Value+". The detected value is recorded and not applied."), entities.PolicyAssignment{}, false
	}
	if definition.Protected {
		return d.close(outcome, entities.DiscoveryPolicyProtected, "The policy "+policy+" is protected. Detection never settles it: the detected value "+outcome.Value+" goes to its question and only its authority changes it."), entities.PolicyAssignment{}, false
	}
	if len(values) == 0 {
		return d.stale(outcome, current, "No detector yields a value for "+policy+" any more.")
	}
	if d.conflicting(values) {
		outcome.Alternatives, outcome.Value, outcome.Detectors = d.alternatives(values), "", d.disputing(values)
		closed := d.close(outcome, entities.DiscoveryPolicyConflicting, "Detectors disagree about "+policy+" at "+outcome.Confidence+" confidence. One question settles it.")
		return closed, entities.PolicyAssignment{ID: policy, Value: discoveryConflictValue(compiled, values), Status: entities.StatusConflicting, Origin: d.origin(closed.Detectors)}, true
	}
	if !d.compiler.ValidValue(definition, outcome.Value) {
		return d.close(outcome, entities.DiscoveryPolicyRejected, "The detected value "+outcome.Value+" is not a valid value of "+policy+"."), entities.PolicyAssignment{}, false
	}
	if values[0].rank == discoveryRankHigh {
		closed := d.close(outcome, entities.DiscoveryPolicyAdopted, "Detected "+policy+" = "+outcome.Value+" with high confidence. Adopted as detected; the owner can override it.")
		return closed, entities.PolicyAssignment{ID: policy, Value: outcome.Value, Status: entities.StatusDetected, Origin: d.origin(closed.Detectors)}, true
	}
	if assigned {
		return d.stale(outcome, current, "The evidence for "+policy+" no longer reaches high confidence.")
	}
	if values[0].rank == discoveryRankMedium {
		return d.close(outcome, entities.DiscoveryPolicyRecommended, "Found "+policy+" = "+outcome.Value+" with medium confidence. It is the recommendation of its question, not a decision."), entities.PolicyAssignment{}, false
	}
	return d.close(outcome, entities.DiscoveryPolicyNoted, "A weak signal suggests "+policy+" = "+outcome.Value+". It is kept as a note and neither answers nor recommends."), entities.PolicyAssignment{}, false
}

func (d DiscoveryGovernanceDeriver) outcome(policy string, values []discoveryPolicyValue) entities.DiscoveryPolicyOutcome {
	outcome := entities.DiscoveryPolicyOutcome{Policy: policy, Detectors: []string{}, Sources: []entities.DiscoverySource{}, Alternatives: []entities.DiscoveryPolicyAlternative{}}
	if len(values) == 0 {
		return outcome
	}
	outcome.Value, outcome.Confidence = values[0].value, d.confidence.Name(values[0].rank)
	outcome.Detectors, outcome.Sources = values[0].detectors, values[0].sources
	outcome.Alternatives = d.alternatives(values[1:])
	return outcome
}

func (DiscoveryGovernanceDeriver) close(outcome entities.DiscoveryPolicyOutcome, action string, reason string) entities.DiscoveryPolicyOutcome {
	outcome.Action, outcome.Reason = action, reason
	return outcome
}

func (d DiscoveryGovernanceDeriver) keep(outcome entities.DiscoveryPolicyOutcome, current entities.PolicyAssignment) entities.DiscoveryPolicyOutcome {
	if outcome.Value == "" || outcome.Value == current.Value {
		kept := entities.DiscoveryPolicyOutcome{Policy: outcome.Policy, Value: current.Value, Confidence: outcome.Confidence, Detectors: outcome.Detectors, Sources: outcome.Sources, Alternatives: []entities.DiscoveryPolicyAlternative{}}
		return d.close(kept, discoveryKeptAction(outcome.Value), "The recorded value of "+outcome.Policy+" is kept.")
	}
	detected := entities.DiscoveryPolicyAlternative{Value: outcome.Value, Confidence: outcome.Confidence, Detectors: outcome.Detectors, Sources: outcome.Sources}
	outcome.Alternatives = append([]entities.DiscoveryPolicyAlternative{detected}, outcome.Alternatives...)
	outcome.Value = current.Value
	return d.close(outcome, entities.DiscoveryPolicyKept, "The recorded value "+current.Value+" of "+outcome.Policy+" is kept. Detection found "+detected.Value+": review whether the record or the project should change.")
}

func (d DiscoveryGovernanceDeriver) stale(outcome entities.DiscoveryPolicyOutcome, current entities.PolicyAssignment, reason string) (entities.DiscoveryPolicyOutcome, entities.PolicyAssignment, bool) {
	if current.ID == "" {
		return entities.DiscoveryPolicyOutcome{}, entities.PolicyAssignment{}, false
	}
	found := d.alternatives(discoveryValuesOf(outcome))
	outcome.Alternatives = append(found, outcome.Alternatives...)
	outcome.Value = current.Value
	if len(outcome.Detectors) == 0 {
		outcome.Detectors = discoveryOriginDetectors(current.Origin)
	}
	if outcome.Confidence == "" {
		outcome.Confidence = entities.DiscoveryConfidenceLow
	}
	stale := entities.PolicyAssignment{ID: current.ID, Value: current.Value, Status: entities.StatusInferred, Origin: discoveryStaleOriginOf(current.Origin)}
	return d.close(outcome, entities.DiscoveryPolicyStale, reason+" The value "+current.Value+" stays as inferred until its question is answered."), stale, true
}

// conflicting reports whether different values share the highest confidence. Weak signals
// that disagree stay notes: a low value neither answers nor recommends, so it asks nothing.
func (d DiscoveryGovernanceDeriver) conflicting(values []discoveryPolicyValue) bool {
	return len(values) > 1 && values[0].rank == values[1].rank && values[0].rank > discoveryRankLow
}

func (d DiscoveryGovernanceDeriver) alternatives(values []discoveryPolicyValue) []entities.DiscoveryPolicyAlternative {
	alternatives := make([]entities.DiscoveryPolicyAlternative, 0, len(values))
	for _, value := range values {
		alternatives = append(alternatives, entities.DiscoveryPolicyAlternative{Value: value.value, Confidence: d.confidence.Name(value.rank), Detectors: value.detectors, Sources: value.sources})
	}
	return alternatives
}

// disputing returns the detectors of every value that shares the highest confidence.
func (d DiscoveryGovernanceDeriver) disputing(values []discoveryPolicyValue) []string {
	detectors := []string{}
	for _, value := range values {
		if value.rank != values[0].rank {
			continue
		}
		for _, detector := range value.detectors {
			detectors = discoveryAppendText(detectors, detector)
		}
	}
	return detectors
}

func (DiscoveryGovernanceDeriver) origin(detectors []string) string {
	return DiscoveryOriginPrefix + discoveryOriginSeparator + strings.Join(detectors, discoveryDetectorSeparator)
}

func (d DiscoveryGovernanceDeriver) layer(current entities.GovernanceLayerDocument, settled map[string]entities.PolicyAssignment) entities.GovernanceLayerDocument {
	layer := entities.GovernanceLayerDocument{Layer: entities.LayerRepository, Source: current.Source, Profile: current.Profile, Assignments: []entities.PolicyAssignment{}}
	written := map[string]bool{}
	for _, assignment := range current.Assignments {
		replacement, replaced := settled[assignment.ID]
		written[assignment.ID] = true
		if replaced {
			layer.Assignments = append(layer.Assignments, replacement)
			continue
		}
		if !discoveryOwned(assignment) {
			layer.Assignments = append(layer.Assignments, assignment)
		}
	}
	added := []string{}
	for policy := range settled {
		if !written[policy] {
			added = append(added, policy)
		}
	}
	sort.Strings(added)
	for _, policy := range added {
		layer.Assignments = append(layer.Assignments, settled[policy])
	}
	return layer
}

func (d DiscoveryGovernanceDeriver) values(matches []entities.DiscoveryMatch, parameters entities.DiscoveryReconciliation) map[string][]discoveryPolicyValue {
	grouped := map[string]map[string]*discoveryPolicyValue{}
	for _, match := range matches {
		if match.Detector.Scope != entities.DiscoveryScopeProject {
			continue
		}
		for _, yield := range match.Detector.Policies {
			d.collect(grouped, match, yield)
		}
	}
	reconciled := map[string][]discoveryPolicyValue{}
	for policy, byValue := range grouped {
		reconciled[policy] = d.rank(d.refine(byValue, parameters.Refinements[policy]))
	}
	return reconciled
}

func (d DiscoveryGovernanceDeriver) collect(grouped map[string]map[string]*discoveryPolicyValue, match entities.DiscoveryMatch, yield entities.DiscoveryPolicyYield) {
	if grouped[yield.ID] == nil {
		grouped[yield.ID] = map[string]*discoveryPolicyValue{}
	}
	value, known := grouped[yield.ID][yield.Value]
	if !known {
		value = &discoveryPolicyValue{value: yield.Value, order: match.Detector.Order, domains: map[int]map[string]bool{}}
		grouped[yield.ID][yield.Value] = value
	}
	rank := d.confidence.Rank(yield.Confidence)
	if value.domains[rank] == nil {
		value.domains[rank] = map[string]bool{}
	}
	value.domains[rank][match.Detector.Domain] = true
	value.detectors = discoveryAppendText(value.detectors, match.Detector.ID)
	value.sources = discoveryAppendSources(value.sources, match.Sources)
	if rank > value.rank {
		value.rank = rank
	}
	if match.Detector.Order < value.order {
		value.order = match.Detector.Order
	}
}

// refine drops a value that a more specific detected value implies, when the more specific
// one is at least as certain. Two medium yields of one value rise to high only when they
// come from detector files of different domains; a low yield never raises anything.
func (d DiscoveryGovernanceDeriver) refine(byValue map[string]*discoveryPolicyValue, refinement []string) []discoveryPolicyValue {
	for _, value := range byValue {
		if value.rank == discoveryRankMedium && len(value.domains[discoveryRankMedium]) >= discoveryCorroboration {
			value.rank = discoveryRankHigh
		}
	}
	for specific := 0; specific < len(refinement); specific++ {
		for general := specific + 1; general < len(refinement); general++ {
			narrow, wide := byValue[refinement[specific]], byValue[refinement[general]]
			if narrow == nil || wide == nil || narrow.rank < wide.rank {
				continue
			}
			for _, detector := range wide.detectors {
				narrow.detectors = discoveryAppendText(narrow.detectors, detector)
			}
			narrow.sources = discoveryAppendSources(narrow.sources, wide.sources)
			delete(byValue, refinement[general])
		}
	}
	values := make([]discoveryPolicyValue, 0, len(byValue))
	for _, value := range byValue {
		values = append(values, *value)
	}
	return values
}

func (DiscoveryGovernanceDeriver) rank(values []discoveryPolicyValue) []discoveryPolicyValue {
	sort.SliceStable(values, func(left int, right int) bool {
		if values[left].rank != values[right].rank {
			return values[left].rank > values[right].rank
		}
		if values[left].order != values[right].order {
			return values[left].order < values[right].order
		}
		return values[left].value < values[right].value
	})
	return values
}

func discoveryOwned(assignment entities.PolicyAssignment) bool {
	return strings.HasPrefix(assignment.Origin, DiscoveryOriginPrefix) && assignment.Status != entities.StatusConfirmed && assignment.Status != entities.StatusDelegated && assignment.Status != ""
}

func discoveryKeptAction(detected string) string {
	if detected == "" {
		return ""
	}
	return entities.DiscoveryPolicyKept
}

func discoveryValuesOf(outcome entities.DiscoveryPolicyOutcome) []discoveryPolicyValue {
	if outcome.Value == "" {
		return []discoveryPolicyValue{}
	}
	return []discoveryPolicyValue{{value: outcome.Value, rank: discoveryConfidenceRanks[outcome.Confidence], detectors: outcome.Detectors, sources: outcome.Sources}}
}

func discoveryConflictValue(compiled entities.EffectivePolicy, values []discoveryPolicyValue) string {
	if compiled.Value != "" {
		return compiled.Value
	}
	return values[0].value
}

func discoveryStaleOriginOf(origin string) string {
	if strings.HasPrefix(origin, DiscoveryStaleOrigin) {
		return origin
	}
	return DiscoveryStaleOrigin + strings.TrimPrefix(origin, DiscoveryOriginPrefix)
}

func discoveryOriginDetectors(origin string) []string {
	listed := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(origin, DiscoveryStaleOrigin), DiscoveryOriginPrefix), discoveryOriginSeparator)
	detectors := []string{}
	for _, detector := range strings.Split(listed, discoveryDetectorSeparator) {
		if detector != "" {
			detectors = append(detectors, detector)
		}
	}
	return detectors
}

// DiscoveryOriginDetectors returns the detectors named by the origin of a detected policy value.
func DiscoveryOriginDetectors(origin string) []string {
	if !strings.HasPrefix(origin, DiscoveryOriginPrefix) {
		return []string{}
	}
	return discoveryOriginDetectors(origin)
}

func discoveryFirstDetector(outcome entities.DiscoveryPolicyOutcome) string {
	if len(outcome.Detectors) > 0 {
		return outcome.Detectors[0]
	}
	for _, alternative := range outcome.Alternatives {
		if len(alternative.Detectors) > 0 {
			return alternative.Detectors[0]
		}
	}
	return DiscoveryReconciler
}

func discoveryDefinitionIndex(definitions []entities.PolicyDefinition) map[string]entities.PolicyDefinition {
	index := map[string]entities.PolicyDefinition{}
	for _, definition := range definitions {
		index[definition.ID] = definition
	}
	return index
}

func discoveryAssignmentIndex(assignments []entities.PolicyAssignment) map[string]entities.PolicyAssignment {
	index := map[string]entities.PolicyAssignment{}
	for _, assignment := range assignments {
		index[assignment.ID] = assignment
	}
	return index
}

func discoveryPolicyOrder(values map[string][]discoveryPolicyValue, recorded map[string]entities.PolicyAssignment) []string {
	seen := map[string]bool{}
	order := []string{}
	for policy := range values {
		seen[policy] = true
		order = append(order, policy)
	}
	for policy, assignment := range recorded {
		if !seen[policy] && discoveryOwned(assignment) {
			order = append(order, policy)
		}
	}
	sort.Strings(order)
	return order
}

func discoveryAssignmentsEqual(left []entities.PolicyAssignment, right []entities.PolicyAssignment) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
