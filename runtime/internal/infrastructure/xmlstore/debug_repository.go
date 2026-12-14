package xmlstore

import (
	"context"
	"encoding/xml"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	debugStrategiesPath     = "protocol/debugging/strategies.xml"
	debugDirectory          = "debug"
	debugSessionHead        = "DEBUG-"
	debugSessionForm        = "DEBUG-%03d"
	debugSessionSuffix      = ".xml"
	debugSessionVersion     = "1.0"
	debugSessionPattern     = debugSessionHead + "*" + debugSessionSuffix
	debugIdentifierFloor    = 0
	debugIdentifierPrefixes = 1
)

type debugCatalogModel struct {
	modelMarker
	XMLName      xml.Name `xml:"debugging-strategies"`
	Prohibitions []struct {
		ID   string `xml:"id,attr"`
		Text string `xml:",chardata"`
	} `xml:"prohibition"`
	Strategies []struct {
		ID           string           `xml:"id,attr"`
		Workflow     string           `xml:"workflow,attr"`
		Description  string           `xml:"description"`
		Signals      []string         `xml:"signal"`
		Capabilities []referenceModel `xml:"capability-ref"`
		Steps        []struct {
			ID   string `xml:"id,attr"`
			Text string `xml:",chardata"`
		} `xml:"step"`
	} `xml:"strategy"`
}

// DebugCatalogRepository reads protocol/debugging/strategies.xml from the plugin sources.
type DebugCatalogRepository struct {
	resources interfaces.ResourceStore
}

// NewDebugCatalogRepository creates the repository.
func NewDebugCatalogRepository(resources interfaces.ResourceStore) *DebugCatalogRepository {
	return &DebugCatalogRepository{resources: resources}
}

// DebugCatalog returns the prohibitions and strategies in the order they are declared.
func (r *DebugCatalogRepository) DebugCatalog(ctx context.Context) (entities.DebugCatalog, error) {
	model := &debugCatalogModel{}
	if err := decodeResource(ctx, r.resources, debugStrategiesPath, model); err != nil {
		return entities.DebugCatalog{}, err
	}
	catalog := entities.DebugCatalog{}
	for _, prohibition := range model.Prohibitions {
		catalog.Prohibitions = append(catalog.Prohibitions, entities.DebugProhibition{ID: prohibition.ID, Text: clean(prohibition.Text)})
	}
	for _, declared := range model.Strategies {
		strategy := entities.DebugStrategy{ID: declared.ID, Workflow: declared.Workflow, Description: clean(declared.Description)}
		for _, signal := range declared.Signals {
			strategy.Signals = append(strategy.Signals, strings.TrimSpace(signal))
		}
		for _, capability := range declared.Capabilities {
			strategy.Capabilities = append(strategy.Capabilities, capability.Ref)
		}
		for _, step := range declared.Steps {
			strategy.Steps = append(strategy.Steps, entities.DebugStep{ID: step.ID, Text: clean(step.Text)})
		}
		catalog.Strategies = append(catalog.Strategies, strategy)
	}
	return catalog, nil
}

type debugEvidenceModel struct {
	ID string `xml:"id,attr"`
}

type debugReproductionModel struct {
	Status   string               `xml:"status,attr"`
	Evidence []debugEvidenceModel `xml:"evidence-ref"`
	Note     string               `xml:"note,omitempty"`
}

type debugHypothesisModel struct {
	ID          string               `xml:"id,attr"`
	Status      string               `xml:"status,attr"`
	Description string               `xml:"description"`
	Evidence    []debugEvidenceModel `xml:"evidence-ref"`
	Note        string               `xml:"note,omitempty"`
}

type debugHypothesesModel struct {
	Hypotheses []debugHypothesisModel `xml:"hypothesis"`
}

type debugRootCauseModel struct {
	Hypothesis string `xml:"hypothesis,attr"`
	At         string `xml:"at,attr,omitempty"`
	Text       string `xml:",chardata"`
}

