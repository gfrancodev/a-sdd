package adapter

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	payloadHarness = "harness"
	payloadNative  = "native"
	payloadTool    = "tool"
	payloadCommand = "command"
	payloadPath    = "path"
	payloadAccess  = "access"

	unmappedNotice = "asdd: no adapter maps this event, nothing was done: "
	skippedNotice  = "asdd: the event could not be handled and it does not block, nothing was done: "
	stopNotice     = "asdd: the stop could not be judged while a stop hook is already active, so the agent may stop: "
	unmappedDetail = ": no adapter maps this guard event, so it fails closed"
)

// DispatchHookInput is one hook call of a harness.
type DispatchHookInput struct {
	Harness string
	Event   string
	Payload []byte
}

// route is where a hook call goes: the mapped event and the protocol of the harness.
type route struct {
	harness  string
	event    entities.AdapterEvent
	protocol interfaces.AdapterProtocol
}

// toolCall is one thing a tool does that a guard judges.
type toolCall struct {
	command string
	path    string
	access  string
}

type judgement func(ctx context.Context, controls HookControls, hook entities.AdapterHookInput) (entities.AdapterHookVerdict, error)

// DispatchHookUseCase translates one hook call of a harness: it maps the native event to
// a canonical one, runs the guard of that event and its hooks, and writes the answer in
// the protocol of the harness.
type DispatchHookUseCase struct {
	adapters   interfaces.AdapterRepository
	protocols  interfaces.AdapterProtocolRegistry
	provider   HookControlProvider
	policy     policies.AdapterHookPolicy
	judgements map[string]judgement
	orients    map[string]bool
}

// NewDispatchHookUseCase creates the use case.
func NewDispatchHookUseCase(adapters interfaces.AdapterRepository, protocols interfaces.AdapterProtocolRegistry, provider HookControlProvider) *DispatchHookUseCase {
	useCase := &DispatchHookUseCase{adapters: adapters, protocols: protocols, provider: provider}
	useCase.judgements = map[string]judgement{
		policies.AdapterEventToolBefore:      useCase.judgeToolUse,
		policies.AdapterEventSessionStopping: useCase.judgeCompletion,
	}
	useCase.orients = map[string]bool{policies.AdapterEventSessionStarted: true, policies.AdapterEventContextInject: true}
	return useCase
}

// Execute answers the hook call. A blocking event that cannot be judged is refused in
// the protocol of the harness. An unmapped guard event fails with the blocking exit code.
// A project that did not adopt A-SDD gets the answer of an allowed call and nothing else:
// no guard, no hook and no orientation, so a package installed for the user stays
// dormant in every project that never asked for it.
func (u *DispatchHookUseCase) Execute(ctx context.Context, input DispatchHookInput) (entities.AdapterHookAnswer, error) {
	target, known := u.resolve(ctx, input)
	if !known {
		return u.refuseUnknown(input)
	}
	hook, err := u.read(target, input)
	if err != nil {
		return u.fail(target, hook, err), nil
	}
	controls, err := u.bind(ctx, hook)
	if err != nil {
		return u.fail(target, hook, err), nil
	}
	defer controls.Close()
	if u.dormant(ctx, controls) {
		return u.answer(target, u.policy.Allowed()), nil
	}
	verdict, err := u.judge(ctx, controls, target, hook)
	if err != nil {
		return u.fail(target, hook, err), nil
	}
	verdict, err = u.notify(ctx, controls, target, hook, verdict)
	if err != nil {
		return u.fail(target, hook, err), nil
	}
	verdict, err = u.orient(ctx, controls, target, verdict)
	if err != nil {
		return u.fail(target, hook, err), nil
	}
	return u.answer(target, verdict), nil
}

func (u *DispatchHookUseCase) resolve(ctx context.Context, input DispatchHookInput) (route, bool) {
	adapter, err := u.adapters.Load(ctx, input.Harness)
	if err != nil {
		return route{}, false
	}
	event, mapped := adapter.Event(input.Event)
	protocol, spoken := u.protocols.Protocol(adapter.Protocol)
	return route{harness: adapter.Harness, event: event, protocol: protocol}, mapped && spoken
}

// refuseUnknown handles a harness or an event no adapter maps. The harness and the event
// come from the command line of the hook, never from the payload.
func (u *DispatchHookUseCase) refuseUnknown(input DispatchHookInput) (entities.AdapterHookAnswer, error) {
	label := input.Harness + " " + input.Event
	if u.policy.LooksLikeGuard(input.Event) {
		return entities.AdapterHookAnswer{}, domainerrors.New(domainerrors.HookDispatchRefused, label+unmappedDetail)
	}
	return entities.AdapterHookAnswer{Message: unmappedNotice + label}, nil
}

func (u *DispatchHookUseCase) read(target route, input DispatchHookInput) (entities.AdapterHookInput, error) {
	return target.protocol.Read(target.event, input.Payload)
}

