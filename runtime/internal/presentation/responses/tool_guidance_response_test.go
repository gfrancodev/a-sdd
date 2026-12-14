package responses

import (
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

func TestRecommendationStatesWhatInstallingNeeds(t *testing.T) {
	report := entities.ToolRecommendationReport{Installation: "approval", Matches: []entities.ToolRecommendationMatch{{
		Recommendation: entities.ToolRecommendation{ID: "browser-debugging", Capability: "browser.automation", Reason: "no browser", Candidates: []entities.ToolCandidate{
			{Name: "Browser tool of the harness", Kind: "native", Reason: "already there"},
			{Name: "Playwright", Kind: "cli", Reason: "repeatable scenarios"},
		}},
		Findings: []string{"project.framework.react"},
	}}}
	response := ToolRecommendationMapper{}.ToResponse(report)
	if response.Installation != "approval" || response.InstallationMeaning == "" {
		t.Fatalf("installation = %q, meaning %q", response.Installation, response.InstallationMeaning)
	}
	candidates := response.Recommendations[0].Candidates
	if candidates[0].Installation != "none" || candidates[1].Installation != "approval" {
		t.Fatalf("candidate installation = %q, %q", candidates[0].Installation, candidates[1].Installation)
	}
	text := strings.Join(response.Lines(), "\n")
	if !strings.Contains(text, "tools.installation: approval") || !strings.Contains(text, "Playwright: repeatable scenarios (installation: approval)") {
		t.Fatalf("the text does not state the approval:\n%s", text)
	}
}
