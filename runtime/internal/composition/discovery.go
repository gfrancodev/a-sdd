package composition

import (
	"context"
	"os"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/discovery"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	adapterinfrastructure "github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/adapter"
	infrastructurediscovery "github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/discovery"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

const discoveryRequiredToolsProbe = "required-tools-available"

// DiscoveryUseCases are the use cases of discovery, initialization, diagnosis and drift.
type DiscoveryUseCases struct {
	Discover   *discovery.DiscoverUseCase
	Record     *discovery.RecordFindingUseCase
	Initialize *discovery.InitializeProjectUseCase
	Diagnose   *discovery.DiagnoseUseCase
	Drift      *discovery.DetectDriftUseCase
}

// discoveryAssembly holds the collaborators the discovery use cases share.
type discoveryAssembly struct {
	catalog      *xmlstore.DiscoveryCatalog
	records      *xmlstore.DiscoveryStore
	fingerprints *discovery.FingerprintReader
	tools        *discovery.ToolChecker
	lifecycle    *discovery.ProjectLifecycle
	recognizer   *discovery.Recognizer
}

func init() {
	controlExtensions = append(controlExtensions, extendDiscoveryControls)
}

// extendDiscoveryControls registers the probe of the environment gate. The probe builds
// its collaborators when it runs, so wiring the kernel starts no process and reads no file.
func extendDiscoveryControls(container *Container) {
	container.Kernel.Probes[discoveryRequiredToolsProbe] = func(ctx context.Context, input interfaces.ProbeInput) (bool, string, error) {
		return container.assembleDiscovery().tools.Probe(ctx, input)
	}
}

// Discovery returns the use cases of the discovery context.
func (c *Container) Discovery() DiscoveryUseCases {
	k := c.Kernel
	assembly := c.assembleDiscovery()
	return DiscoveryUseCases{
		Discover:   discovery.NewDiscoverUseCase(k.Documents, assembly.recognizer, assembly.lifecycle),
		Record:     discovery.NewRecordFindingUseCase(k.Documents, assembly.records, k.Evidence, k.Clock),
		Initialize: discovery.NewInitializeProjectUseCase(k.Protocol, k.Documents, c.Project, k.Revisions, assembly.recognizer, assembly.lifecycle, k.Clock, c.ProjectRoot),
		Diagnose: discovery.NewDiagnoseUseCase(discovery.DiagnoseDependencies{
			Plugin: c.ValidatePlugin, Project: k.Documents, Records: assembly.records, Resolver: k.Resolver, Governance: k.Governance,
			Lifecycle: assembly.lifecycle, Fingerprints: assembly.fingerprints, Tools: assembly.tools, Probes: k.Probes,
			Adapters: adapterinfrastructure.NewXMLAdapterRepository(c.Resources),
		}),
		Drift: discovery.NewDetectDriftUseCase(k.Documents, assembly.records, assembly.catalog, k.Store, k.Governance, assembly.fingerprints, assembly.lifecycle),
	}
}

// assembleDiscovery wires the adapters of the discovery context. The project is read
// through its own root. The machine and the harness are read from the home of the user,
// which is never written: what discovery records about them goes to the machine store.
func (c *Container) assembleDiscovery() discoveryAssembly {
	k := c.Kernel
	inspectors := c.discoveryInspectors()
	assembly := discoveryAssembly{catalog: xmlstore.NewDiscoveryCatalog(c.Resources), records: xmlstore.NewDiscoveryStore(c.Project, c.Machine, c.Engine)}
	engine := discovery.NewDetectorEngine(k.Runner, infrastructurediscovery.ProcessEnvironment{}, inspectors, os.TempDir())
	assembly.fingerprints = discovery.NewFingerprintReader(assembly.catalog, inspectors[entities.DiscoveryScopeProject], k.Clock)
	assembly.tools = discovery.NewToolChecker(assembly.catalog, engine, k.Evidence)
	assembly.lifecycle = discovery.NewProjectLifecycle(k.Transitions, k.Hooks, k.Governance, k.Documents, assembly.records, k.Clock)
	assembly.recognizer = discovery.NewRecognizer(discovery.RecognizerDependencies{
		Catalog: assembly.catalog, Records: assembly.records, Engine: engine, Fingerprints: assembly.fingerprints, Protocol: k.Protocol, Project: k.Documents,
		Store: k.Store, Resolver: k.Resolver, Governance: k.Governance, Evidence: k.Evidence, Clock: k.Clock,
	})
	return assembly
}

// discoveryInspectors returns the inspector of each scope: the project through its own root, the
// machine and the harness from the home of the user, which is never written.
func (c *Container) discoveryInspectors() map[entities.DiscoveryScope]interfaces.DiscoveryInspector {
	home, _ := os.UserHomeDir()
	homeInspector := infrastructurediscovery.NewHomeInspector(home)
	return map[entities.DiscoveryScope]interfaces.DiscoveryInspector{
		entities.DiscoveryScopeProject: infrastructurediscovery.NewProjectInspector(c.ProjectRoot, infrastructurediscovery.NewGitDirectory(c.ProjectRoot, c.Kernel.Runner).Common),
		entities.DiscoveryScopeMachine: homeInspector,
		entities.DiscoveryScopeHarness: homeInspector,
	}
}