func (u *DispatchHookUseCase) bind(ctx context.Context, hook entities.AdapterHookInput) (HookControls, error) {
	return u.provider.For(ctx, hook.ProjectDirectory)
}

func (u *DispatchHookUseCase) dormant(ctx context.Context, controls HookControls) bool {
	return !controls.Adopted(ctx)
}

func (u *DispatchHookUseCase) judge(ctx context.Context, controls HookControls, target route, hook entities.AdapterHookInput) (entities.AdapterHookVerdict, error) {
	judge, guarded := u.judgements[target.event.Canonical]
	if !guarded {
		return u.policy.Allowed(), nil
	}
	return judge(ctx, controls, hook)
}

// notify runs the hooks of the canonical event. A project without A-SDD state has no
// hooks to run and must not get state from a hook call, so it is skipped.
func (u *DispatchHookUseCase) notify(ctx context.Context, controls HookControls, target route, hook entities.AdapterHookInput, verdict entities.AdapterHookVerdict) (entities.AdapterHookVerdict, error) {
	if !controls.Initialized(ctx) {
		return verdict, nil
	}
	run, err := controls.RunHooks(ctx, target.event.Canonical, eventPayload(target, hook))
	if err != nil {
		return verdict, err
	}
	if !run.Blocked() || !target.event.Blocking {
		return verdict, nil
	}
	return u.policy.Stricter(verdict, u.policy.HookFailure(failedHook(run))), nil
}

func (u *DispatchHookUseCase) orient(ctx context.Context, controls HookControls, target route, verdict entities.AdapterHookVerdict) (entities.AdapterHookVerdict, error) {
	if !u.orients[target.event.Canonical] {
		return verdict, nil
	}
	orientation, err := controls.Orient(ctx)
	if err != nil {
		return verdict, err
	}
	verdict.Context = u.policy.Orientation(orientation)
	return verdict, nil
}

func (u *DispatchHookUseCase) answer(target route, verdict entities.AdapterHookVerdict) entities.AdapterHookAnswer {
	return target.protocol.Answer(target.event, verdict)
}

// fail answers a hook call that could not be handled. A blocking event is refused in the
// protocol of the harness, except a stop that is already being continued, which would
// loop. The message names the catalog entry of the failure and never the payload.
func (u *DispatchHookUseCase) fail(target route, hook entities.AdapterHookInput, err error) entities.AdapterHookAnswer {
	cause := string(domainerrors.From(err).Definition().Identifier)
	label := target.harness + " " + target.event.Native + " (" + cause + ")"
	if !target.event.Blocking {
		return entities.AdapterHookAnswer{Message: skippedNotice + label}
	}
	if hook.Continuing {
		return entities.AdapterHookAnswer{Message: stopNotice + label}
	}
	return target.protocol.Answer(target.event, u.policy.Refusal(cause))
}

func (u *DispatchHookUseCase) judgeToolUse(ctx context.Context, controls HookControls, hook entities.AdapterHookInput) (entities.AdapterHookVerdict, error) {
	verdict := u.policy.Allowed()
	for _, call := range toolCalls(hook) {
		decision, err := controls.GuardToolUse(ctx, call.command, call.path, call.access)
		if err != nil {
			return verdict, err
		}
		verdict = u.policy.Stricter(verdict, u.policy.Verdict(decision))
	}
	return verdict, nil
}

func (u *DispatchHookUseCase) judgeCompletion(ctx context.Context, controls HookControls, _ entities.AdapterHookInput) (entities.AdapterHookVerdict, error) {
	decision, err := controls.GuardCompletion(ctx)
	if err != nil {
		return u.policy.Allowed(), err
	}
	return u.policy.Verdict(decision), nil
}

// toolCalls splits a tool call into what the guards judge one by one: the command, and
// each path with the access the tool needs.
func toolCalls(hook entities.AdapterHookInput) []toolCall {
	calls := []toolCall{}
	if hook.Command != "" {
		calls = append(calls, toolCall{command: hook.Command})
	}
	for _, path := range hook.Paths {
		calls = append(calls, toolCall{path: path, access: hook.Access})
	}
	return calls
}

// eventPayload is what the hooks of the event receive: only the fields the guards read.
func eventPayload(target route, hook entities.AdapterHookInput) map[string]string {
	payload := map[string]string{payloadHarness: target.harness, payloadNative: target.event.Native}
	fields := map[string]string{payloadTool: hook.Tool, payloadCommand: hook.Command, payloadPath: firstPath(hook.Paths)}
	for key, value := range fields {
		if value != "" {
			payload[key] = value
		}
	}
	if len(hook.Paths) > 0 {
		payload[payloadAccess] = hook.Access
	}
	return payload
}

func firstPath(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	return paths[0]
}

func failedHook(run entities.HookRun) string {
	for _, result := range run.Results {
		if result.Mandatory && result.Status == entities.OutcomeFailed {
			return result.Hook.ID
		}
	}
	return run.Event
}
