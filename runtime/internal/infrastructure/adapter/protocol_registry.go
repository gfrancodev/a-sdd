package adapter

import (
	"encoding/json"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// Identifiers of the hook protocols an adapter can name in its events element.
const (
	ProtocolAntigravity = "antigravity"
	ProtocolClaudeCode  = "claude-code"
	ProtocolCodex       = "codex"
	ProtocolCopilot     = "copilot"
	ProtocolCursor      = "cursor"
	ProtocolGrokBuild   = "grok-build"
	ProtocolBridge      = "bridge"
)

// answerModel is the JSON a harness reads from the standard output of a hook.
type answerModel interface{ isAnswer() }

// answerMarker marks a struct as an answer model.
type answerMarker struct{}

func (answerMarker) isAnswer() {}

// answerWriter builds the answer of one canonical event. It returns no model when the
// harness expects no output.
type answerWriter func(event entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool)

// hookProtocol is the protocol of one harness: one payload reader and one answer writer
// for each canonical event the harness can act on.
type hookProtocol struct {
	payloadReader
	writers map[string]answerWriter
}

// Answer writes the verdict in the JSON of the harness. An event the harness cannot act
// on, or a verdict that needs no output, is an empty answer with exit code zero.
func (p hookProtocol) Answer(event entities.AdapterEvent, verdict entities.AdapterHookVerdict) entities.AdapterHookAnswer {
	writer, found := p.writers[event.Canonical]
	if !found {
		return entities.AdapterHookAnswer{}
	}
	model, written := writer(event, verdict)
	if !written {
		return entities.AdapterHookAnswer{}
	}
	output, err := json.Marshal(model)
	if err != nil {
		return entities.AdapterHookAnswer{}
	}
	return entities.AdapterHookAnswer{Output: append(output, '\n')}
}

// ProtocolRegistry holds the hook protocols of the harnesses by identifier.
type ProtocolRegistry struct {
	protocols map[string]interfaces.AdapterProtocol
}

// NewProtocolRegistry creates the registry with every protocol the runtime speaks.
func NewProtocolRegistry() *ProtocolRegistry {
	return &ProtocolRegistry{protocols: map[string]interfaces.AdapterProtocol{
		ProtocolAntigravity: hookProtocol{writers: antigravityWriters()},
		ProtocolClaudeCode:  hookProtocol{writers: claudeWriters(claudePermission)},
		ProtocolCodex:       hookProtocol{writers: claudeWriters(codexPermission)},
		ProtocolCopilot:     hookProtocol{writers: copilotWriters()},
		ProtocolCursor:      hookProtocol{writers: cursorWriters()},
		ProtocolGrokBuild:   hookProtocol{writers: grokWriters()},
		ProtocolBridge:      hookProtocol{writers: bridgeWriters()},
	}}
}

// Protocol returns the protocol with the identifier.
func (r *ProtocolRegistry) Protocol(identifier string) (interfaces.AdapterProtocol, bool) {
	protocol, found := r.protocols[identifier]
	return protocol, found
}

func denied(verdict entities.AdapterHookVerdict) bool {
	return verdict.Decision == policies.GuardDeny
}

func allowed(verdict entities.AdapterHookVerdict) bool {
	return verdict.Decision == policies.GuardAllow || verdict.Decision == ""
}
