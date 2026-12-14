package discovery

import (
	"context"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	groupPlugin     = "plugin"
	groupMachine    = "machine"
	groupHarness    = "harness"
	groupProject    = "project"
	groupGovernance = "governance"
	groupTools      = "tools"

	checkPluginSources     = "plugin.sources"
	checkMachineFindings   = "machine.findings"
	checkHarnessFindings   = "harness.findings"
	checkHarnessAdapters   = "harness.adapters"
	checkProjectRecord     = "project.record"
	checkProjectState      = "project.state"
	checkProjectStore      = "project.state-store"
	checkProjectDiscovery  = "project.discovery"
	checkProjectCapability = "project.capabilities"
	checkProjectFingerpint = "project.fingerprint"
	checkGovernanceCompile = "governance.compile"
	checkToolPrefix        = "tool."

	probeStateWritable = "runtime-state-writable"

	remedyNone          = ""
	remedyReinstall     = "Run asdd validate to see every issue, then reinstall or repair the plugin sources."
	remedyDiscover      = "Run asdd discover --scope "
	remedyInitialize    = "Run asdd init in the project."
	remedyContinue      = "Run asdd init to continue; it resumes from this state."
	remedyDrift         = "Run asdd governance drift, then asdd discover --scope project."
	remedyStore         = "Make the .sdd/state directory of the project writable."
	remedyGovernance    = "Run asdd governance show and correct the layer that holds the rejected value."
	remedyInstall       = "Install it yourself or authorize its installation; the runtime never installs anything."
	remedyDeclare       = "The plugin sources are inconsistent: a requirement names a detector that does not exist."
	observedNotRecorded = "nothing was recorded yet"
	observedNoProject   = "the directory has no .sdd/project.xml"
	observedWritable    = "the state directory of the project is writable"
	changeLimit         = 5
)

// PluginValidator checks the sources of the plugin.
type PluginValidator interface {
	Execute(ctx context.Context) (entities.ValidationReport, error)
}

// DiagnoseUseCase reports the health of the machine, the harness, the plugin sources, the
// project and its governance, and probes the tools the plugin needs. It reads and probes;
// it never repairs and never installs.
type DiagnoseUseCase struct {
	plugin       PluginValidator
	project      interfaces.ProjectRepository
	records      interfaces.DiscoveryRecords
	resolver     interfaces.CollectionDocuments
	governance   *services.GovernanceService
	lifecycle    *ProjectLifecycle
	fingerprints *FingerprintReader
	tools        *ToolChecker
	probes       map[string]interfaces.Probe
	adapters     interfaces.AdapterRepository
}

// DiagnoseDependencies are the ports and collaborators the diagnosis builds on.
type DiagnoseDependencies struct {
	Plugin       PluginValidator
	Project      interfaces.ProjectRepository
	Records      interfaces.DiscoveryRecords
	Resolver     interfaces.CollectionDocuments
	Governance   *services.GovernanceService
	Lifecycle    *ProjectLifecycle
	Fingerprints *FingerprintReader
	Tools        *ToolChecker
	Probes       map[string]interfaces.Probe
	Adapters     interfaces.AdapterRepository
}

// NewDiagnoseUseCase creates the use case.
func NewDiagnoseUseCase(dependencies DiagnoseDependencies) *DiagnoseUseCase {
	return &DiagnoseUseCase{plugin: dependencies.Plugin, project: dependencies.Project, records: dependencies.Records, resolver: dependencies.Resolver, governance: dependencies.Governance, lifecycle: dependencies.Lifecycle, fingerprints: dependencies.Fingerprints, tools: dependencies.Tools, probes: dependencies.Probes, adapters: dependencies.Adapters}
}

// Execute runs every check.
func (u *DiagnoseUseCase) Execute(ctx context.Context) (entities.DiscoveryDiagnosis, error) {
	diagnosis := u.inspectPlugin(ctx, entities.DiscoveryDiagnosis{Checks: []entities.DiscoveryDiagnosisCheck{}})
	diagnosis = u.inspectEnvironment(ctx, diagnosis)
	diagnosis = u.inspectHarnesses(ctx, diagnosis)
	diagnosis = u.inspectProject(ctx, diagnosis)
	diagnosis = u.inspectGovernance(ctx, diagnosis)
	return u.inspectTools(ctx, diagnosis)
}

