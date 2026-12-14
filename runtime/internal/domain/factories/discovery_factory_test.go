package factories_test

import (
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
)

func TestDiscoveryFactoryBuildsTheProjectRecord(t *testing.T) {
	factory := factories.DiscoveryFactory{}
	record := factory.NewProject("  My Shop API 2 ", "startup", true, "2026-12-14T00:00:00Z")
	expected := entities.ProjectRecord{ID: "my-shop-api-2", Name: "My Shop API 2", Protocol: "1.0", Profile: "startup", State: "uninitialized", InitializedAt: "2026-12-14T00:00:00Z", VCS: "git"}
	if record != expected {
		t.Fatalf("got %+v, expected %+v", record, expected)
	}
	plain := factory.NewProject(" ... ", "personal", false, "2026-12-14T00:00:00Z")
	if plain.ID != "project" || plain.Name != "..." || plain.VCS != "none" {
		t.Fatalf("a name without letters falls back to a valid identifier, got %+v", plain)
	}
	if empty := factory.NewProject("", "personal", false, ""); empty.ID != "project" || empty.Name != "project" {
		t.Fatalf("an empty name falls back to the identifier, got %+v", empty)
	}
}

func TestDiscoveryFactoryBuildsARecordedFinding(t *testing.T) {
	factory := factories.DiscoveryFactory{}
	finding, err := factory.NewRecordedFinding(factories.DiscoveryRecordedFinding{Subject: "testing.framework", Value: "  table driven\n tests ", Evidence: []string{" calc_test.go uses t.Run ", "  "}, Paths: []string{"calc_test.go", ""}})
	if err != nil {
		t.Fatalf("a finding with a subject, a value and evidence is accepted: %v", err)
	}
	if finding.ID != "testing.framework" || finding.Domain != "testing" || finding.Detector != "agent" || finding.Status != "inferred" || finding.Confidence != "medium" || finding.Strategy != "none" || finding.Description != "table driven tests" {
		t.Fatalf("an agent finding is inferred, medium by default and names the agent, got %+v", finding)
	}
	if len(finding.Sources) != 2 || finding.Sources[0].Text != "calc_test.go uses t.Run" || finding.Sources[1].Path != "calc_test.go" {
		t.Fatalf("the evidence says what was seen and where, got %+v", finding.Sources)
	}
	chosen, err := factory.NewRecordedFinding(factories.DiscoveryRecordedFinding{Subject: "ci", Value: "x", Confidence: "high", Strategy: "improve", Paths: []string{"ci.yml"}})
	if err != nil || chosen.Confidence != "high" || chosen.Strategy != "improve" || chosen.Status != "inferred" || chosen.Domain != "ci" {
		t.Fatalf("a high confidence stated by an agent is still inferred, got %+v and %v", chosen, err)
	}
	refused := []factories.DiscoveryRecordedFinding{
		{Subject: "Testing Framework", Value: "x", Evidence: []string{"seen"}},
		{Subject: "testing.framework", Value: "  ", Evidence: []string{"seen"}},
		{Subject: "testing.framework", Value: "x", Evidence: []string{"seen"}, Confidence: "certain"},
		{Subject: "testing.framework", Value: "x", Evidence: []string{"seen"}, Strategy: "replace"},
		{Subject: "testing.framework", Value: "x", Evidence: []string{" "}},
	}
	for _, input := range refused {
		_, err := factory.NewRecordedFinding(input)
		if err == nil || domainerrors.From(err).Definition().Identifier != domainerrors.DiscoveryFindingInvalid {
			t.Errorf("%+v must be refused as an invalid finding, got %v", input, err)
		}
	}
}
