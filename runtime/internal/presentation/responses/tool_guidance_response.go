package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// ToolRouteOptionResponse is one preferred capability and whether it resolves here.
type ToolRouteOptionResponse struct {
	Capability string `json:"capability"`
	Reason     string `json:"reason"`
	Resolved   bool   `json:"resolved"`
	Provider   string `json:"provider,omitempty"`
}

// ToolRouteResponse is the answer for one need.
type ToolRouteResponse struct {
	Need        string                    `json:"need"`
	Description string                    `json:"description"`
	Chosen      string                    `json:"chosen,omitempty"`
	Options     []ToolRouteOptionResponse `json:"options"`
	Fallback    string                    `json:"fallback"`
	UseFallback bool                      `json:"use_fallback"`
}

// ToolRoutesResponse is the answer for one need or for every need.
type ToolRoutesResponse struct {
	Routes []ToolRouteResponse `json:"routes"`
}

// Lines renders each need with the capability to use, or the fallback.
func (r ToolRoutesResponse) Lines() []string {
	lines := []string{}
	for _, route := range r.Routes {
		answer := "use " + route.Chosen
		if route.UseFallback {
			answer = "no capability resolves; " + route.Fallback
		}
		lines = append(lines, fmt.Sprintf("%-24s %s", route.Need, answer))
		for _, option := range route.Options {
			mark := "missing "
			if option.Resolved {
				mark = "resolved"
			}
			lines = append(lines, fmt.Sprintf("  %s %-24s %s %s", mark, option.Capability, option.Provider, option.Reason))
		}
	}
	return lines
}

// ToolRouteMapper builds the routing answer.
type ToolRouteMapper struct{}

// ToResponse maps the routes.
func (ToolRouteMapper) ToResponse(routes []entities.ToolRoute) ToolRoutesResponse {
	response := ToolRoutesResponse{Routes: make([]ToolRouteResponse, 0, len(routes))}
	for _, route := range routes {
		mapped := ToolRouteResponse{Need: route.Need.ID, Description: route.Need.Description, Chosen: route.Chosen, Fallback: route.Need.Fallback, UseFallback: route.Fallback, Options: make([]ToolRouteOptionResponse, 0, len(route.Options))}
		for _, option := range route.Options {
			mapped.Options = append(mapped.Options, ToolRouteOptionResponse{Capability: option.Capability, Reason: option.Reason, Resolved: option.Resolved, Provider: option.Provider})
		}
		response.Routes = append(response.Routes, mapped)
	}
	return response
}

// ToolCandidateResponse is a tool that could provide a capability.
type ToolCandidateResponse struct {
	Name         string `json:"name"`
	Kind         string `json:"kind"`
	Reason       string `json:"reason"`
	Installation string `json:"installation"`
}

// ToolRecommendationResponse is one recommendation and the findings that triggered it.
type ToolRecommendationResponse struct {
	ID         string                  `json:"id"`
	Capability string                  `json:"capability"`
	Reason     string                  `json:"reason"`
	Findings   []string                `json:"findings"`
	Candidates []ToolCandidateResponse `json:"candidates"`
}

// ToolRecommendationsResponse lists the recommendations. Nothing is installed.
type ToolRecommendationsResponse struct {
	Installation        string                       `json:"installation"`
	InstallationMeaning string                       `json:"installation_meaning"`
	Recommendations     []ToolRecommendationResponse `json:"recommendations"`
}

// Lines renders each recommendation with its candidates.
func (r ToolRecommendationsResponse) Lines() []string {
	lines := []string{fmt.Sprintf("recommendations: %d (nothing is installed by this command)", len(r.Recommendations)), "tools.installation: " + r.Installation + ", " + r.InstallationMeaning}
	for _, recommendation := range r.Recommendations {
		lines = append(lines, recommendation.ID+" for "+recommendation.Capability+": "+recommendation.Reason, "  because of "+strings.Join(recommendation.Findings, " "))
		for _, candidate := range recommendation.Candidates {
			lines = append(lines, fmt.Sprintf("  %-6s %s: %s (installation: %s)", candidate.Kind, candidate.Name, candidate.Reason, candidate.Installation))
		}
	}
	return lines
}

// nativeCandidate is a candidate the harness already offers, so nothing is installed for it.
const (
	nativeCandidate = "native"
	noInstallation  = "none"
)

// installationMeanings says what each value of tools.installation asks of an agent.
var installationMeanings = map[string]string{
	"never":           "the agent never installs a tool; the person does",
	"approval":        "the agent installs a tool only after the person approves it and its source",
	"trusted-sources": "the agent installs from the sources the project trusts and asks for any other",
}

func candidateInstallation(candidate entities.ToolCandidate, installation string) string {
	if candidate.Kind == nativeCandidate {
		return noInstallation
	}
	return installation
}

// ToolRecommendationMapper builds the list of recommendations.
type ToolRecommendationMapper struct{}

// ToResponse maps the matches.
func (ToolRecommendationMapper) ToResponse(report entities.ToolRecommendationReport) ToolRecommendationsResponse {
	response := ToolRecommendationsResponse{Installation: report.Installation, InstallationMeaning: installationMeanings[report.Installation], Recommendations: make([]ToolRecommendationResponse, 0, len(report.Matches))}
	for _, match := range report.Matches {
		recommendation := match.Recommendation
		mapped := ToolRecommendationResponse{ID: recommendation.ID, Capability: recommendation.Capability, Reason: recommendation.Reason, Findings: append([]string{}, match.Findings...), Candidates: make([]ToolCandidateResponse, 0, len(recommendation.Candidates))}
		for _, candidate := range recommendation.Candidates {
			mapped.Candidates = append(mapped.Candidates, ToolCandidateResponse{Name: candidate.Name, Kind: candidate.Kind, Reason: candidate.Reason, Installation: candidateInstallation(candidate, report.Installation)})
		}
		response.Recommendations = append(response.Recommendations, mapped)
	}
	return response
}
