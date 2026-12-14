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

const anomalyRulesPath = "protocol/debugging/har-anomalies.xml"

type anomalyMatchModel struct {
	Method          string `xml:"method,attr"`
	StatusMinimum   *int   `xml:"status-min,attr"`
	StatusMaximum   *int   `xml:"status-max,attr"`
	Failed          *bool  `xml:"failed,attr"`
	MinimumDuration *int   `xml:"min-duration-ms,attr"`
	MinimumWait     *int   `xml:"min-wait-ms,attr"`
	MinimumSize     *int64 `xml:"min-size-bytes,attr"`
	ResourceType    string `xml:"resource-type,attr"`
	URLPattern      string `xml:"url-pattern,attr"`
	HeadersAbsent   string `xml:"response-header-absent,attr"`
	HeadersPresent  string `xml:"response-header-present,attr"`
	BodyPattern     string `xml:"response-body-pattern,attr"`
	CrossOrigin     *bool  `xml:"cross-origin,attr"`
}

type anomalyOverlapModel struct {
	Method string `xml:"method,attr"`
}

type anomalyMinimumModel struct {
	Minimum int `xml:"min,attr"`
}

type anomalyRulesModel struct {
	modelMarker
	XMLName xml.Name `xml:"har-anomalies"`
	Rules   []struct {
		ID            string               `xml:"id,attr"`
		Category      string               `xml:"category,attr"`
		Severity      string               `xml:"severity,attr"`
		Description   string               `xml:"description"`
		Match         *anomalyMatchModel   `xml:"match"`
		Repeat        *anomalyMinimumModel `xml:"repeat"`
		RedirectChain *anomalyMinimumModel `xml:"redirect-chain"`
		Overlap       *anomalyOverlapModel `xml:"overlap"`
	} `xml:"anomaly-rule"`
}

// AnomalyRuleRepository reads protocol/debugging/har-anomalies.xml from the plugin sources.
type AnomalyRuleRepository struct {
	resources interfaces.ResourceStore
}

// NewAnomalyRuleRepository creates the repository.
func NewAnomalyRuleRepository(resources interfaces.ResourceStore) *AnomalyRuleRepository {
	return &AnomalyRuleRepository{resources: resources}
}

// AnomalyRules returns the rules in the order they are declared. A pattern that is not RE2 is an error.
func (r *AnomalyRuleRepository) AnomalyRules(ctx context.Context) ([]entities.AnomalyRule, error) {
	model := &anomalyRulesModel{}
	if err := decodeResource(ctx, r.resources, anomalyRulesPath, model); err != nil {
		return nil, err
	}
	rules := []entities.AnomalyRule{}
	for _, declared := range model.Rules {
		rule := entities.AnomalyRule{ID: declared.ID, Category: declared.Category, Severity: declared.Severity, Description: clean(declared.Description)}
		rule = anomalyCondition(rule, declared.Match, declared.Repeat, declared.RedirectChain, declared.Overlap)
		if err := checkAnomalyPatterns(rule); err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func anomalyCondition(rule entities.AnomalyRule, match *anomalyMatchModel, repeat *anomalyMinimumModel, chain *anomalyMinimumModel, overlap *anomalyOverlapModel) entities.AnomalyRule {
	if repeat != nil {
		rule.Kind, rule.Minimum = entities.AnomalyKindRepeat, repeat.Minimum
		return rule
	}
	if chain != nil {
		rule.Kind, rule.Minimum = entities.AnomalyKindRedirectChain, chain.Minimum
		return rule
	}
	if overlap != nil {
		rule.Kind, rule.Methods = entities.AnomalyKindOverlap, strings.Fields(overlap.Method)
		return rule
	}
	rule.Kind = entities.AnomalyKindMatch
	if match != nil {
		rule.Match = anomalyMatch(*match)
	}
	return rule
}

func anomalyMatch(model anomalyMatchModel) entities.RequestMatch {
	return entities.RequestMatch{
		Methods: strings.Fields(model.Method), StatusMinimum: model.StatusMinimum, StatusMaximum: model.StatusMaximum,
		Failed: model.Failed, MinimumDuration: milliseconds(model.MinimumDuration), MinimumWait: milliseconds(model.MinimumWait),
		MinimumSize: model.MinimumSize, ResourceTypes: strings.Fields(model.ResourceType), URLPattern: model.URLPattern,
		ResponseHeadersAbsent: strings.Fields(model.HeadersAbsent), ResponseHeadersPresent: strings.Fields(model.HeadersPresent),
		ResponseBodyPattern: model.BodyPattern, CrossOrigin: model.CrossOrigin,
	}
}

func milliseconds(value *int) *float64 {
	if value == nil {
		return nil
	}
	converted := float64(*value)
	return &converted
}

func checkAnomalyPatterns(rule entities.AnomalyRule) error {
	for _, pattern := range []string{rule.Match.URLPattern, rule.Match.ResponseBodyPattern} {
		if err := policies.CompilePattern(pattern); err != nil {
			return domainerrors.Wrap(domainerrors.DocumentInvalid, err, anomalyRulesPath+": "+rule.ID)
		}
	}
	return nil
}
