package xmlstore

import (
	"encoding/xml"
	"os"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

func TestStudioDocumentsAreRecognizedByTheArtifactRegistry(t *testing.T) {
	content, err := os.ReadFile("../../../../registries/artifacts.xml")
	if err != nil {
		t.Fatalf("read the registry: %v", err)
	}
	model := &studioArtifactsModel{}
	if err := xml.Unmarshal(content, model); err != nil {
		t.Fatalf("decode the registry: %v", err)
	}
	artifacts := studioArtifactsFrom(model)
	cases := []struct {
		path, root, artifact string
	}{
		{"project.xml", "project", "project-record"},
		{"demands/DEMAND-001/demand.xml", "demand", "demand-record"},
		{"demands/DEMAND-001/tasks/TASK-002/spec.xml", "specification", "task-specification"},
		{"demands/DEMAND-001/master.xml", "specification", "master-specification"},
		{"discovery/project.xml", "discovery", "discovery-findings"},
		{"discovery/fingerprints.xml", "fingerprints", "discovery-fingerprints"},
		{"demands/DEMAND-001/demand.xml", "task-graph", ""},
		{"demands/DEMAND-001/extra/demand.xml", "demand", ""},
		{"notes.xml", "notes", ""},
	}
	for _, item := range cases {
		got := studioArtifactOf(artifacts, entities.StudioDocument{Path: item.path, Root: item.root})
		if got != item.artifact {
			t.Fatalf("%s with root %s: artifact %q, expected %q", item.path, item.root, got, item.artifact)
		}
	}
}
