package xmlstore

import (
	"context"
	"encoding/xml"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	toolRoutingPath     = "registries/tool-routing.xml"
	recommendationsPath = "discovery/recommendations.xml"
)

type toolRoutingModel struct {
	modelMarker
	XMLName xml.Name `xml:"tool-routing"`
	Needs   []struct {
		ID          string `xml:"id,attr"`
		Description string `xml:"description"`
		Prefer      []struct {
			Capability string `xml:"capability,attr"`
			Reason     string `xml:",chardata"`
		} `xml:"prefer"`
		Fallback string `xml:"fallback"`
	} `xml:"need"`
}

type recommendationsModel struct {
	modelMarker
	XMLName         xml.Name `xml:"recommendations"`
	Recommendations []struct {
		ID           string   `xml:"id,attr"`
		Capability   string   `xml:"capability,attr"`
		WhenFindings []string `xml:"when-finding"`
		Reason       string   `xml:"reason"`
		Candidates   []struct {
			Name   string `xml:"name,attr"`
			Kind   string `xml:"kind,attr"`
			Reason string `xml:",chardata"`
		} `xml:"candidate"`
	} `xml:"recommendation"`
}

// ToolGuidanceRepository reads the routing registry and the recommendations from the plugin sources.
type ToolGuidanceRepository struct {
	resources interfaces.ResourceStore
}

// NewToolGuidanceRepository creates the repository.
func NewToolGuidanceRepository(resources interfaces.ResourceStore) *ToolGuidanceRepository {
	return &ToolGuidanceRepository{resources: resources}
}

// Needs returns the needs in the order they are declared.
func (r *ToolGuidanceRepository) Needs(ctx context.Context) ([]entities.ToolNeed, error) {
	model := &toolRoutingModel{}
	if err := decodeResource(ctx, r.resources, toolRoutingPath, model); err != nil {
		return nil, err
	}
	needs := []entities.ToolNeed{}
	for _, declared := range model.Needs {
		need := entities.ToolNeed{ID: declared.ID, Description: clean(declared.Description), Fallback: clean(declared.Fallback)}
		for _, preference := range declared.Prefer {
			need.Prefer = append(need.Prefer, entities.ToolPreference{Capability: preference.Capability, Reason: clean(preference.Reason)})
		}
		needs = append(needs, need)
	}
	return needs, nil
}

// Recommendations returns the recommendations in the order they are declared. A pattern that is not RE2 is an error.
func (r *ToolGuidanceRepository) Recommendations(ctx context.Context) ([]entities.ToolRecommendation, error) {
	model := &recommendationsModel{}
	if err := decodeResource(ctx, r.resources, recommendationsPath, model); err != nil {
		return nil, err
	}
	recommendations := []entities.ToolRecommendation{}
	for _, declared := range model.Recommendations {
		recommendation := entities.ToolRecommendation{ID: declared.ID, Capability: declared.Capability, Reason: clean(declared.Reason)}
		for _, pattern := range declared.WhenFindings {
			trimmed := strings.TrimSpace(pattern)
			if err := policies.CompilePattern(trimmed); err != nil {
				return nil, domainerrors.Wrap(domainerrors.DocumentInvalid, err, recommendationsPath+": "+declared.ID)
			}
			recommendation.WhenFindings = append(recommendation.WhenFindings, trimmed)
		}
		for _, candidate := range declared.Candidates {
			recommendation.Candidates = append(recommendation.Candidates, entities.ToolCandidate{Name: candidate.Name, Kind: candidate.Kind, Reason: clean(candidate.Reason)})
		}
		recommendations = append(recommendations, recommendation)
	}
	return recommendations, nil
}
