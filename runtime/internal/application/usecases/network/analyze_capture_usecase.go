package network

import (
	"context"
	"regexp"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	statusFloor = 100
	statusCeil  = 599
)

// captureIdentifier keeps a capture identifier from naming any other path of the store.
var captureIdentifier = regexp.MustCompile(`^HAR-[0-9]{3,}$`)

// CaptureAnalysis is a capture with its overview and anomalies.
type CaptureAnalysis struct {
	Capture entities.NetworkCapture
	Summary entities.NetworkSummary
}

// captureReader loads a capture by identifier and analyzes it. The use cases share it.
type captureReader struct {
	captures interfaces.NetworkCaptureRepository
	rules    interfaces.AnomalyRuleRepository
	analysis policies.NetworkAnalysis
	detector policies.NetworkAnomalyDetector
}

func (r captureReader) load(ctx context.Context, id string) (entities.NetworkCapture, entities.NetworkCaptureRecord, error) {
	if !captureIdentifier.MatchString(id) {
		return entities.NetworkCapture{}, entities.NetworkCaptureRecord{}, domainerrors.New(domainerrors.NetworkCaptureNotFound, id)
	}
	return r.captures.Capture(ctx, id)
}

func (r captureReader) analyze(ctx context.Context, capture entities.NetworkCapture, record entities.NetworkCaptureRecord) (CaptureAnalysis, error) {
	rules, err := r.rules.AnomalyRules(ctx)
	if err != nil {
		return CaptureAnalysis{}, err
	}
	summary := r.analysis.Summarize(record, capture, r.detector.Detect(capture, rules))
	return CaptureAnalysis{Capture: capture, Summary: summary}, nil
}

// ListCapturesUseCase lists the stored captures.
type ListCapturesUseCase struct {
	captures interfaces.NetworkCaptureRepository
}

// NewListCapturesUseCase creates the use case.
func NewListCapturesUseCase(captures interfaces.NetworkCaptureRepository) *ListCapturesUseCase {
	return &ListCapturesUseCase{captures: captures}
}

// Execute returns the records, oldest first.
func (u *ListCapturesUseCase) Execute(ctx context.Context) ([]entities.NetworkCaptureRecord, error) {
	return u.captures.Records(ctx)
}

// AnalyzeCaptureUseCase gives the overview and the anomalies of a capture.
type AnalyzeCaptureUseCase struct {
	reader captureReader
}

// NewAnalyzeCaptureUseCase creates the use case.
func NewAnalyzeCaptureUseCase(captures interfaces.NetworkCaptureRepository, rules interfaces.AnomalyRuleRepository) *AnalyzeCaptureUseCase {
	return &AnalyzeCaptureUseCase{reader: captureReader{captures: captures, rules: rules}}
}

// Execute analyzes the capture.
func (u *AnalyzeCaptureUseCase) Execute(ctx context.Context, id string) (CaptureAnalysis, error) {
	capture, record, err := u.reader.load(ctx, id)
	if err != nil {
		return CaptureAnalysis{}, err
	}
	return u.reader.analyze(ctx, capture, record)
}

// QueryCaptureInput selects requests of one capture.
type QueryCaptureInput struct {
	ID    string
	Query entities.NetworkQuery
}

// CaptureSelection is the requests a query selected and the capture they come from.
type CaptureSelection struct {
	Record   entities.NetworkCaptureRecord
	Origin   string
	Requests []entities.NetworkRequest
}

// QueryCaptureUseCase returns the requests of a capture that pass every filter.
type QueryCaptureUseCase struct {
	reader captureReader
}

// NewQueryCaptureUseCase creates the use case.
func NewQueryCaptureUseCase(captures interfaces.NetworkCaptureRepository) *QueryCaptureUseCase {
	return &QueryCaptureUseCase{reader: captureReader{captures: captures}}
}

// Execute runs the query.
func (u *QueryCaptureUseCase) Execute(ctx context.Context, input QueryCaptureInput) (CaptureSelection, error) {
	if err := u.check(input.Query); err != nil {
		return CaptureSelection{}, err
	}
	capture, record, err := u.reader.load(ctx, input.ID)
	if err != nil {
		return CaptureSelection{}, err
	}
	return CaptureSelection{Record: record, Origin: policies.PageOrigin(capture), Requests: u.reader.analysis.Query(capture, input.Query)}, nil
}

