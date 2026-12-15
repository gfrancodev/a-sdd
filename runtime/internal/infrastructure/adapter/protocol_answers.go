package adapter

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	decisionBlock       = "block"
	askUnsupported      = "The user must approve this action and this hook cannot ask, so it is denied. "
	cursorShellEvent    = "beforeShellExecution"
	bridgeDecisionNone  = policies.GuardAllow
	antigravityForceAsk = "force_ask"
	antigravityContinue = "continue"
)

// antigravityDecisions are the decisions of Antigravity for the verdicts that object to a tool call.
var antigravityDecisions = map[string]string{policies.GuardDeny: policies.GuardDeny, policies.GuardAsk: antigravityForceAsk}

// blockModel stops a prompt, a stop or a compaction in Claude Code, Codex, Copilot and Grok Build.
type blockModel struct {
	answerMarker
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

type claudeSpecificModel struct {
	HookEventName            string `json:"hookEventName"`
	PermissionDecision       string `json:"permissionDecision,omitempty"`
	PermissionDecisionReason string `json:"permissionDecisionReason,omitempty"`
	AdditionalContext        string `json:"additionalContext,omitempty"`
}

// claudeOutputModel is the hookSpecificOutput envelope of Claude Code and Codex.
type claudeOutputModel struct {
	answerMarker
	HookSpecificOutput claudeSpecificModel `json:"hookSpecificOutput"`
}

type copilotPermissionModel struct {
	answerMarker
	PermissionDecision       string `json:"permissionDecision"`
	PermissionDecisionReason string `json:"permissionDecisionReason,omitempty"`
}

type copilotContextModel struct {
	answerMarker
	AdditionalContext string `json:"additionalContext"`
}

type cursorPermissionModel struct {
	answerMarker
	Permission   string `json:"permission"`
	UserMessage  string `json:"user_message,omitempty"`
	AgentMessage string `json:"agent_message,omitempty"`
}

type cursorFollowupModel struct {
	answerMarker
	FollowupMessage string `json:"followup_message,omitempty"`
}

type cursorContextModel struct {
	answerMarker
	AdditionalContext string `json:"additional_context,omitempty"`
}

type cursorPromptModel struct {
	answerMarker
	Continue    bool   `json:"continue"`
	UserMessage string `json:"user_message,omitempty"`
}

type grokDecisionModel struct {
	answerMarker
	Decision string `json:"decision"`
	Reason   string `json:"reason,omitempty"`
}

type grokMessageModel struct {
	answerMarker
	SystemMessage string `json:"systemMessage"`
}

// antigravityDecisionModel is the answer of a PreToolUse and of a Stop hook of Antigravity.
type antigravityDecisionModel struct {
	answerMarker
	Decision string `json:"decision"`
	Reason   string `json:"reason,omitempty"`
}

// antigravityEmptyModel is the empty object Antigravity reads as an answer that changes nothing.
type antigravityEmptyModel struct {
	answerMarker
}

type antigravitySystemMessageModel struct {
	SystemMessage string `json:"systemMessage"`
}

type antigravityStepModel struct {
	SystemMessage antigravitySystemMessageModel `json:"systemMessage"`
}

// antigravityInjectModel adds steps to the conversation, as a SessionStart hook may.
type antigravityInjectModel struct {
	answerMarker
	InjectSteps []antigravityStepModel `json:"injectSteps"`
}

// bridgeModel is the neutral answer the generated OpenCode and OpenClaw plugins read.
type bridgeModel struct {
	answerMarker
	Decision string `json:"decision"`
	Reason   string `json:"reason,omitempty"`
	Context  string `json:"context,omitempty"`
}

// claudeWriters is the answer table of Claude Code. Codex shares it with its own
// permission writer, because Codex hooks cannot ask.
func claudeWriters(permission answerWriter) map[string]answerWriter {
	return map[string]answerWriter{
		policies.AdapterEventToolBefore:        permission,
		policies.AdapterEventSessionStopping:   blockOnDeny,
		policies.AdapterEventSubagentStopped:   blockOnDeny,
		policies.AdapterEventContextCompacting: blockOnDeny,
		policies.AdapterEventPromptSubmitted:   claudePrompt,
		policies.AdapterEventSessionStarted:    claudeContext,
		policies.AdapterEventContextInject:     claudeContext,
		policies.AdapterEventSubagentStarted:   claudeContext,
	}
}

// claudePermission never writes an explicit allow: an allow from a hook would skip the
// permission prompt of the user, and A-SDD only adds restrictions.
func claudePermission(event entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	if allowed(verdict) {
		return nil, false
	}
	return claudeOutputModel{HookSpecificOutput: claudeSpecificModel{HookEventName: event.Native, PermissionDecision: verdict.Decision, PermissionDecisionReason: verdict.Reason}}, true
}

func codexPermission(event entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	return claudePermission(event, askAsDeny(verdict))
}

func claudePrompt(event entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	if denied(verdict) {
		return blockOnDeny(event, verdict)
	}
	return claudeContext(event, verdict)
}

func claudeContext(event entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	if verdict.Context == "" {
		return nil, false
	}
	return claudeOutputModel{HookSpecificOutput: claudeSpecificModel{HookEventName: event.Native, AdditionalContext: verdict.Context}}, true
}

func blockOnDeny(_ entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	if !denied(verdict) {
		return nil, false
	}
	return blockModel{Decision: decisionBlock, Reason: verdict.Reason}, true
}

func copilotWriters() map[string]answerWriter {
	return map[string]answerWriter{
		policies.AdapterEventToolBefore:      copilotPermission,
		policies.AdapterEventSessionStopping: blockOnDeny,
		policies.AdapterEventSubagentStopped: blockOnDeny,
		policies.AdapterEventSessionStarted:  copilotContext,
		policies.AdapterEventContextInject:   copilotContext,
		policies.AdapterEventSubagentStarted: copilotContext,
	}
}

func copilotPermission(_ entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	if allowed(verdict) {
		return nil, false
	}
	return copilotPermissionModel{PermissionDecision: verdict.Decision, PermissionDecisionReason: verdict.Reason}, true
}

func copilotContext(_ entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	if verdict.Context == "" {
		return nil, false
	}
	return copilotContextModel{AdditionalContext: verdict.Context}, true
}

func cursorWriters() map[string]answerWriter {
	return map[string]answerWriter{
		policies.AdapterEventToolBefore:      cursorPermission,
		policies.AdapterEventSubagentStarted: cursorPermission,
		policies.AdapterEventSessionStopping: cursorFollowup,
		policies.AdapterEventSubagentStopped: cursorFollowup,
		policies.AdapterEventSessionStarted:  cursorContext,
		policies.AdapterEventContextInject:   cursorContext,
		policies.AdapterEventPromptSubmitted: cursorPrompt,
	}
}

// cursorPermission always writes JSON, because Cursor blocks a permission hook that
// prints none. Only beforeShellExecution enforces ask, so ask is a deny everywhere else.
func cursorPermission(event entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	if allowed(verdict) {
		return cursorPermissionModel{Permission: policies.GuardAllow}, true
	}
	if event.Native != cursorShellEvent {
		verdict = askAsDeny(verdict)
	}
	return cursorPermissionModel{Permission: verdict.Decision, UserMessage: verdict.Reason, AgentMessage: verdict.Reason}, true
}

func cursorFollowup(_ entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	if !denied(verdict) {
		return cursorFollowupModel{}, true
	}
	return cursorFollowupModel{FollowupMessage: verdict.Reason}, true
}

func cursorContext(_ entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	return cursorContextModel{AdditionalContext: verdict.Context}, true
}

func cursorPrompt(_ entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	if denied(verdict) {
		return cursorPromptModel{Continue: false, UserMessage: verdict.Reason}, true
	}
	return cursorPromptModel{Continue: true}, true
}

func grokWriters() map[string]answerWriter {
	return map[string]answerWriter{
		policies.AdapterEventToolBefore:      grokPermission,
		policies.AdapterEventSessionStopping: blockOnDeny,
		policies.AdapterEventSubagentStopped: blockOnDeny,
		policies.AdapterEventPromptSubmitted: blockOnDeny,
		policies.AdapterEventSessionStarted:  grokMessage,
	}
}

func grokPermission(_ entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	if allowed(verdict) {
		return nil, false
	}
	return grokDecisionModel{Decision: verdict.Decision, Reason: verdict.Reason}, true
}

// grokMessage shows the orientation to the user: SessionStart of Grok Build is passive
// and only reads systemMessage.
func grokMessage(_ entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	if verdict.Context == "" {
		return nil, false
	}
	return grokMessageModel{SystemMessage: verdict.Context}, true
}

// antigravityWriters answer every event the adapter registers with a JSON object, because
// Antigravity expects one from a hook that exits with code zero.
func antigravityWriters() map[string]answerWriter {
	return map[string]answerWriter{
		policies.AdapterEventToolBefore:      antigravityPermission,
		policies.AdapterEventToolAfter:       antigravityEmpty,
		policies.AdapterEventSessionStopping: antigravityStop,
		policies.AdapterEventSessionStarted:  antigravityContext,
	}
}

// antigravityPermission always names the decision: before version 1.5.30 Antigravity denied a
// tool call whose hook printed an object without one.
func antigravityPermission(_ entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	if allowed(verdict) {
		return antigravityDecisionModel{Decision: policies.GuardAllow}, true
	}
	return antigravityDecisionModel{Decision: antigravityDecision(verdict.Decision), Reason: verdict.Reason}, true
}

// antigravityDecision writes ask as force_ask, so an approval the user saved for the same
// command never answers what A-SDD asks the owner. A decision Antigravity would not know is a
// deny, because Antigravity lets the call through on a decision it does not recognize.
func antigravityDecision(decision string) string {
	native, known := antigravityDecisions[decision]
	if !known {
		return policies.GuardDeny
	}
	return native
}

// antigravityStop keeps the agent working with the reason as a system message. Antigravity
// stops honoring continue after a number of consecutive continuations, so the loop ends.
func antigravityStop(_ entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	if !denied(verdict) {
		return antigravityEmptyModel{}, true
	}
	return antigravityDecisionModel{Decision: antigravityContinue, Reason: verdict.Reason}, true
}

// antigravityContext gives the orientation to the model as a system message step.
func antigravityContext(_ entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	if verdict.Context == "" {
		return antigravityEmptyModel{}, true
	}
	step := antigravityStepModel{SystemMessage: antigravitySystemMessageModel{SystemMessage: verdict.Context}}
	return antigravityInjectModel{InjectSteps: []antigravityStepModel{step}}, true
}

func antigravityEmpty(_ entities.AdapterEvent, _ entities.AdapterHookVerdict) (answerModel, bool) {
	return antigravityEmptyModel{}, true
}

func bridgeWriters() map[string]answerWriter {
	writers := map[string]answerWriter{}
	for _, canonical := range []string{
		policies.AdapterEventToolBefore, policies.AdapterEventToolAfter, policies.AdapterEventSessionStarted,
		policies.AdapterEventSessionStopping, policies.AdapterEventSessionEnded, policies.AdapterEventPromptSubmitted,
		policies.AdapterEventContextInject, policies.AdapterEventContextCompacting,
		policies.AdapterEventSubagentStarted, policies.AdapterEventSubagentStopped,
	} {
		writers[canonical] = bridgeAnswer
	}
	return writers
}

func bridgeAnswer(_ entities.AdapterEvent, verdict entities.AdapterHookVerdict) (answerModel, bool) {
	decision := verdict.Decision
	if decision == "" {
		decision = bridgeDecisionNone
	}
	return bridgeModel{Decision: decision, Reason: verdict.Reason, Context: verdict.Context}, true
}

func askAsDeny(verdict entities.AdapterHookVerdict) entities.AdapterHookVerdict {
	if verdict.Decision != policies.GuardAsk {
		return verdict
	}
	verdict.Decision = policies.GuardDeny
	verdict.Reason = askUnsupported + verdict.Reason
	return verdict
}
