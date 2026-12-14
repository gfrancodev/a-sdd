package composition

import (
	"os"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/evaluation"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/resources"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/system"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

const evaluationEmbeddedOrigin = "embedded"

// EvaluationUseCases are the use cases of the evaluation context.
type EvaluationUseCases struct {
	List *evaluation.ListEvaluationsUseCase
	Run  *evaluation.RunEvaluationUseCase
}

// Evaluation builds the use cases of the evaluation context. The scenarios run this same binary,
// with the same plugin sources, on disposable copies of the fixtures.
func (c *Container) Evaluation() EvaluationUseCases {
	executable, err := os.Executable()
	if err != nil {
		executable = os.Args[0]
	}
	pluginRoot := c.PluginRoot
	if c.Resources.Origin() == evaluationEmbeddedOrigin {
		pluginRoot = ""
	}
	repository := xmlstore.NewEvaluationRepository(c.Resources, resources.NewOperatingSystemFileReader(), resources.NewEvaluationReportFile())
	sandbox := system.NewEvaluationSandbox(c.Resources, c.Kernel.Runner, executable, pluginRoot)
	return EvaluationUseCases{
		List: evaluation.NewListEvaluationsUseCase(repository),
		Run:  evaluation.NewRunEvaluationUseCase(repository, c.Kernel.Runner, services.NewEvaluationPlayer(sandbox)),
	}
}
