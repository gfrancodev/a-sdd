package xmlstore

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	discoveryProjectDirectory   = "discovery/"
	discoveryMachineDirectory   = "environment/"
	discoveryFingerprintsPath   = "discovery/fingerprints.xml"
	discoveryCapabilitiesID     = "project.capabilities"
	discoveryDocumentExtension  = ".xml"
	discoveryProviderSeparator  = "\x1f"
	discoveryArgumentSeparator  = "\x1e"
	discoveryMissingDescription = "No description was recorded."
	discoveryProjectElement     = "/project"
	discoveryStateAttribute     = "state"
)

// DiscoveryStore implements the discovery records port. Project findings live under the
// state directory of the project and machine and harness findings under the machine store.
type DiscoveryStore struct {
	project interfaces.WorkspaceStore
	machine interfaces.WorkspaceStore
	engine  interfaces.XMLEngine
}

// NewDiscoveryStore creates the store over the state directory of a project and the
// directory of the machine.
func NewDiscoveryStore(project interfaces.WorkspaceStore, machine interfaces.WorkspaceStore, engine interfaces.XMLEngine) *DiscoveryStore {
	return &DiscoveryStore{project: project, machine: machine, engine: engine}
}

// Record reads one discovery record by name inside the store of its scope.
func (s *DiscoveryStore) Record(ctx context.Context, scope entities.DiscoveryScope, name string) (entities.DiscoveryRecord, bool, error) {
	store, location := s.locate(scope, name)
	if !store.Exists(ctx, location) {
		return entities.DiscoveryRecord{Scope: scope}, false, nil
	}
	content, err := store.Read(ctx, location)
	if err != nil {
		return entities.DiscoveryRecord{}, false, err
	}
	model := discoveryRecordModel{}
	if err := decodeContent(location, content, &model); err != nil {
		return entities.DiscoveryRecord{}, false, err
	}
	return discoveryRecordFromModel(model), true, nil
}

// SaveRecord writes one discovery record by name inside the store of its scope.
func (s *DiscoveryStore) SaveRecord(ctx context.Context, name string, record entities.DiscoveryRecord) error {
	store, location := s.locate(record.Scope, name)
	model := discoveryRecordModel{Scope: string(record.Scope), Version: documentVersion, GeneratedAt: record.GeneratedAt, Fingerprint: record.Fingerprint}
	for _, finding := range record.Findings {
		item := discoveryFindingModel{ID: finding.ID, Domain: finding.Domain, Detector: finding.Detector, Confidence: finding.Confidence, Status: finding.Status, Strategy: finding.Strategy, Version: finding.Version, Description: discoveryDescription(finding.Description)}
		for _, source := range finding.Sources {
			item.Sources = append(item.Sources, discoverySourceModel{Path: source.Path, Executable: source.Executable, Text: source.Text})
		}
		model.Findings = append(model.Findings, item)
	}
	content, err := encodeDocument(location, &model)
	if err != nil {
		return err
	}
	return store.Write(ctx, location, content)
}

// Fingerprints reads the recorded hashes of the watched files of the project.
func (s *DiscoveryStore) Fingerprints(ctx context.Context) (entities.DiscoveryFingerprintSet, bool, error) {
	if !s.project.Exists(ctx, discoveryFingerprintsPath) {
		return entities.DiscoveryFingerprintSet{}, false, nil
	}
	content, err := s.project.Read(ctx, discoveryFingerprintsPath)
	if err != nil {
		return entities.DiscoveryFingerprintSet{}, false, err
	}
	model := discoveryFingerprintsModel{}
	if err := decodeContent(discoveryFingerprintsPath, content, &model); err != nil {
		return entities.DiscoveryFingerprintSet{}, false, err
	}
	fingerprints := entities.DiscoveryFingerprintSet{GeneratedAt: model.GeneratedAt, Files: []entities.DiscoveryFileFingerprint{}}
	for _, item := range model.Fingerprints {
		fingerprints.Files = append(fingerprints.Files, entities.DiscoveryFileFingerprint{Path: item.Path, Digest: item.Digest})
	}
	return fingerprints, true, nil
}

// SaveFingerprints writes the hashes of the watched files of the project.
func (s *DiscoveryStore) SaveFingerprints(ctx context.Context, fingerprints entities.DiscoveryFingerprintSet) error {
	model := discoveryFingerprintsModel{Version: documentVersion, GeneratedAt: fingerprints.GeneratedAt}
	for _, file := range fingerprints.Files {
		model.Fingerprints = append(model.Fingerprints, discoveryFingerprintModel{Path: file.Path, Digest: file.Digest})
	}
	content, err := encodeDocument(discoveryFingerprintsPath, &model)
	if err != nil {
		return err
	}
	return s.project.Write(ctx, discoveryFingerprintsPath, content)
}

