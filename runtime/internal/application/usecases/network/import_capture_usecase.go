// Package network holds the use cases of HTTP Archive analysis.
package network

import (
	"context"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	policyMaximumSize     = "debugging.har.max-size-mb"
	policyRetentionHours  = "debugging.har.retention-hours"
	defaultMaximumSize    = 100
	defaultRetentionHours = 24
	bytesPerMegabyte      = 1024 * 1024
	eventCaptureImported  = "har.imported"
	payloadCapture        = "capture"
	payloadRequests       = "requests"
	payloadRedactions     = "redactions"
)

// ImportCaptureInput names the archive to import and how to label it.
type ImportCaptureInput struct {
	Path   string
	Label  string
	Demand string
}

// CaptureImported is the record of the stored capture and the captures that expired.
type CaptureImported struct {
	Record  entities.NetworkCaptureRecord
	Expired []string
}

// ImportCaptureUseCase validates an HTTP Archive, sanitizes it and stores only the sanitized
// capture. The original file is read once and never copied.
type ImportCaptureUseCase struct {
	project    interfaces.ProjectRepository
	files      interfaces.LocalFileReader
	codec      interfaces.NetworkArchiveCodec
	captures   interfaces.NetworkCaptureRepository
	evidence   *services.EvidenceService
	governance *services.GovernanceService
	hooks      *services.HookService
	clock      interfaces.Clock
}

// NewImportCaptureUseCase creates the use case.
func NewImportCaptureUseCase(project interfaces.ProjectRepository, files interfaces.LocalFileReader, codec interfaces.NetworkArchiveCodec, captures interfaces.NetworkCaptureRepository, evidence *services.EvidenceService, governance *services.GovernanceService, hooks *services.HookService, clock interfaces.Clock) *ImportCaptureUseCase {
	return &ImportCaptureUseCase{project: project, files: files, codec: codec, captures: captures, evidence: evidence, governance: governance, hooks: hooks, clock: clock}
}

// Execute imports the archive.
func (u *ImportCaptureUseCase) Execute(ctx context.Context, input ImportCaptureInput) (CaptureImported, error) {
	limits, err := u.limits(ctx)
	if err != nil {
		return CaptureImported{}, err
	}
	content, err := u.read(ctx, input.Path, limits)
	if err != nil {
		return CaptureImported{}, err
	}
	capture, err := u.codec.Decode(content)
	if err != nil {
		return CaptureImported{}, err
	}
	capture, redactions, err := u.sanitize(ctx, capture)
	if err != nil {
		return CaptureImported{}, err
	}
	record, err := u.store(ctx, capture, u.describe(capture, redactions, input))
	if err != nil {
		return CaptureImported{}, err
	}
	expired, err := u.expire(ctx, record.ID, limits)
	if err != nil {
		return CaptureImported{}, err
	}
	return CaptureImported{Record: record, Expired: expired}, u.announce(ctx, record)
}

type importLimits struct {
	maximumBytes int
	retention    time.Duration
}

func (u *ImportCaptureUseCase) limits(ctx context.Context) (importLimits, error) {
	if !u.project.Initialized(ctx) {
		return importLimits{}, domainerrors.New(domainerrors.ProjectNotInitialized, "run asdd init")
	}
	governance, err := u.governance.Effective(ctx, "")
	if err != nil {
		return importLimits{}, err
	}
	size := policyInteger(governance, policyMaximumSize, defaultMaximumSize)
	hours := policyInteger(governance, policyRetentionHours, defaultRetentionHours)
	return importLimits{maximumBytes: size * bytesPerMegabyte, retention: time.Duration(hours) * time.Hour}, nil
}

func (u *ImportCaptureUseCase) read(ctx context.Context, location string, limits importLimits) ([]byte, error) {
	content, err := u.files.Read(ctx, location)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.NetworkArchiveInvalid, err, filepath.Base(location))
	}
	if len(content) > limits.maximumBytes {
		return nil, domainerrors.New(domainerrors.NetworkArchiveTooLarge, filepath.Base(location))
	}
	return content, nil
}

func (u *ImportCaptureUseCase) sanitize(ctx context.Context, capture entities.NetworkCapture) (entities.NetworkCapture, int, error) {
	firewall, err := u.evidence.Firewall(ctx)
	if err != nil {
		return entities.NetworkCapture{}, 0, err
	}
	sanitized, redactions := policies.NewNetworkSanitizer(firewall).Sanitize(capture)
	return sanitized, redactions, nil
}

func (u *ImportCaptureUseCase) describe(capture entities.NetworkCapture, redactions int, input ImportCaptureInput) entities.NetworkCaptureRecord {
	return entities.NetworkCaptureRecord{
		Label: input.Label, Demand: input.Demand, Source: filepath.Base(input.Path), ImportedAt: u.clock.Now().UTC().Format(time.RFC3339),
		Requests: len(capture.Requests), Errors: policies.ErrorCount(capture), Redactions: redactions, Duration: policies.CaptureDuration(capture),
	}
}

func (u *ImportCaptureUseCase) store(ctx context.Context, capture entities.NetworkCapture, record entities.NetworkCaptureRecord) (entities.NetworkCaptureRecord, error) {
	id, err := u.captures.NextID(ctx)
	if err != nil {
		return entities.NetworkCaptureRecord{}, err
	}
	record.ID = id
	return u.captures.Save(ctx, capture, record)
}

// expire removes the captures older than the retention of governance, never the one just stored.
func (u *ImportCaptureUseCase) expire(ctx context.Context, keep string, limits importLimits) ([]string, error) {
	records, err := u.captures.Records(ctx)
	if err != nil {
		return nil, err
	}
	horizon, expired := u.clock.Now().Add(-limits.retention), []string{}
	for _, record := range records {
		imported, parseError := time.Parse(time.RFC3339, record.ImportedAt)
		if record.ID == keep || parseError != nil || imported.After(horizon) {
			continue
		}
		if err := u.captures.Remove(ctx, record.ID); err != nil {
			return expired, err
		}
		expired = append(expired, record.ID)
	}
	return expired, nil
}

func (u *ImportCaptureUseCase) announce(ctx context.Context, record entities.NetworkCaptureRecord) error {
	payload := map[string]string{payloadCapture: record.ID, payloadRequests: strconv.Itoa(record.Requests), payloadRedactions: strconv.Itoa(record.Redactions)}
	_, err := u.hooks.Emit(ctx, eventCaptureImported, entities.ScopeContext{DemandID: record.Demand}, payload)
	return err
}

func policyInteger(governance entities.EffectiveGovernance, policy string, fallback int) int {
	value, found := governance.Value(policy)
	number, err := strconv.Atoi(value)
	if !found || err != nil || number <= 0 {
		return fallback
	}
	return number
}
