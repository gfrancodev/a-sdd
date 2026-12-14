package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// AuditTransitionResponse is one state change.
type AuditTransitionResponse struct {
	Sequence   int64  `json:"sequence"`
	Entity     string `json:"entity"`
	ID         string `json:"id"`
	Demand     string `json:"demand,omitempty"`
	From       string `json:"from"`
	To         string `json:"to"`
	Transition string `json:"transition"`
	Actor      string `json:"actor"`
	At         string `json:"at"`
}

// AuditResponse is the audit trail, newest first. The payload of an event stays in the runtime.
type AuditResponse struct {
	Transitions []AuditTransitionResponse `json:"transitions"`
	Events      []StudioEventResponse     `json:"events"`
}

// Lines renders the trail as text, changes first and events after.
func (r AuditResponse) Lines() []string {
	lines := make([]string, 0, len(r.Transitions)+len(r.Events)+2)
	lines = append(lines, fmt.Sprintf("transitions: %d", len(r.Transitions)))
	for _, change := range r.Transitions {
		from := change.From
		if from == "" {
			from = "(new)"
		}
		lines = append(lines, strings.TrimSpace(fmt.Sprintf("%6d %s %-8s %-10s %s -> %s by %s %s", change.Sequence, change.At, change.Entity, change.ID, from, change.To, change.Actor, change.Demand)))
	}
	lines = append(lines, fmt.Sprintf("events: %d", len(r.Events)))
	for _, event := range r.Events {
		lines = append(lines, strings.TrimSpace(fmt.Sprintf("%6d %s %-28s %s %s", event.Sequence, event.At, event.Event, event.Demand, event.Task)))
	}
	return lines
}

// AuditMapper builds the output contract of the audit trail.
type AuditMapper struct{}

// ToResponse maps the trail.
func (AuditMapper) ToResponse(trail entities.AuditTrail) AuditResponse {
	response := AuditResponse{Transitions: make([]AuditTransitionResponse, 0, len(trail.Transitions)), Events: make([]StudioEventResponse, 0, len(trail.Events))}
	for _, change := range trail.Transitions {
		response.Transitions = append(response.Transitions, AuditTransitionResponse{Sequence: change.Sequence, Entity: change.Entity, ID: change.ID, Demand: change.Demand, From: change.From, To: change.To, Transition: change.Transition, Actor: change.Actor, At: change.At})
	}
	for _, event := range trail.Events {
		response.Events = append(response.Events, StudioEventResponse{Sequence: event.Sequence, Event: event.Event, Demand: event.Demand, Task: event.Task, At: event.At})
	}
	return response
}