type debugResolutionModel struct {
	RegressionTest string `xml:"regression-test,attr"`
	At             string `xml:"at,attr,omitempty"`
	Text           string `xml:",chardata"`
}

type debugVerificationModel struct {
	At       string               `xml:"at,attr,omitempty"`
	Evidence []debugEvidenceModel `xml:"evidence-ref"`
}

type debugSessionModel struct {
	modelMarker
	XMLName      xml.Name                `xml:"debug-session"`
	ID           string                  `xml:"id,attr"`
	Demand       string                  `xml:"demand,attr"`
	Task         string                  `xml:"task,attr,omitempty"`
	Strategy     string                  `xml:"strategy,attr"`
	Status       string                  `xml:"status,attr"`
	CreatedAt    string                  `xml:"created-at,attr"`
	Version      string                  `xml:"version,attr"`
	Symptom      string                  `xml:"symptom"`
	Expected     string                  `xml:"expected-behavior,omitempty"`
	Reproduction *debugReproductionModel `xml:"reproduction"`
	Hypotheses   *debugHypothesesModel   `xml:"hypotheses"`
	RootCause    *debugRootCauseModel    `xml:"root-cause"`
	Resolution   *debugResolutionModel   `xml:"resolution"`
	Verification *debugVerificationModel `xml:"verification"`
	Blocked      string                  `xml:"blocked,omitempty"`
}

// DebugSessionRepository keeps debug sessions in .sdd/demands/DEMAND/debug, validated by their schema.
type DebugSessionRepository struct {
	documents specificationDocumentStore
}

// NewDebugSessionRepository creates the repository over the state directory of a project.
func NewDebugSessionRepository(project interfaces.WorkspaceStore, engine interfaces.XMLEngine, catalog interfaces.SchemaCatalogRepository) *DebugSessionRepository {
	return &DebugSessionRepository{documents: specificationDocumentStore{project: project, engine: engine, catalog: catalog}}
}

// NextID returns the identifier after the highest one of the demand.
func (r *DebugSessionRepository) NextID(ctx context.Context, demand string) (string, error) {
	locations, err := r.documents.project.List(ctx, debugSessionsPattern(demand))
	if err != nil {
		return "", err
	}
	highest := debugIdentifierFloor
	for _, location := range locations {
		number, parseError := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(path.Base(location), debugSessionHead), debugSessionSuffix))
		if parseError == nil && number > highest {
			highest = number
		}
	}
	return fmt.Sprintf(debugSessionForm, highest+debugIdentifierPrefixes), nil
}

// Save validates and writes the session, and returns its path in the project.
func (r *DebugSessionRepository) Save(ctx context.Context, session entities.DebugSession) (string, error) {
	location := debugSessionPath(session.Demand, session.ID)
	return specificationProjectPath(location), r.documents.save(ctx, location, debugModelOf(session))
}

// Session reads one session of a demand.
func (r *DebugSessionRepository) Session(ctx context.Context, demand string, id string) (entities.DebugSession, error) {
	model := debugSessionModel{}
	found, err := r.documents.load(ctx, debugSessionPath(demand, id), &model)
	if err != nil {
		return entities.DebugSession{}, err
	}
	if !found {
		return entities.DebugSession{}, domainerrors.New(domainerrors.DebugSessionNotFound, demand+" "+id)
	}
	return debugSessionOf(model), nil
}

// Sessions lists the sessions of a demand by identifier.
func (r *DebugSessionRepository) Sessions(ctx context.Context, demand string) ([]entities.DebugSession, error) {
	locations, err := r.documents.project.List(ctx, debugSessionsPattern(demand))
	if err != nil {
		return nil, err
	}
	sort.Strings(locations)
	sessions := []entities.DebugSession{}
	for _, location := range locations {
		session, err := r.Session(ctx, demand, strings.TrimSuffix(path.Base(location), debugSessionSuffix))
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}
	return sessions, nil
}

func debugSessionsPattern(demand string) string {
	return demandPath(demand, path.Join(debugDirectory, debugSessionPattern))
}

