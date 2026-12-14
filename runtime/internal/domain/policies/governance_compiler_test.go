package policies_test

import (
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	policyFlag      = "quality.flag"
	policyMode      = "quality.mode"
	policyLimit     = "quality.limit"
	policyProtected = "git.protected"
)

func governanceDefinitions() []entities.PolicyDefinition {
	return []entities.PolicyDefinition{
		{ID: policyFlag, Type: entities.PolicyBoolean, Default: "false"},
		{ID: policyMode, Type: entities.PolicyEnum, Default: "skip", Options: []entities.PolicyOption{{Value: "skip"}, {Value: "ask"}, {Value: "block"}}},
		{ID: policyLimit, Type: entities.PolicyInteger, Default: "3", HasMinimum: true, Minimum: 1, HasMaximum: true, Maximum: 10},
		{ID: policyProtected, Type: entities.PolicyBoolean, Default: "false", Protected: true},
	}
}

func layer(name entities.GovernanceLayer, assignments ...entities.PolicyAssignment) entities.GovernanceLayerDocument {
	return entities.GovernanceLayerDocument{Layer: name, Source: string(name) + ".xml", Assignments: assignments}
}

func blockingConflicts(governance entities.EffectiveGovernance) []entities.GovernanceConflict {
	blocking := []entities.GovernanceConflict{}
	for _, conflict := range governance.Conflicts {
		if conflict.Blocking {
			blocking = append(blocking, conflict)
		}
	}
	return blocking
}

func TestGovernanceCompilerDefaults(t *testing.T) {
	governance := policies.GovernanceCompiler{}.Compile(governanceDefinitions(), nil)

	if !governance.Valid() || len(governance.Conflicts) != 0 {
		t.Fatalf("defaults must compile without conflicts, got %+v", governance.Conflicts)
	}
	for id, expected := range map[string]string{policyFlag: "false", policyMode: "skip", policyLimit: "3", policyProtected: "false"} {
		effective := governance.Policies[id]
		if effective.Value != expected || effective.Layer != entities.LayerPlugin || effective.Status != entities.StatusDefault || effective.Locked {
			t.Errorf("%s: got %+v, expected the default %s from the plugin layer", id, effective, expected)
		}
	}
	if len(governance.Order) != 4 || governance.Hash == "" {
		t.Fatalf("expected four ordered policies and a hash, got %v %q", governance.Order, governance.Hash)
	}
}

func TestGovernanceCompilerEmptyInput(t *testing.T) {
	governance := policies.GovernanceCompiler{}.Compile(nil, nil)
	if !governance.Valid() || len(governance.Policies) != 0 || governance.Hash == "" {
		t.Fatalf("an empty catalog compiles to an empty valid governance with a hash, got %+v", governance)
	}
	if _, found := governance.Value("anything"); found {
		t.Fatal("an unknown policy must not be found")
	}
	if governance.Is("anything", "") {
		t.Fatal("an unknown policy must not equal the empty value")
	}
}

