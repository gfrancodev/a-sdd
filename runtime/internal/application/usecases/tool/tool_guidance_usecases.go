package tool

import (
	"context"
	"regexp"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	eventToolUnavailable     = "tool.unavailable"
	eventToolRecommended     = "tool.recommended"
	policyRecommendations    = "tools.recommendations.enabled"
	policyInstallation       = "tools.installation"
	defaultInstallation      = "approval"
	disabledValue            = "false"
	payloadNeed              = "need"
	payloadCapabilities      = "capabilities"
	payloadRecommendations   = "recommendations"
	projectDiscoveryRecord   = "project"
	providerReferenceDivider = ":"
)

// RouteToolUseCase answers which capability serves a need in this project, in the order the
// routing registry prefers, and falls back to the instruction of the need when none resolves.
type RouteToolUseCase struct {
	guidance     interfaces.ToolGuidanceRepository
	capabilities *services.CapabilityService
	hooks        *services.HookService
}

// NewRouteToolUseCase creates the use case.
func NewRouteToolUseCase(guidance interfaces.ToolGuidanceRepository, capabilities *services.CapabilityService, hooks *services.HookService) *RouteToolUseCase {
	return &RouteToolUseCase{guidance: guidance, capabilities: capabilities, hooks: hooks}
}

// Execute routes one need, or every need when none is named.
func (u *RouteToolUseCase) Execute(ctx context.Context, need string) ([]entities.ToolRoute, error) {
	needs, err := u.needs(ctx, need)
	if err != nil {
		return nil, err
	}
	routes, err := u.route(ctx, needs)
	if err != nil {
		return nil, err
	}
	return routes, u.announce(ctx, need, routes)
}

func (u *RouteToolUseCase) needs(ctx context.Context, need string) ([]entities.ToolNeed, error) {
	needs, err := u.guidance.Needs(ctx)
	if err != nil || need == "" {
		return needs, err
	}
	for _, candidate := range needs {
		if candidate.ID == need {
			return []entities.ToolNeed{candidate}, nil
		}
	}
	return nil, domainerrors.New(domainerrors.ToolNeedUnknown, need)
}

func (u *RouteToolUseCase) route(ctx context.Context, needs []entities.ToolNeed) ([]entities.ToolRoute, error) {
	routes := make([]entities.ToolRoute, 0, len(needs))
	for _, need := range needs {
		route := entities.ToolRoute{Need: need}
		for _, preference := range need.Prefer {
			option, err := u.option(ctx, preference)
			if err != nil {
				return nil, err
			}
			route.Options = append(route.Options, option)
			if option.Resolved && route.Chosen == "" {
				route.Chosen = option.Capability
			}
		}
		route.Fallback = route.Chosen == ""
		routes = append(routes, route)
	}
	return routes, nil
}

// option resolves one preference. A capability the catalog does not hold is reported as not resolved.
func (u *RouteToolUseCase) option(ctx context.Context, preference entities.ToolPreference) (entities.ToolRouteOption, error) {
	option := entities.ToolRouteOption{Capability: preference.Capability, Reason: preference.Reason}
	_, provider, resolved, err := u.capabilities.Resolve(ctx, preference.Capability)
	if domainerrors.Is(err, domainerrors.CapabilityUnknown) {
		return option, nil
	}
	if err != nil {
		return option, err
	}
	option.Resolved = resolved
	if resolved {
		option.Provider = providerName(provider)
	}
	return option, nil
}

// announce emits tool.unavailable for a named need that only the fallback serves.
func (u *RouteToolUseCase) announce(ctx context.Context, need string, routes []entities.ToolRoute) error {
	if need == "" || len(routes) != 1 || !routes[0].Fallback {
		return nil
	}
	capabilities := make([]string, 0, len(routes[0].Options))
	for _, option := range routes[0].Options {
		capabilities = append(capabilities, option.Capability)
	}
	_, err := u.hooks.Emit(ctx, eventToolUnavailable, entities.ScopeContext{}, map[string]string{payloadNeed: need, payloadCapabilities: strings.Join(capabilities, " ")})
	return err
}

// RecommendToolsUseCase suggests tools for capabilities the project would use but cannot perform.
// It only recommends: installing is a decision of the person under tools.installation.
type RecommendToolsUseCase struct {
	guidance     interfaces.ToolGuidanceRepository
	records      interfaces.DiscoveryRecords
	capabilities *services.CapabilityService
	governance   *services.GovernanceService
	hooks        *services.HookService
}

