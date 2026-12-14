package policies

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// GovernanceCompiler applies the governance layers, in order, over the policy defaults.
type GovernanceCompiler struct{}

// valueValidators check a value against the type of its policy.
var valueValidators = map[entities.PolicyType]func(definition entities.PolicyDefinition, value string) bool{
	entities.PolicyBoolean: func(_ entities.PolicyDefinition, value string) bool { return value == "true" || value == "false" },
	entities.PolicyEnum:    func(definition entities.PolicyDefinition, value string) bool { return definition.Accepts(value) },
	entities.PolicyInteger: integerInRange,
	entities.PolicyString:  func(_ entities.PolicyDefinition, _ string) bool { return true },
	entities.PolicyList:    func(_ entities.PolicyDefinition, _ string) bool { return true },
}

// Compile returns the effective governance and every conflict found.
func (c GovernanceCompiler) Compile(definitions []entities.PolicyDefinition, layers []entities.GovernanceLayerDocument) entities.EffectiveGovernance {
	governance := c.defaults(definitions)
	for _, layer := range layers {
		governance = c.applyLayer(governance, layer)
	}
	governance.Hash = c.hash(governance)
	return governance
}

// ValidValue reports whether a value is acceptable for a policy.
func (GovernanceCompiler) ValidValue(definition entities.PolicyDefinition, value string) bool {
	validate, known := valueValidators[definition.Type]
	return known && validate(definition, value)
}

func (c GovernanceCompiler) defaults(definitions []entities.PolicyDefinition) entities.EffectiveGovernance {
	governance := entities.EffectiveGovernance{Policies: map[string]entities.EffectivePolicy{}}
	for _, definition := range definitions {
		if _, duplicated := governance.Policies[definition.ID]; duplicated {
			governance.Conflicts = append(governance.Conflicts, entities.GovernanceConflict{Policy: definition.ID, Layer: entities.LayerPlugin, Blocking: true, Message: "the policy is defined more than once"})
			continue
		}
		if !c.ValidValue(definition, definition.Default) {
			governance.Conflicts = append(governance.Conflicts, entities.GovernanceConflict{Policy: definition.ID, Layer: entities.LayerPlugin, Blocking: true, Message: "the default value " + definition.Default + " is not valid for the policy type"})
		}
		governance.Policies[definition.ID] = entities.EffectivePolicy{Definition: definition, Value: definition.Default, Layer: entities.LayerPlugin, Status: entities.StatusDefault, Origin: "plugin"}
		governance.Order = append(governance.Order, definition.ID)
	}
	sort.Strings(governance.Order)
	return governance
}

func (c GovernanceCompiler) applyLayer(governance entities.EffectiveGovernance, layer entities.GovernanceLayerDocument) entities.EffectiveGovernance {
	if layer.Layer == entities.LayerProfile {
		governance.Profile = layer.Profile
	}
	for _, assignment := range layer.Assignments {
		current, known := governance.Policies[assignment.ID]
		if known && statusOnly(assignment.Status) {
			current.Status = assignment.Status
			governance.Policies[assignment.ID] = current
			continue
		}
		conflict, rejected := c.reject(current, known, layer, assignment)
		if rejected {
			governance.Conflicts = append(governance.Conflicts, conflict)
			continue
		}
		if current.Locked {
			// The layer restates the locked value: the lock and the layer that holds it stay.
			continue
		}
		governance.Policies[assignment.ID] = entities.EffectivePolicy{
			Definition: current.Definition,
			Value:      assignment.Value,
			Layer:      layer.Layer,
			Status:     statusOrConfirmed(assignment.Status),
			Locked:     assignment.Locked,
			Origin:     originOrSource(assignment.Origin, layer.Source),
			Decision:   assignment.Decision,
		}
	}
	return governance
}

func (c GovernanceCompiler) reject(current entities.EffectivePolicy, known bool, layer entities.GovernanceLayerDocument, assignment entities.PolicyAssignment) (entities.GovernanceConflict, bool) {
	conflict := entities.GovernanceConflict{Policy: assignment.ID, Layer: layer.Layer, Blocking: true}
	if !known {
		conflict.Message = "the layer sets a policy that no catalog defines"
		return conflict, true
	}
	if !c.ValidValue(current.Definition, assignment.Value) {
		conflict.Message = "the value " + assignment.Value + " is not valid for the policy type"
		return conflict, true
	}
	if current.Locked && current.Value != assignment.Value {
		conflict.Message = "the policy is locked by the " + string(current.Layer) + " layer with value " + current.Value
		return conflict, true
	}
	if current.Definition.Protected && unconfirmed(assignment.Status) && current.Value != assignment.Value {
		conflict.Blocking = false
		conflict.Message = "a protected policy is not changed by a " + string(assignment.Status) + " value; the owner must confirm it"
		return conflict, true
	}
	return conflict, false
}

func (GovernanceCompiler) hash(governance entities.EffectiveGovernance) string {
	digest := sha256.New()
	for _, id := range governance.Order {
		policy := governance.Policies[id]
		digest.Write([]byte(strings.Join([]string{id, policy.Value, string(policy.Layer), string(policy.Status), strconv.FormatBool(policy.Locked)}, "\x1f") + "\n"))
	}
	return hex.EncodeToString(digest.Sum(nil))
}

func integerInRange(definition entities.PolicyDefinition, value string) bool {
	number, err := strconv.Atoi(value)
	if err != nil {
		return false
	}
	if definition.HasMinimum && number < definition.Minimum {
		return false
	}
	return !definition.HasMaximum || number <= definition.Maximum
}

func statusOnly(status entities.PolicyStatus) bool {
	return status == entities.StatusUnresolved || status == entities.StatusConflicting || status == entities.StatusNotApplicable
}

func unconfirmed(status entities.PolicyStatus) bool {
	return status == entities.StatusDetected || status == entities.StatusInferred
}

func statusOrConfirmed(status entities.PolicyStatus) entities.PolicyStatus {
	if status == "" {
		return entities.StatusConfirmed
	}
	return status
}

func originOrSource(origin string, source string) string {
	if origin != "" {
		return origin
	}
	return source
}
