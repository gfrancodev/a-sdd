package network

import (
	"context"
	"encoding/json"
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
	captureDirectory      = "local/har"
	captureArchiveSuffix  = ".har"
	captureRecordSuffix   = ".json"
	captureRecordPattern  = captureDirectory + "/HAR-*" + captureRecordSuffix
	captureIdentifierHead = "HAR-"
	captureIdentifierForm = "HAR-%03d"
	localIgnorePath       = "local/.gitignore"
	localIgnoreContent    = "# Written by asdd: local state, captures included, never goes to version control.\n*\n"
)

type captureRecordModel struct {
	ID         string  `json:"id"`
	Label      string  `json:"label,omitempty"`
	Demand     string  `json:"demand,omitempty"`
	Source     string  `json:"source"`
	ImportedAt string  `json:"imported_at"`
	Requests   int     `json:"requests"`
	Errors     int     `json:"errors"`
	Redactions int     `json:"redactions"`
	Duration   float64 `json:"duration_ms"`
}

// CaptureRepository keeps sanitized captures in .sdd/local/har, which the plugin never versions:
// the archive in HAR format and a record beside it to list captures without reading them.
type CaptureRepository struct {
	store interfaces.WorkspaceStore
	codec interfaces.NetworkArchiveCodec
}

// NewCaptureRepository creates the repository over the state directory of a project.
func NewCaptureRepository(store interfaces.WorkspaceStore, codec interfaces.NetworkArchiveCodec) *CaptureRepository {
	return &CaptureRepository{store: store, codec: codec}
}

// NextID returns the identifier after the highest one stored.
func (r *CaptureRepository) NextID(ctx context.Context) (string, error) {
	records, err := r.Records(ctx)
	if err != nil {
		return "", err
	}
	highest := 0
	for _, record := range records {
		number, parseError := strconv.Atoi(strings.TrimPrefix(record.ID, captureIdentifierHead))
		if parseError == nil && number > highest {
			highest = number
		}
	}
	return fmt.Sprintf(captureIdentifierForm, highest+1), nil
}

// Save writes the archive first and the record last, so a record always names a complete archive.
func (r *CaptureRepository) Save(ctx context.Context, capture entities.NetworkCapture, record entities.NetworkCaptureRecord) (entities.NetworkCaptureRecord, error) {
	archive, err := r.codec.Encode(capture)
	if err != nil {
		return entities.NetworkCaptureRecord{}, err
	}
	if err := r.ignore(ctx); err != nil {
		return entities.NetworkCaptureRecord{}, err
	}
	if err := r.store.Write(ctx, archivePath(record.ID), archive); err != nil {
		return entities.NetworkCaptureRecord{}, domainerrors.Wrap(domainerrors.NetworkCaptureStoreFail, err, archivePath(record.ID))
	}
	content, err := json.MarshalIndent(recordModel(record), "", "  ")
	if err != nil {
		return entities.NetworkCaptureRecord{}, domainerrors.Wrap(domainerrors.NetworkCaptureStoreFail, err, recordPath(record.ID))
	}
	if err := r.store.Write(ctx, recordPath(record.ID), content); err != nil {
		return entities.NetworkCaptureRecord{}, domainerrors.Wrap(domainerrors.NetworkCaptureStoreFail, err, recordPath(record.ID))
	}
	record.Path = path.Join(r.store.Root(), archivePath(record.ID))
	return record, nil
}

// Capture reads an archive and its record.
func (r *CaptureRepository) Capture(ctx context.Context, id string) (entities.NetworkCapture, entities.NetworkCaptureRecord, error) {
	record, err := r.record(ctx, recordPath(id))
	if err != nil {
		return entities.NetworkCapture{}, entities.NetworkCaptureRecord{}, err
	}
	archive, err := r.store.Read(ctx, archivePath(id))
	if err != nil {
		return entities.NetworkCapture{}, entities.NetworkCaptureRecord{}, domainerrors.Wrap(domainerrors.NetworkCaptureStoreFail, err, archivePath(id))
	}
	capture, err := r.codec.Decode(archive)
	if err != nil {
		return entities.NetworkCapture{}, entities.NetworkCaptureRecord{}, domainerrors.Wrap(domainerrors.NetworkCaptureStoreFail, err, archivePath(id))
	}
	capture.ID, capture.Label, capture.Demand, capture.Source, capture.ImportedAt, capture.Redactions = record.ID, record.Label, record.Demand, record.Source, record.ImportedAt, record.Redactions
	return capture, record, nil
}