func (u *DiagnoseUseCase) inspectPlugin(ctx context.Context, diagnosis entities.DiscoveryDiagnosis) entities.DiscoveryDiagnosis {
	report, err := u.plugin.Execute(ctx)
	if err != nil {
		return u.add(diagnosis, u.failed(checkPluginSources, groupPlugin, true, domainerrors.From(err).Detail(), remedyReinstall))
	}
	observed := strconv.Itoa(report.Documents) + " documents, " + strconv.Itoa(len(report.Checks)) + " checks, " + strconv.Itoa(report.BlockingCount()) + " blocking issues"
	if !report.Passed() {
		return u.add(diagnosis, u.failed(checkPluginSources, groupPlugin, true, observed+": "+strings.Join(blockingIssues(report.Issues), issueSeparator), remedyReinstall))
	}
	return u.add(diagnosis, u.passed(checkPluginSources, groupPlugin, observed))
}

func (u *DiagnoseUseCase) inspectEnvironment(ctx context.Context, diagnosis entities.DiscoveryDiagnosis) entities.DiscoveryDiagnosis {
	recorded := []struct {
		check string
		group string
		scope entities.DiscoveryScope
	}{
		{check: checkMachineFindings, group: groupMachine, scope: entities.DiscoveryScopeMachine},
		{check: checkHarnessFindings, group: groupHarness, scope: entities.DiscoveryScopeHarness},
	}
	for _, item := range recorded {
		record, found, err := u.records.Record(ctx, item.scope, string(item.scope))
		diagnosis = u.add(diagnosis, u.recordCheck(item.check, item.group, string(item.scope), record, found, err))
	}
	return diagnosis
}

// inspectHarnesses lists the harnesses the plugin has an adapter for and marks the ones the
// recorded harness discovery found. It probes nothing: without a record nothing is detected.
func (u *DiagnoseUseCase) inspectHarnesses(ctx context.Context, diagnosis entities.DiscoveryDiagnosis) entities.DiscoveryDiagnosis {
	adapters, err := u.adapters.List(ctx)
	if err != nil {
		return u.add(diagnosis, u.failed(checkHarnessAdapters, groupHarness, false, domainerrors.From(err).Detail(), remedyReinstall))
	}
	record, _, err := u.records.Record(ctx, entities.DiscoveryScopeHarness, string(entities.DiscoveryScopeHarness))
	if err != nil {
		record = entities.DiscoveryRecord{}
	}
	for _, adapter := range adapters {
		diagnosis.Harnesses = append(diagnosis.Harnesses, policies.HarnessSupportOf(adapter, record))
	}
	return diagnosis
}

func (u *DiagnoseUseCase) inspectProject(ctx context.Context, diagnosis entities.DiscoveryDiagnosis) entities.DiscoveryDiagnosis {
	if !u.project.Initialized(ctx) {
		return u.add(diagnosis, u.warning(checkProjectRecord, groupProject, observedNoProject, remedyInitialize))
	}
	record, err := u.project.Record(ctx)
	if err != nil {
		return u.add(diagnosis, u.failed(checkProjectRecord, groupProject, true, domainerrors.From(err).Detail(), remedyInitialize))
	}
	diagnosis = u.add(diagnosis, u.passed(checkProjectRecord, groupProject, "project "+record.ID+", profile "+record.Profile+", version control "+record.VCS))
	diagnosis = u.add(diagnosis, u.stateCheck(ctx))
	diagnosis = u.add(diagnosis, u.storeCheck(ctx))
	diagnosis = u.add(diagnosis, u.collectionCheck(ctx, checkProjectDiscovery, collectionProjectDiscovery, remedyDiscover+groupProject+"."))
	diagnosis = u.add(diagnosis, u.collectionCheck(ctx, checkProjectCapability, collectionProjectCapability, remedyDiscover+groupProject+"."))
	return u.add(diagnosis, u.fingerprintCheck(ctx))
}