func TestGovernanceCompilerLayers(t *testing.T) {
	cases := []struct {
		name      string
		layers    []entities.GovernanceLayerDocument
		policy    string
		value     string
		layer     entities.GovernanceLayer
		status    entities.PolicyStatus
		locked    bool
		blocking  int
		advisory  int
		wantValid bool
	}{
		{
			name:   "a later layer overrides an earlier one",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerProfile, entities.PolicyAssignment{ID: policyMode, Value: "ask"}), layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyMode, Value: "block"})},
			policy: policyMode, value: "block", layer: entities.LayerRepository, status: entities.StatusConfirmed, wantValid: true,
		},
		{
			name:   "an empty status becomes confirmed and a given status is kept",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyFlag, Value: "true", Status: entities.StatusDelegated})},
			policy: policyFlag, value: "true", layer: entities.LayerRepository, status: entities.StatusDelegated, wantValid: true,
		},
		{
			name:   "a locked policy refuses a different value from a later layer",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerGlobal, entities.PolicyAssignment{ID: policyFlag, Value: "true", Locked: true}), layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyFlag, Value: "false"})},
			policy: policyFlag, value: "true", layer: entities.LayerGlobal, status: entities.StatusConfirmed, locked: true, blocking: 1,
		},
		{
			name:   "two layers that lock different values conflict and the first wins",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerGlobal, entities.PolicyAssignment{ID: policyMode, Value: "ask", Locked: true}), layer(entities.LayerOrganization, entities.PolicyAssignment{ID: policyMode, Value: "block", Locked: true})},
			policy: policyMode, value: "ask", layer: entities.LayerGlobal, status: entities.StatusConfirmed, locked: true, blocking: 1,
		},
		{
			name:   "an unknown policy is a blocking conflict",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: "no.such.policy", Value: "true"})},
			policy: policyFlag, value: "false", layer: entities.LayerPlugin, status: entities.StatusDefault, blocking: 1,
		},
		{
			name:   "a status only assignment of an unknown policy is a blocking conflict",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: "no.such.policy", Status: entities.StatusUnresolved})},
			policy: policyFlag, value: "false", layer: entities.LayerPlugin, status: entities.StatusDefault, blocking: 1,
		},
		{
			name:   "a boolean refuses another word",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyFlag, Value: "yes"})},
			policy: policyFlag, value: "false", layer: entities.LayerPlugin, status: entities.StatusDefault, blocking: 1,
		},
		{
			name:   "an enumeration refuses a value outside its options",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyMode, Value: "explode"})},
			policy: policyMode, value: "skip", layer: entities.LayerPlugin, status: entities.StatusDefault, blocking: 1,
		},
		{
			name:   "an integer refuses a value above the maximum",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyLimit, Value: "11"})},
			policy: policyLimit, value: "3", layer: entities.LayerPlugin, status: entities.StatusDefault, blocking: 1,
		},
		{
			name:   "an integer refuses a value below the minimum",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyLimit, Value: "0"})},
			policy: policyLimit, value: "3", layer: entities.LayerPlugin, status: entities.StatusDefault, blocking: 1,
		},
		{
			name:   "an integer refuses text",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyLimit, Value: "many"})},
			policy: policyLimit, value: "3", layer: entities.LayerPlugin, status: entities.StatusDefault, blocking: 1,
		},
		{
			name:   "an integer accepts its bounds",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyLimit, Value: "10"})},
			policy: policyLimit, value: "10", layer: entities.LayerRepository, status: entities.StatusConfirmed, wantValid: true,
		},
		{
			name:   "a detected value does not change a protected policy and does not block",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyProtected, Value: "true", Status: entities.StatusDetected})},
			policy: policyProtected, value: "false", layer: entities.LayerPlugin, status: entities.StatusDefault, advisory: 1, wantValid: true,
		},
		{
			name:   "an inferred value does not change a protected policy",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyProtected, Value: "true", Status: entities.StatusInferred})},
			policy: policyProtected, value: "false", layer: entities.LayerPlugin, status: entities.StatusDefault, advisory: 1, wantValid: true,
		},
		{
			name:   "a confirmed value changes a protected policy",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyProtected, Value: "true", Status: entities.StatusConfirmed})},
			policy: policyProtected, value: "true", layer: entities.LayerRepository, status: entities.StatusConfirmed, wantValid: true,
		},
		{
			name:   "a status only assignment keeps the value and changes the status",
			layers: []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyMode, Value: "block", Status: entities.StatusUnresolved})},
			policy: policyMode, value: "skip", layer: entities.LayerPlugin, status: entities.StatusUnresolved, wantValid: true,
		},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			governance := policies.GovernanceCompiler{}.Compile(governanceDefinitions(), item.layers)
			effective := governance.Policies[item.policy]
			if effective.Value != item.value || effective.Layer != item.layer || effective.Status != item.status || effective.Locked != item.locked {
				t.Errorf("got value=%s layer=%s status=%s locked=%v, expected value=%s layer=%s status=%s locked=%v", effective.Value, effective.Layer, effective.Status, effective.Locked, item.value, item.layer, item.status, item.locked)
			}
			blocking := len(blockingConflicts(governance))
			if blocking != item.blocking || len(governance.Conflicts)-blocking != item.advisory {
				t.Errorf("got %d blocking and %d advisory conflicts, expected %d and %d: %+v", blocking, len(governance.Conflicts)-blocking, item.blocking, item.advisory, governance.Conflicts)
			}
			if governance.Valid() != (item.blocking == 0) {
				t.Errorf("valid=%v with %d blocking conflicts", governance.Valid(), item.blocking)
			}
		})
	}
}

// A lock must survive a later layer that merely restates the locked value: otherwise the
// layer after that one changes a policy the organization locked.
func TestGovernanceCompilerLockSurvivesRestatement(t *testing.T) {
	layers := []entities.GovernanceLayerDocument{
		layer(entities.LayerGlobal, entities.PolicyAssignment{ID: policyFlag, Value: "true", Locked: true}),
		layer(entities.LayerWorkspace, entities.PolicyAssignment{ID: policyFlag, Value: "true"}),
		layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyFlag, Value: "false"}),
	}
	governance := policies.GovernanceCompiler{}.Compile(governanceDefinitions(), layers)
	effective := governance.Policies[policyFlag]
	if effective.Value != "true" || !effective.Locked {
		t.Fatalf("the locked value was replaced: value=%s locked=%v layer=%s", effective.Value, effective.Locked, effective.Layer)
	}
	if len(blockingConflicts(governance)) != 1 {
		t.Fatalf("the repository layer must conflict with the lock, got %+v", governance.Conflicts)
	}
}