// Records lists the stored captures by identifier.
func (r *CaptureRepository) Records(ctx context.Context) ([]entities.NetworkCaptureRecord, error) {
	locations, err := r.store.List(ctx, captureRecordPattern)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.NetworkCaptureStoreFail, err, captureDirectory)
	}
	records := []entities.NetworkCaptureRecord{}
	for _, location := range locations {
		record, err := r.record(ctx, location)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	sort.Slice(records, func(left int, right int) bool { return records[left].ID < records[right].ID })
	return records, nil
}

// Remove deletes the record first, so a capture never appears without its archive.
func (r *CaptureRepository) Remove(ctx context.Context, id string) error {
	if !r.store.Exists(ctx, recordPath(id)) {
		return domainerrors.New(domainerrors.NetworkCaptureNotFound, id)
	}
	if err := r.store.Remove(ctx, recordPath(id)); err != nil {
		return domainerrors.Wrap(domainerrors.NetworkCaptureStoreFail, err, recordPath(id))
	}
	if err := r.store.Remove(ctx, archivePath(id)); err != nil && r.store.Exists(ctx, archivePath(id)) {
		return domainerrors.Wrap(domainerrors.NetworkCaptureStoreFail, err, archivePath(id))
	}
	return nil
}

// ignore keeps the local directory out of version control before anything is written to it,
// also in projects initialized before the directory existed.
func (r *CaptureRepository) ignore(ctx context.Context) error {
	if r.store.Exists(ctx, localIgnorePath) {
		return nil
	}
	if err := r.store.Write(ctx, localIgnorePath, []byte(localIgnoreContent)); err != nil {
		return domainerrors.Wrap(domainerrors.NetworkCaptureStoreFail, err, localIgnorePath)
	}
	return nil
}

func (r *CaptureRepository) record(ctx context.Context, location string) (entities.NetworkCaptureRecord, error) {
	if !r.store.Exists(ctx, location) {
		return entities.NetworkCaptureRecord{}, domainerrors.New(domainerrors.NetworkCaptureNotFound, strings.TrimSuffix(path.Base(location), captureRecordSuffix))
	}
	content, err := r.store.Read(ctx, location)
	if err != nil {
		return entities.NetworkCaptureRecord{}, domainerrors.Wrap(domainerrors.NetworkCaptureStoreFail, err, location)
	}
	model := captureRecordModel{}
	if err := json.Unmarshal(content, &model); err != nil {
		return entities.NetworkCaptureRecord{}, domainerrors.Wrap(domainerrors.NetworkCaptureStoreFail, err, location)
	}
	return entities.NetworkCaptureRecord{
		ID: model.ID, Label: model.Label, Demand: model.Demand, Source: model.Source, ImportedAt: model.ImportedAt,
		Requests: model.Requests, Errors: model.Errors, Redactions: model.Redactions, Duration: model.Duration,
		Path: path.Join(r.store.Root(), archivePath(model.ID)),
	}, nil
}

func recordModel(record entities.NetworkCaptureRecord) captureRecordModel {
	return captureRecordModel{
		ID: record.ID, Label: record.Label, Demand: record.Demand, Source: record.Source, ImportedAt: record.ImportedAt,
		Requests: record.Requests, Errors: record.Errors, Redactions: record.Redactions, Duration: record.Duration,
	}
}

func archivePath(id string) string { return captureDirectory + "/" + id + captureArchiveSuffix }

func recordPath(id string) string { return captureDirectory + "/" + id + captureRecordSuffix }