// NewRecommendToolsUseCase creates the use case.
func NewRecommendToolsUseCase(guidance interfaces.ToolGuidanceRepository, records interfaces.DiscoveryRecords, capabilities *services.CapabilityService, governance *services.GovernanceService, hooks *services.HookService) *RecommendToolsUseCase {
	return &RecommendToolsUseCase{guidance: guidance, records: records, capabilities: capabilities, governance: governance, hooks: hooks}
}

// recommendationSettings are the two policies that shape a recommendation.
type recommendationSettings struct {
	enabled      bool
	installation string
}

// Execute returns the recommendations the findings trigger for capabilities that do not resolve,
// with the installation policy an agent must follow for each of them.
func (u *RecommendToolsUseCase) Execute(ctx context.Context) (entities.ToolRecommendationReport, error) {
	settings, err := u.settings(ctx)
	if err != nil || !settings.enabled {
		return entities.ToolRecommendationReport{Installation: settings.installation, Matches: []entities.ToolRecommendationMatch{}}, err
	}
	findings, err := u.findings(ctx)
	if err != nil {
		return entities.ToolRecommendationReport{}, err
	}
	matches, err := u.match(ctx, findings)
	if err != nil {
		return entities.ToolRecommendationReport{}, err
	}
	return entities.ToolRecommendationReport{Installation: settings.installation, Matches: matches}, u.announce(ctx, matches)
}

func (u *RecommendToolsUseCase) settings(ctx context.Context) (recommendationSettings, error) {
	governance, err := u.governance.Effective(ctx, "")
	if err != nil {
		return recommendationSettings{installation: defaultInstallation}, err
	}
	settings := recommendationSettings{enabled: true, installation: defaultInstallation}
	if value, found := governance.Value(policyRecommendations); found && value == disabledValue {
		settings.enabled = false
	}
	if value, found := governance.Value(policyInstallation); found && value != "" {
		settings.installation = value
	}
	return settings, nil
}

func (u *RecommendToolsUseCase) findings(ctx context.Context) ([]string, error) {
	record, _, err := u.records.Record(ctx, entities.DiscoveryScopeProject, projectDiscoveryRecord)
	if err != nil {
		return nil, err
	}
	identifiers := []string{}
	for _, finding := range record.Findings {
		if finding.Status == entities.DiscoveryStatusDetected {
			identifiers = append(identifiers, finding.ID)
		}
	}
	return identifiers, nil
}

func (u *RecommendToolsUseCase) match(ctx context.Context, findings []string) ([]entities.ToolRecommendationMatch, error) {
	recommendations, err := u.guidance.Recommendations(ctx)
	if err != nil {
		return nil, err
	}
	matches := []entities.ToolRecommendationMatch{}
	for _, recommendation := range recommendations {
		triggered := triggeredBy(recommendation, findings)
		if len(triggered) == 0 || u.resolved(ctx, recommendation.Capability) {
			continue
		}
		matches = append(matches, entities.ToolRecommendationMatch{Recommendation: recommendation, Findings: triggered})
	}
	return matches, nil
}

func (u *RecommendToolsUseCase) resolved(ctx context.Context, capability string) bool {
	_, _, resolved, err := u.capabilities.Resolve(ctx, capability)
	return err == nil && resolved
}

func (u *RecommendToolsUseCase) announce(ctx context.Context, matches []entities.ToolRecommendationMatch) error {
	if len(matches) == 0 {
		return nil
	}
	identifiers := make([]string, 0, len(matches))
	for _, match := range matches {
		identifiers = append(identifiers, match.Recommendation.ID)
	}
	_, err := u.hooks.Emit(ctx, eventToolRecommended, entities.ScopeContext{}, map[string]string{payloadRecommendations: strings.Join(identifiers, " ")})
	return err
}

// triggeredBy returns the findings that match a pattern of the recommendation. Patterns were checked when read.
func triggeredBy(recommendation entities.ToolRecommendation, findings []string) []string {
	triggered := []string{}
	for _, pattern := range recommendation.WhenFindings {
		compiled := regexp.MustCompile(pattern)
		for _, finding := range findings {
			if compiled.MatchString(finding) {
				triggered = append(triggered, finding)
			}
		}
	}
	return triggered
}

func providerName(provider entities.Provider) string {
	if len(provider.Command) > 0 {
		return provider.Type + providerReferenceDivider + provider.Command[0]
	}
	return provider.Type + providerReferenceDivider + provider.Reference
}