func (u *DiagnoseUseCase) inspectGovernance(ctx context.Context, diagnosis entities.DiscoveryDiagnosis) entities.DiscoveryDiagnosis {
	effective, err := u.governance.Effective(ctx, "")
	if err != nil {
		return u.add(diagnosis, u.failed(checkGovernanceCompile, groupGovernance, true, domainerrors.From(err).Detail(), remedyGovernance))
	}
	conflicts := []string{}
	for _, conflict := range effective.Conflicts {
		if len(conflicts) < issueLimit {
			conflicts = append(conflicts, conflict.Policy+" in the "+string(conflict.Layer)+" layer: "+conflict.Message)
		}
	}
	observed := strconv.Itoa(len(effective.Policies)) + " policies compiled, profile " + u.orNone(effective.Profile) + ", " + strconv.Itoa(len(effective.Conflicts)) + " conflicts"
	if !effective.Valid() {
		return u.add(diagnosis, u.failed(checkGovernanceCompile, groupGovernance, true, observed+": "+strings.Join(conflicts, issueSeparator), remedyGovernance))
	}
	if len(effective.Conflicts) > 0 {
		return u.add(diagnosis, u.warning(checkGovernanceCompile, groupGovernance, observed+": "+strings.Join(conflicts, issueSeparator), remedyGovernance))
	}
	return u.add(diagnosis, u.passed(checkGovernanceCompile, groupGovernance, observed))
}

func (u *DiagnoseUseCase) inspectTools(ctx context.Context, diagnosis entities.DiscoveryDiagnosis) (entities.DiscoveryDiagnosis, error) {
	observations, err := u.tools.Observe(ctx)
	if err != nil {
		return entities.DiscoveryDiagnosis{}, err
	}
	for _, observation := range observations {
		diagnosis = u.add(diagnosis, u.toolCheck(observation))
	}
	return diagnosis, nil
}

func (u *DiagnoseUseCase) toolCheck(observation entities.DiscoveryToolObservation) entities.DiscoveryDiagnosisCheck {
	requirement := observation.Requirement
	id, level := checkToolPrefix+requirement.ID, requirement.Level+" tool: "
	if observation.Satisfied {
		return u.passed(id, groupTools, level+observation.Observed)
	}
	remedy := remedyInstall
	if !observation.Known {
		remedy = remedyDeclare
	}
	if requirement.MinimumVersion != "" {
		remedy = "Needs version " + requirement.MinimumVersion + " or newer. " + remedy
	}
	if len(requirement.Enables) > 0 {
		remedy += " Without it these capabilities have no command: " + strings.Join(requirement.Enables, ", ") + "."
	}
	if requirement.Level == entities.DiscoveryLevelRequired {
		return u.failed(id, groupTools, true, level+observation.Observed, remedy)
	}
	return u.warning(id, groupTools, level+observation.Observed, remedy)
}

func (u *DiagnoseUseCase) recordCheck(check string, group string, scope string, record entities.DiscoveryRecord, found bool, err error) entities.DiscoveryDiagnosisCheck {
	if err != nil {
		return u.failed(check, group, false, domainerrors.From(err).Detail(), remedyDiscover+scope+".")
	}
	if !found {
		return u.warning(check, group, observedNotRecorded, remedyDiscover+scope+".")
	}
	return u.passed(check, group, strconv.Itoa(len(record.Findings))+" findings recorded at "+record.GeneratedAt)
}

func (u *DiagnoseUseCase) stateCheck(ctx context.Context) entities.DiscoveryDiagnosisCheck {
	state, err := u.lifecycle.State(ctx)
	if err != nil {
		return u.failed(checkProjectState, groupProject, true, domainerrors.From(err).Detail(), remedyStore)
	}
	remedies := map[string]string{StateUninitialized: remedyContinue, StateDiscovering: remedyContinue, StateConfiguring: remedyContinue, StateDrifted: remedyDrift}
	remedy, pending := remedies[state]
	if pending {
		return u.warning(checkProjectState, groupProject, "the project is "+state, remedy)
	}
	return u.passed(checkProjectState, groupProject, "the project is "+state)
}

