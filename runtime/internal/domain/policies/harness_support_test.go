package policies

import (
	"reflect"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

func TestHarnessSupportJoinsTheAdapterWithWhatDiscoveryRecorded(t *testing.T) {
	adapter := entities.Adapter{
		Harness: "codex", Name: "Codex", Level: "L4", Verification: "documentation-only",
		Capabilities: []entities.AdapterCapability{{ID: "skills", Supported: true}, {ID: "central-agent"}, {ID: "mcp", Supported: true}},
		Limitations:  []string{"hooks on Windows are unverified"},
	}
	record := entities.DiscoveryRecord{Findings: []entities.DiscoveryFinding{
		{ID: "harness.configuration.codex", Domain: "harness", Status: "detected"},
		{ID: "harness.cli.codex", Domain: "harness", Status: "detected", Version: "0.167.1"},
		{ID: "harness.cli.grok-codex", Domain: "harness", Status: "detected", Version: "9.9.9"},
	}}
	support := HarnessSupportOf(adapter, record)
	if !support.Detected || support.Version != "0.167.1" {
		t.Fatalf("detected %v, version %q", support.Detected, support.Version)
	}
	if !reflect.DeepEqual(support.Supported, []string{"skills", "mcp"}) || !reflect.DeepEqual(support.Unsupported, []string{"central-agent"}) {
		t.Fatalf("supported %v, unsupported %v", support.Supported, support.Unsupported)
	}
	if support.Level != "L4" || support.Verification != "documentation-only" || len(support.Limitations) != 1 {
		t.Fatalf("the adapter was not carried: %+v", support)
	}
}

func TestHarnessSupportDetectsNothingWithoutAFindingOfItsOwn(t *testing.T) {
	adapter := entities.Adapter{Harness: "openclaw"}
	records := map[string]entities.DiscoveryRecord{
		"no record":          {},
		"another harness":    {Findings: []entities.DiscoveryFinding{{ID: "harness.cli.claude-code", Domain: "harness", Status: "detected"}}},
		"another domain":     {Findings: []entities.DiscoveryFinding{{ID: "agents.installed.openclaw", Domain: "agents", Status: "detected"}}},
		"looked for, absent": {Findings: []entities.DiscoveryFinding{{ID: "harness.cli.openclaw", Domain: "harness", Status: "absent"}}},
	}
	for name, record := range records {
		if HarnessSupportOf(adapter, record).Detected {
			t.Fatalf("%s: the harness must not count as detected", name)
		}
	}
}