func debugSessionPath(demand string, id string) string {
	return demandPath(demand, path.Join(debugDirectory, id+debugSessionSuffix))
}

func debugModelOf(session entities.DebugSession) debugSessionModel {
	model := debugSessionModel{
		ID: session.ID, Demand: session.Demand, Task: session.Task, Strategy: session.Strategy, Status: session.Status,
		CreatedAt: session.CreatedAt, Version: debugSessionVersion, Symptom: session.Symptom, Expected: session.Expected, Blocked: session.Blocked,
	}
	if session.Reproduction != nil {
		model.Reproduction = &debugReproductionModel{Status: session.Reproduction.Status, Evidence: evidenceModels(session.Reproduction.Evidence), Note: session.Reproduction.Note}
	}
	if len(session.Hypotheses) > 0 {
		model.Hypotheses = &debugHypothesesModel{}
	}
	for _, hypothesis := range session.Hypotheses {
		model.Hypotheses.Hypotheses = append(model.Hypotheses.Hypotheses, debugHypothesisModel{ID: hypothesis.ID, Status: hypothesis.Status, Description: hypothesis.Description, Evidence: evidenceModels(hypothesis.Evidence), Note: hypothesis.Note})
	}
	if session.RootCause != nil {
		model.RootCause = &debugRootCauseModel{Hypothesis: session.RootCause.Hypothesis, At: session.RootCause.At, Text: session.RootCause.Text}
	}
	if session.Resolution != nil {
		model.Resolution = &debugResolutionModel{RegressionTest: session.Resolution.RegressionTest, At: session.Resolution.At, Text: session.Resolution.Text}
	}
	if len(session.Verification) > 0 {
		model.Verification = &debugVerificationModel{At: session.VerifiedAt, Evidence: evidenceModels(session.Verification)}
	}
	return model
}

func debugSessionOf(model debugSessionModel) entities.DebugSession {
	session := entities.DebugSession{
		ID: model.ID, Demand: model.Demand, Task: model.Task, Strategy: model.Strategy, Status: model.Status, CreatedAt: model.CreatedAt,
		Version: model.Version, Symptom: clean(model.Symptom), Expected: clean(model.Expected), Blocked: clean(model.Blocked),
	}
	if model.Reproduction != nil {
		session.Reproduction = &entities.DebugReproduction{Status: model.Reproduction.Status, Evidence: evidenceIdentifiers(model.Reproduction.Evidence), Note: clean(model.Reproduction.Note)}
	}
	if model.Hypotheses != nil {
		for _, hypothesis := range model.Hypotheses.Hypotheses {
			session.Hypotheses = append(session.Hypotheses, entities.DebugHypothesis{ID: hypothesis.ID, Status: hypothesis.Status, Description: clean(hypothesis.Description), Evidence: evidenceIdentifiers(hypothesis.Evidence), Note: clean(hypothesis.Note)})
		}
	}
	if model.RootCause != nil {
		session.RootCause = &entities.DebugRootCause{Hypothesis: model.RootCause.Hypothesis, At: model.RootCause.At, Text: clean(model.RootCause.Text)}
	}
	if model.Resolution != nil {
		session.Resolution = &entities.DebugResolution{RegressionTest: model.Resolution.RegressionTest, At: model.Resolution.At, Text: clean(model.Resolution.Text)}
	}
	if model.Verification != nil {
		session.Verification = evidenceIdentifiers(model.Verification.Evidence)
		session.VerifiedAt = model.Verification.At
	}
	return session
}

func evidenceModels(identifiers []string) []debugEvidenceModel {
	models := make([]debugEvidenceModel, 0, len(identifiers))
	for _, identifier := range identifiers {
		models = append(models, debugEvidenceModel{ID: identifier})
	}
	return models
}

func evidenceIdentifiers(models []debugEvidenceModel) []string {
	identifiers := make([]string, 0, len(models))
	for _, model := range models {
		identifiers = append(identifiers, model.ID)
	}
	return identifiers
}