func (u *DiagnoseUseCase) storeCheck(ctx context.Context) entities.DiscoveryDiagnosisCheck {
	probe, known := u.probes[probeStateWritable]
	if !known {
		return u.failed(checkProjectStore, groupProject, true, "the probe "+probeStateWritable+" is not registered", remedyStore)
	}
	writable, detail, err := probe(ctx, interfaces.ProbeInput{})
	if err != nil {
		return u.failed(checkProjectStore, groupProject, true, domainerrors.From(err).Detail(), remedyStore)
	}
	if !writable {
		return u.failed(checkProjectStore, groupProject, true, detail, remedyStore)
	}
	return u.passed(checkProjectStore, groupProject, observedWritable)
}

func (u *DiagnoseUseCase) collectionCheck(ctx context.Context, check string, collection string, remedy string) entities.DiscoveryDiagnosisCheck {
	count, issues, err := u.resolver.Validate(ctx, collection, entities.ScopeContext{})
	if err != nil {
		return u.failed(check, groupProject, true, domainerrors.From(err).Detail(), remedy)
	}
	if blocking := blockingIssues(issues); len(blocking) > 0 {
		return u.failed(check, groupProject, true, strings.Join(blocking, issueSeparator), remedy)
	}
	if count == 0 {
		return u.warning(check, groupProject, observedNotRecorded, remedy)
	}
	return u.passed(check, groupProject, strconv.Itoa(count)+" valid documents")
}

func (u *DiagnoseUseCase) fingerprintCheck(ctx context.Context) entities.DiscoveryDiagnosisCheck {
	recorded, found, err := u.records.Fingerprints(ctx)
	if err != nil {
		return u.failed(checkProjectFingerpint, groupProject, false, domainerrors.From(err).Detail(), remedyDiscover+groupProject+".")
	}
	if !found {
		return u.warning(checkProjectFingerpint, groupProject, observedNotRecorded, remedyDiscover+groupProject+".")
	}
	current, err := u.fingerprints.Current(ctx)
	if err != nil {
		return u.failed(checkProjectFingerpint, groupProject, false, domainerrors.From(err).Detail(), remedyDrift)
	}
	changes := policies.DiscoveryFingerprint{}.Changes(recorded.Files, current.Files)
	if len(changes) == 0 {
		return u.passed(checkProjectFingerpint, groupProject, strconv.Itoa(len(current.Files))+" watched files match the recorded fingerprint")
	}
	listed := []string{}
	for _, change := range changes {
		if len(listed) < changeLimit {
			listed = append(listed, change.Path+" "+change.Kind)
		}
	}
	return u.warning(checkProjectFingerpint, groupProject, strconv.Itoa(len(changes))+" watched files differ from the recorded fingerprint: "+strings.Join(listed, ", "), remedyDrift)
}

func (u *DiagnoseUseCase) add(diagnosis entities.DiscoveryDiagnosis, check entities.DiscoveryDiagnosisCheck) entities.DiscoveryDiagnosis {
	diagnosis.Checks = append(diagnosis.Checks, check)
	return diagnosis
}

func (u *DiagnoseUseCase) passed(id string, group string, observed string) entities.DiscoveryDiagnosisCheck {
	return entities.DiscoveryDiagnosisCheck{ID: id, Group: group, Status: entities.DiscoveryCheckPassed, Observed: observed, Remedy: remedyNone}
}

func (u *DiagnoseUseCase) warning(id string, group string, observed string, remedy string) entities.DiscoveryDiagnosisCheck {
	return entities.DiscoveryDiagnosisCheck{ID: id, Group: group, Status: entities.DiscoveryCheckWarning, Observed: observed, Remedy: remedy}
}

func (u *DiagnoseUseCase) failed(id string, group string, blocking bool, observed string, remedy string) entities.DiscoveryDiagnosisCheck {
	return entities.DiscoveryDiagnosisCheck{ID: id, Group: group, Status: entities.DiscoveryCheckFailed, Blocking: blocking, Observed: observed, Remedy: remedy}
}

func (u *DiagnoseUseCase) orNone(text string) string {
	return u.orText(text, "none")
}

func (u *DiagnoseUseCase) orText(text string, fallback string) string {
	if text == "" {
		return fallback
	}
	return text
}