func (u *QueryCaptureUseCase) check(query entities.NetworkQuery) error {
	for _, status := range []int{query.StatusMinimum, query.StatusMaximum} {
		if status != 0 && (status < statusFloor || status > statusCeil) {
			return domainerrors.New(domainerrors.NetworkQueryInvalid, "a status is between 100 and 599")
		}
	}
	if query.StatusMaximum != 0 && query.StatusMinimum > query.StatusMaximum {
		return domainerrors.New(domainerrors.NetworkQueryInvalid, "the minimum status is above the maximum")
	}
	if query.MinimumDuration < 0 || query.Limit < 0 {
		return domainerrors.New(domainerrors.NetworkQueryInvalid, "durations and limits are not negative")
	}
	return nil
}

// CompareCapturesInput names the capture before and the capture after a change.
type CompareCapturesInput struct {
	Before string
	After  string
}

// CompareCapturesUseCase compares two captures of the same scenario.
type CompareCapturesUseCase struct {
	reader captureReader
}

// NewCompareCapturesUseCase creates the use case.
func NewCompareCapturesUseCase(captures interfaces.NetworkCaptureRepository, rules interfaces.AnomalyRuleRepository) *CompareCapturesUseCase {
	return &CompareCapturesUseCase{reader: captureReader{captures: captures, rules: rules}}
}

// Execute compares the captures.
func (u *CompareCapturesUseCase) Execute(ctx context.Context, input CompareCapturesInput) (entities.NetworkComparison, error) {
	before, err := u.analyzed(ctx, input.Before)
	if err != nil {
		return entities.NetworkComparison{}, err
	}
	after, err := u.analyzed(ctx, input.After)
	if err != nil {
		return entities.NetworkComparison{}, err
	}
	return u.reader.analysis.Compare(before.Summary, before.Capture, after.Summary, after.Capture), nil
}

func (u *CompareCapturesUseCase) analyzed(ctx context.Context, id string) (CaptureAnalysis, error) {
	capture, record, err := u.reader.load(ctx, id)
	if err != nil {
		return CaptureAnalysis{}, err
	}
	return u.reader.analyze(ctx, capture, record)
}

// RemoveCaptureUseCase deletes a capture from the local store.
type RemoveCaptureUseCase struct {
	captures interfaces.NetworkCaptureRepository
}

// NewRemoveCaptureUseCase creates the use case.
func NewRemoveCaptureUseCase(captures interfaces.NetworkCaptureRepository) *RemoveCaptureUseCase {
	return &RemoveCaptureUseCase{captures: captures}
}

// Execute removes the capture.
func (u *RemoveCaptureUseCase) Execute(ctx context.Context, id string) error {
	if !captureIdentifier.MatchString(id) {
		return domainerrors.New(domainerrors.NetworkCaptureNotFound, id)
	}
	return u.captures.Remove(ctx, id)
}

// InspectRequestInput names one request of one capture.
type InspectRequestInput struct {
	ID      string
	Request string
}

// InspectRequestUseCase returns one sanitized request with its headers, cookies names and bodies.
type InspectRequestUseCase struct {
	reader captureReader
}

// NewInspectRequestUseCase creates the use case.
func NewInspectRequestUseCase(captures interfaces.NetworkCaptureRepository) *InspectRequestUseCase {
	return &InspectRequestUseCase{reader: captureReader{captures: captures}}
}

// Execute finds the request.
func (u *InspectRequestUseCase) Execute(ctx context.Context, input InspectRequestInput) (entities.NetworkRequest, error) {
	capture, _, err := u.reader.load(ctx, input.ID)
	if err != nil {
		return entities.NetworkRequest{}, err
	}
	return u.find(capture, input.Request)
}

func (u *InspectRequestUseCase) find(capture entities.NetworkCapture, id string) (entities.NetworkRequest, error) {
	for _, request := range capture.Requests {
		if request.ID == id {
			return request, nil
		}
	}
	return entities.NetworkRequest{}, domainerrors.New(domainerrors.NetworkQueryInvalid, "the capture has no request "+id)
}

// ShowCaptureUseCase returns a capture as stored, for the waterfall and for replay.
type ShowCaptureUseCase struct {
	reader captureReader
}

// NewShowCaptureUseCase creates the use case.
func NewShowCaptureUseCase(captures interfaces.NetworkCaptureRepository) *ShowCaptureUseCase {
	return &ShowCaptureUseCase{reader: captureReader{captures: captures}}
}

// Execute reads the capture and its record.
func (u *ShowCaptureUseCase) Execute(ctx context.Context, id string) (entities.NetworkCapture, entities.NetworkCaptureRecord, error) {
	return u.reader.load(ctx, id)
}