func TestGovernanceCompilerCatalogProblems(t *testing.T) {
	duplicated := append(governanceDefinitions(), entities.PolicyDefinition{ID: policyFlag, Type: entities.PolicyBoolean, Default: "true"})
	governance := policies.GovernanceCompiler{}.Compile(duplicated, nil)
	if governance.Valid() || governance.Policies[policyFlag].Value != "false" {
		t.Fatalf("a duplicated definition must block and keep the first definition, got valid=%v value=%s", governance.Valid(), governance.Policies[policyFlag].Value)
	}

	invalidDefault := []entities.PolicyDefinition{{ID: policyLimit, Type: entities.PolicyInteger, Default: "zero"}}
	if (policies.GovernanceCompiler{}).Compile(invalidDefault, nil).Valid() {
		t.Fatal("a default that the policy type refuses must block")
	}

	unknownType := []entities.PolicyDefinition{{ID: policyFlag, Type: entities.PolicyType("colour"), Default: "red"}}
	if (policies.GovernanceCompiler{}).Compile(unknownType, nil).Valid() {
		t.Fatal("a policy of an unknown type must block")
	}
}

func TestGovernanceCompilerProfileAndOrigin(t *testing.T) {
	profile := entities.GovernanceLayerDocument{Layer: entities.LayerProfile, Profile: "startup", Source: "governance/profiles/startup.xml", Assignments: []entities.PolicyAssignment{{ID: policyFlag, Value: "true"}, {ID: policyMode, Value: "ask", Origin: "owner", Decision: "DEC-001"}}}
	governance := policies.GovernanceCompiler{}.Compile(governanceDefinitions(), []entities.GovernanceLayerDocument{profile})
	if governance.Profile != "startup" {
		t.Fatalf("profile %q, expected startup", governance.Profile)
	}
	if governance.Policies[policyFlag].Origin != "governance/profiles/startup.xml" {
		t.Errorf("an assignment without origin takes the source of the layer, got %q", governance.Policies[policyFlag].Origin)
	}
	if governance.Policies[policyMode].Origin != "owner" || governance.Policies[policyMode].Decision != "DEC-001" {
		t.Errorf("origin and decision of the assignment are kept, got %+v", governance.Policies[policyMode])
	}
	if governance.Policies[policyMode].Definition.ID != policyMode {
		t.Errorf("the definition must survive an assignment, got %+v", governance.Policies[policyMode].Definition)
	}
}

func TestGovernanceCompilerHash(t *testing.T) {
	compiler := policies.GovernanceCompiler{}
	definitions := governanceDefinitions()
	reversed := []entities.PolicyDefinition{}
	for index := len(definitions) - 1; index >= 0; index-- {
		reversed = append(reversed, definitions[index])
	}
	base := compiler.Compile(definitions, nil)
	if base.Hash != compiler.Compile(reversed, nil).Hash {
		t.Fatal("the hash must not depend on the order of the catalog")
	}
	if base.Hash != compiler.Compile(definitions, nil).Hash {
		t.Fatal("the hash must be reproducible")
	}
	changed := compiler.Compile(definitions, []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyFlag, Value: "true"})})
	locked := compiler.Compile(definitions, []entities.GovernanceLayerDocument{layer(entities.LayerRepository, entities.PolicyAssignment{ID: policyFlag, Value: "true", Locked: true})})
	sameValueOtherLayer := compiler.Compile(definitions, []entities.GovernanceLayerDocument{layer(entities.LayerDemand, entities.PolicyAssignment{ID: policyFlag, Value: "true"})})
	hashes := map[string]bool{base.Hash: true, changed.Hash: true, locked.Hash: true, sameValueOtherLayer.Hash: true}
	if len(hashes) != 4 {
		t.Fatalf("value, lock and layer must each change the hash, got %d distinct hashes", len(hashes))
	}
}

func TestGovernanceCompilerValidValue(t *testing.T) {
	compiler := policies.GovernanceCompiler{}
	cases := []struct {
		name       string
		definition entities.PolicyDefinition
		value      string
		valid      bool
	}{
		{"boolean true", entities.PolicyDefinition{Type: entities.PolicyBoolean}, "true", true},
		{"boolean capitalized", entities.PolicyDefinition{Type: entities.PolicyBoolean}, "True", false},
		{"boolean empty", entities.PolicyDefinition{Type: entities.PolicyBoolean}, "", false},
		{"enum without options", entities.PolicyDefinition{Type: entities.PolicyEnum}, "anything", false},
		{"integer without bounds accepts negatives", entities.PolicyDefinition{Type: entities.PolicyInteger}, "-5", true},
		{"integer refuses a fraction", entities.PolicyDefinition{Type: entities.PolicyInteger}, "1.5", false},
		{"integer refuses surrounding space", entities.PolicyDefinition{Type: entities.PolicyInteger}, " 3", false},
		{"string accepts anything", entities.PolicyDefinition{Type: entities.PolicyString}, "", true},
		{"list accepts anything", entities.PolicyDefinition{Type: entities.PolicyList}, "a b", true},
		{"unknown type refuses everything", entities.PolicyDefinition{Type: entities.PolicyType("")}, "true", false},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if compiler.ValidValue(item.definition, item.value) != item.valid {
				t.Fatalf("ValidValue(%q) = %v, expected %v", item.value, !item.valid, item.valid)
			}
		})
	}
}
