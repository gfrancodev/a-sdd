package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// NetworkArchiveCodec reads and writes HTTP Archive 1.2 documents.
type NetworkArchiveCodec interface {
	// Decode validates an archive and returns its pages and requests.
	Decode(content []byte) (entities.NetworkCapture, error)
	// Encode writes a capture back as an archive that browsers and Playwright read.
	Encode(capture entities.NetworkCapture) ([]byte, error)
}

// NetworkCaptureRepository keeps the sanitized captures of the project, outside version control.
type NetworkCaptureRepository interface {
	// NextID returns the identifier the next capture takes.
	NextID(ctx context.Context) (string, error)
	// Save stores a sanitized capture and its record, and returns the record with its path.
	Save(ctx context.Context, capture entities.NetworkCapture, record entities.NetworkCaptureRecord) (entities.NetworkCaptureRecord, error)
	// Capture reads a stored capture and its record.
	Capture(ctx context.Context, id string) (entities.NetworkCapture, entities.NetworkCaptureRecord, error)
	// Records lists the stored captures, oldest first.
	Records(ctx context.Context) ([]entities.NetworkCaptureRecord, error)
	// Remove deletes a capture and its record.
	Remove(ctx context.Context, id string) error
}

// AnomalyRuleRepository reads the anomaly rules of HTTP Archive analysis.
type AnomalyRuleRepository interface {
	// AnomalyRules returns the rules in the order they are declared.
	AnomalyRules(ctx context.Context) ([]entities.AnomalyRule, error)
}

// DebugCatalogRepository reads the debugging strategies and prohibitions of the protocol.
type DebugCatalogRepository interface {
	// DebugCatalog returns the strategies in the order they are declared.
	DebugCatalog(ctx context.Context) (entities.DebugCatalog, error)
}

// DebugSessionRepository keeps the debug sessions of a demand as documents of the project.
type DebugSessionRepository interface {
	// NextID returns the identifier the next session of the demand takes.
	NextID(ctx context.Context, demand string) (string, error)
	// Save validates the session against its schema and writes it.
	Save(ctx context.Context, session entities.DebugSession) (string, error)
	// Session reads a session of a demand.
	Session(ctx context.Context, demand string, id string) (entities.DebugSession, error)
	// Sessions lists the sessions of a demand, oldest first.
	Sessions(ctx context.Context, demand string) ([]entities.DebugSession, error)
}

// ToolGuidanceRepository reads the routing of needs and the recommendations of tools.
type ToolGuidanceRepository interface {
	// Needs returns the needs of registries/tool-routing.xml in the order they are declared.
	Needs(ctx context.Context) ([]entities.ToolNeed, error)
	// Recommendations returns the recommendations of discovery/recommendations.xml.
	Recommendations(ctx context.Context) ([]entities.ToolRecommendation, error)
}

// FailureInvestigator opens the debug session of a failed verification when governance asks
// for one, and returns its identifier, or an empty identifier when none is needed.
type FailureInvestigator interface {
	Execute(ctx context.Context, request entities.InvestigationRequest) (string, error)
}
