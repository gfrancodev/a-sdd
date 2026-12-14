package composition

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/debugging"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/network"
	networkstore "github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/network"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/resources"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

// NetworkUseCases are the use cases of HTTP Archive analysis.
type NetworkUseCases struct {
	Import  *network.ImportCaptureUseCase
	List    *network.ListCapturesUseCase
	Analyze *network.AnalyzeCaptureUseCase
	Query   *network.QueryCaptureUseCase
	Compare *network.CompareCapturesUseCase
	Remove  *network.RemoveCaptureUseCase
	Inspect *network.InspectRequestUseCase
	Show    *network.ShowCaptureUseCase
}

// Network builds the use cases of HTTP Archive analysis over the local store of the project.
func (c *Container) Network() NetworkUseCases {
	captures := networkstore.NewCaptureRepository(c.Project, networkstore.NewArchiveCodec())
	rules := xmlstore.NewAnomalyRuleRepository(c.Resources)
	return NetworkUseCases{
		Import:  network.NewImportCaptureUseCase(c.Kernel.Documents, resources.NewOperatingSystemFileReader(), networkstore.NewArchiveCodec(), captures, c.Kernel.Evidence, c.Kernel.Governance, c.Kernel.Hooks, c.Kernel.Clock),
		List:    network.NewListCapturesUseCase(captures),
		Analyze: network.NewAnalyzeCaptureUseCase(captures, rules),
		Query:   network.NewQueryCaptureUseCase(captures),
		Compare: network.NewCompareCapturesUseCase(captures, rules),
		Remove:  network.NewRemoveCaptureUseCase(captures),
		Inspect: network.NewInspectRequestUseCase(captures),
		Show:    network.NewShowCaptureUseCase(captures),
	}
}

// DebuggingUseCases are the use cases of hypothesis-driven debug sessions.
type DebuggingUseCases struct {
	Start      *debugging.StartDebugSessionUseCase
	Change     *debugging.ChangeDebugSessionUseCase
	List       *debugging.ListDebugSessionsUseCase
	Show       *debugging.ShowDebugSessionUseCase
	Strategies *debugging.ListDebugStrategiesUseCase
}

// Debugging builds the use cases of debug sessions. A step may cite runtime evidence or an imported capture.
func (c *Container) Debugging() DebuggingUseCases {
	catalog := xmlstore.NewDebugCatalogRepository(c.Resources)
	sessions := xmlstore.NewDebugSessionRepository(c.Project, c.Engine, c.SchemaCatalog)
	captures := networkstore.NewCaptureRepository(c.Project, networkstore.NewArchiveCodec())
	keeper := debugging.NewSessionKeeper(c.Kernel.Documents, c.Kernel.Flow, sessions, c.Kernel.Store, captures, c.Kernel.Evidence, c.Kernel.Hooks)
	return DebuggingUseCases{
		Start:      debugging.NewStartDebugSessionUseCase(keeper, catalog, c.Kernel.Clock),
		Change:     debugging.NewChangeDebugSessionUseCase(keeper, c.Kernel.Governance, c.Kernel.Clock),
		List:       debugging.NewListDebugSessionsUseCase(keeper),
		Show:       debugging.NewShowDebugSessionUseCase(keeper, catalog),
		Strategies: debugging.NewListDebugStrategiesUseCase(catalog),
	}
}