// SaveProjectState writes the state of the project into its record through an attribute
// update, so that the name, the repository and the maturity a person wrote stay as they are.
func (s *DiscoveryStore) SaveProjectState(ctx context.Context, state string) error {
	content, err := s.project.Read(ctx, projectRecordPath)
	if err != nil {
		return err
	}
	document, err := s.engine.Parse(ctx, entities.DocumentSource{Label: projectRecordPath, Content: content})
	if err != nil {
		return err
	}
	if recorded, _ := document.RootAttribute(discoveryStateAttribute); recorded == state {
		return nil
	}
	if _, err := s.engine.UpdateAttributes(ctx, document, interfaces.AttributeUpdate{Expression: discoveryProjectElement, Attribute: discoveryStateAttribute, Value: state}); err != nil {
		return err
	}
	serialized, err := s.engine.Serialize(ctx, document)
	if err != nil {
		return err
	}
	return s.project.Write(ctx, projectRecordPath, serialized)
}

// CapabilitiesRecorded reports whether the project has a capability register.
func (s *DiscoveryStore) CapabilitiesRecorded(ctx context.Context) bool {
	return s.project.Exists(ctx, projectCapabilitiesPath)
}

// SaveCapabilities writes the capability register of the project. The description a person
// wrote under a capability or a provider that is still in the register is kept.
func (s *DiscoveryStore) SaveCapabilities(ctx context.Context, capabilities []entities.Capability) error {
	written, err := s.writtenDescriptions(ctx)
	if err != nil {
		return err
	}
	model := discoveryCapabilitiesModel{ID: discoveryCapabilitiesID, Version: documentVersion}
	for _, capability := range capabilities {
		item := discoveryCapabilityModel{ID: capability.ID, Category: capability.Category, Evidence: capability.Evidence, Description: capability.Description}
		for _, provider := range capability.Providers {
			item.Providers = append(item.Providers, discoveryProviderModel{Type: provider.Type, Ref: provider.Reference, Priority: provider.Priority, Origin: provider.Origin, Confidence: provider.Confidence, TimeoutSeconds: provider.TimeoutSeconds, Shell: provider.Shell, Command: provider.Command, WorkingDirectory: provider.WorkingDirectory, Description: written[discoveryProviderKey(capability.ID, provider.Type, provider.Reference, provider.Origin, provider.Command)]})
		}
		model.Capabilities = append(model.Capabilities, item)
	}
	content, err := encodeDocument(projectCapabilitiesPath, &model)
	if err != nil {
		return err
	}
	return s.project.Write(ctx, projectCapabilitiesPath, content)
}

func (s *DiscoveryStore) writtenDescriptions(ctx context.Context) (map[string]string, error) {
	written := map[string]string{}
	if !s.project.Exists(ctx, projectCapabilitiesPath) {
		return written, nil
	}
	content, err := s.project.Read(ctx, projectCapabilitiesPath)
	if err != nil {
		return nil, err
	}
	model := discoveryCapabilitiesModel{}
	if err := decodeContent(projectCapabilitiesPath, content, &model); err != nil {
		return nil, err
	}
	for _, capability := range model.Capabilities {
		for _, provider := range capability.Providers {
			written[discoveryProviderKey(capability.ID, provider.Type, provider.Ref, provider.Origin, provider.Command)] = clean(provider.Description)
		}
	}
	return written, nil
}

func (s *DiscoveryStore) locate(scope entities.DiscoveryScope, name string) (interfaces.WorkspaceStore, string) {
	if scope == entities.DiscoveryScopeProject {
		return s.project, discoveryProjectDirectory + name + discoveryDocumentExtension
	}
	return s.machine, discoveryMachineDirectory + name + discoveryDocumentExtension
}

func discoveryRecordFromModel(model discoveryRecordModel) entities.DiscoveryRecord {
	record := entities.DiscoveryRecord{Scope: entities.DiscoveryScope(model.Scope), GeneratedAt: model.GeneratedAt, Fingerprint: model.Fingerprint, Findings: []entities.DiscoveryFinding{}}
	for _, item := range model.Findings {
		finding := entities.DiscoveryFinding{ID: item.ID, Domain: item.Domain, Detector: item.Detector, Confidence: item.Confidence, Status: item.Status, Strategy: item.Strategy, Version: item.Version, Description: clean(item.Description), Sources: []entities.DiscoverySource{}}
		for _, source := range item.Sources {
			finding.Sources = append(finding.Sources, entities.DiscoverySource{Path: source.Path, Executable: source.Executable, Text: strings.TrimSpace(source.Text)})
		}
		record.Findings = append(record.Findings, finding)
	}
	return record
}

func discoveryDescription(description string) string {
	if strings.TrimSpace(description) == "" {
		return discoveryMissingDescription
	}
	return description
}

func discoveryProviderKey(capability string, kind string, reference string, origin string, command []string) string {
	return strings.Join([]string{capability, kind, reference, origin, strings.Join(command, discoveryArgumentSeparator)}, discoveryProviderSeparator)
}
