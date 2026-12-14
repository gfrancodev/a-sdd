package workspace

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// CleanupRequest asks to remove the temporary resources of a demand, or one of them.
// A dry run decides and changes nothing. OwnerAsked says the owner ordered the removal,
// which matters when governance does not allow automatic cleanup.
type CleanupRequest struct {
	Demand     string
	Target     string
	DryRun     bool
	OwnerAsked bool
	Governance entities.EffectiveGovernance
}

// CleanupReport is what the safe cleanup decided and did.
type CleanupReport struct {
	Demand   string
	DryRun   bool
	Refusal  string
	Verdicts []entities.CleanupVerdict
}

// Removed counts the resources that no longer exist after the cleanup.
func (r CleanupReport) Removed() int {
	return r.count(entities.CleanupRemoved) + r.count(entities.CleanupGone)
}

// Held counts the resources the cleanup kept because removing them was not proven safe.
func (r CleanupReport) Held() int {
	return r.count(entities.CleanupPreserve) + r.count(entities.CleanupKeep)
}

func (r CleanupReport) count(outcome string) int {
	total := 0
	for _, verdict := range r.Verdicts {
		if verdict.Outcome == outcome {
			total++
		}
	}
	return total
}

// Cleaner removes the resources of the runtime through the safe cleanup gate: owned, not in
// use, clean, integrated, evidence preserved and unlocked. What fails a check is preserved
// with the check as the reason. Nothing is forced and nothing foreign is touched.
type Cleaner struct {
	reader   interfaces.WorkingCopyReader
	writer   interfaces.WorkingCopyWriter
	register *ResourceRegister
	checks   *SafetyChecks
	locator  *Locator
	gates    *services.GateService
	hooks    *services.HookService
	protocol interfaces.ProtocolRepository
	store    interfaces.StateStore
	rules    policies.WorkspaceCleanupRules
}

// NewCleaner creates the collaborator.
func NewCleaner(reader interfaces.WorkingCopyReader, writer interfaces.WorkingCopyWriter, register *ResourceRegister, checks *SafetyChecks, locator *Locator, gates *services.GateService, hooks *services.HookService, protocol interfaces.ProtocolRepository, store interfaces.StateStore) *Cleaner {
	return &Cleaner{reader: reader, writer: writer, register: register, checks: checks, locator: locator, gates: gates, hooks: hooks, protocol: protocol, store: store}
}

// Clean decides the fate of every selected resource and, unless it is a dry run, carries it out.
func (c *Cleaner) Clean(ctx context.Context, request CleanupRequest) (CleanupReport, error) {
	report := CleanupReport{Demand: request.Demand, DryRun: request.DryRun}
	selected, err := c.selection(ctx, request)
	if err != nil {
		return report, err
	}
	report.Refusal, err = c.tooEarly(ctx, selected)
	if report.Refusal != "" || err != nil {
		return report, err
	}
	rules := settings{request.Governance}
	for _, resource := range c.rules.Ordered(selected) {
		verdict, err := c.judge(ctx, resource, request, rules)
		if err != nil {
			return report, err
		}
		report.Verdicts = append(report.Verdicts, verdict)
	}
	if request.DryRun || len(report.Verdicts) == 0 {
		return report, nil
	}
	if err := c.settle(ctx, report.Verdicts); err != nil {
		return report, err
	}
	_, err = c.hooks.Emit(ctx, eventCleanupCompleted, entities.ScopeContext{DemandID: request.Demand}, map[string]string{})
	return report, err
}

// settle carries out the verdicts in two passes: first what must be preserved, so that the
// gate then judges only what is about to be removed; then the removals, in cleanup order.
func (c *Cleaner) settle(ctx context.Context, verdicts []entities.CleanupVerdict) error {
	for index, verdict := range verdicts {
		if verdict.Outcome != entities.CleanupPreserve {
			continue
		}
		preserved, err := c.preserve(ctx, verdict, verdict.Reason)
		if err != nil {
			return err
		}
		verdicts[index] = preserved
	}
	for index, verdict := range verdicts {
		if verdict.Outcome != entities.CleanupRemove && verdict.Outcome != entities.CleanupGone {
			continue
		}
		settled, err := c.carryOut(ctx, verdict)
		if err != nil {
			return err
		}
		verdicts[index] = settled
	}
	return nil
}

// selection returns the resources the request is about. A target the register does not know
// is not a resource of the runtime, and the runtime refuses to touch it.
func (c *Cleaner) selection(ctx context.Context, request CleanupRequest) ([]entities.WorkspaceResource, error) {
	if request.Target == "" {
		return c.live(ctx, request.Demand)
	}
	resource, found, err := c.register.Find(ctx, request.Target, c.locator.Relative(c.locator.Absolute(request.Target)))
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, domainerrors.New(domainerrors.ResourceNotOwned, request.Target+" is not in the register: the runtime did not create it and does not remove it")
	}
	if resource.State == entities.ResourceRemoved {
		return nil, domainerrors.New(domainerrors.WorkspaceResourceStateInvalid, resource.ID+" was already removed")
	}
	return []entities.WorkspaceResource{resource}, nil
}

func (c *Cleaner) live(ctx context.Context, demand string) ([]entities.WorkspaceResource, error) {
	resources, err := c.register.Of(ctx, demand)
	if err != nil {
		return nil, err
	}
	live := []entities.WorkspaceResource{}
	for _, resource := range resources {
		if resource.State != entities.ResourceRemoved && resource.State != entities.ResourcePlanned {
			live = append(live, resource)
		}
	}
	return live, nil
}

// tooEarly refuses the cleanup of a demand whose delivery still needs its resources.
func (c *Cleaner) tooEarly(ctx context.Context, resources []entities.WorkspaceResource) (string, error) {
	judged := map[string]bool{}
	for _, resource := range resources {
		if resource.Demand == "" || judged[resource.Demand] {
			continue
		}
		judged[resource.Demand] = true
		if _, recorded := c.locator.Demand(ctx, resource.Demand); !recorded {
			continue
		}
		finished, err := c.finished(ctx, resource.Demand)
		if err != nil {
			return "", err
		}
		if finished {
			continue
		}
		gate, err := c.gates.Evaluate(ctx, GateDeliverySatisfied, entities.ScopeContext{DemandID: resource.Demand})
		if err != nil {
			return "", err
		}
		if !gate.Passed() {
			return "the delivery of " + resource.Demand + " still needs its resources: " + failures(gate) + ". The cleanup starts after the delivery target is reached", nil
		}
	}
	return "", nil
}

// finished reports whether a demand reached a terminal state, where nothing is delivered anymore.
func (c *Cleaner) finished(ctx context.Context, demand string) (bool, error) {
	machine, err := c.protocol.StateMachine(ctx, services.EntityDemand)
	if err != nil {
		return false, err
	}
	current, found, err := c.store.State(ctx, services.EntityDemand, "", demand)
	if err != nil || !found {
		return false, err
	}
	state, known := machine.State(current)
	return known && state.Terminal, nil
}

// judge runs the checks of one resource and decides its outcome without changing anything.
func (c *Cleaner) judge(ctx context.Context, resource entities.WorkspaceResource, request CleanupRequest, rules settings) (entities.CleanupVerdict, error) {
	if !c.checks.Exists(ctx, resource) {
		return entities.CleanupVerdict{Resource: resource, Outcome: entities.CleanupGone, Reason: goneText}, nil
	}
	checks, err := c.checks.All(ctx, resource, request.Governance)
	if err != nil {
		return entities.CleanupVerdict{}, err
	}
	verdict := c.rules.Verdict(resource, checks, rules.enabledByDefault(PolicyCleanupAutomatic), request.OwnerAsked)
	if verdict.Outcome != entities.CleanupRemove {
		return verdict, nil
	}
	if resource.Kind == entities.ResourceKindBranch && !rules.enabledByDefault(PolicyDeleteMergedBranches) {
		verdict.Outcome, verdict.Reason = entities.CleanupPreserve, "governance keeps local branches after the cleanup"
		return verdict, nil
	}
	if resource.Kind != entities.ResourceKindWorktree && resource.Kind != entities.ResourceKindBranch {
		verdict.Outcome = entities.CleanupKeep
		verdict.Reason = "the runtime does not delete a " + resource.Kind + ": remove it, then run asdd resource release " + resource.ID + " --removed"
	}
	return verdict, nil
}

// carryOut removes one resource: release it, pass the gate, remove what exists and record
// the removal. A refusal of Git preserves the resource with what Git said.
func (c *Cleaner) carryOut(ctx context.Context, verdict entities.CleanupVerdict) (entities.CleanupVerdict, error) {
	released, err := c.release(ctx, verdict.Resource)
	verdict.Resource = released
	if err != nil {
		return verdict, err
	}
	gate, err := c.gates.Evaluate(ctx, GateSafeCleanup, entities.ScopeContext{DemandID: released.Demand, ResourceID: released.ID})
	if err != nil {
		return verdict, err
	}
	if !gate.Passed() {
		verdict.Outcome, verdict.Reason = entities.CleanupKeep, "the gate "+GateSafeCleanup+" refused: "+failures(gate)
		return verdict, nil
	}
	if refusal := c.delete(ctx, verdict); refusal != "" {
		return c.preserve(ctx, verdict, refusal)
	}
	removed, outcome, err := c.register.Move(ctx, released, transitionRemove, verdict.Reason)
	verdict.Resource = removed
	if err != nil {
		return verdict, err
	}
	if !outcome.Moved {
		verdict.Outcome, verdict.Reason = entities.CleanupKeep, "the gate "+GateSafeCleanup+" refused the record of the removal"
		return verdict, nil
	}
	if verdict.Outcome == entities.CleanupRemove {
		verdict.Outcome = entities.CleanupRemoved
	}
	return verdict, c.announce(ctx, removed)
}

// release brings a resource to idle, the only state a removal starts from.
func (c *Cleaner) release(ctx context.Context, resource entities.WorkspaceResource) (entities.WorkspaceResource, error) {
	current := resource
	var err error
	if current.State == entities.ResourcePreserved {
		current, _, err = c.register.Move(ctx, current, transitionReuse, "")
	}
	if err == nil && current.State == entities.ResourceActive {
		current, _, err = c.register.Move(ctx, current, transitionRelease, "")
	}
	return current, err
}

// delete removes what exists, never by force. It returns why Git refused, or nothing.
func (c *Cleaner) delete(ctx context.Context, verdict entities.CleanupVerdict) string {
	resource := verdict.Resource
	var failure error
	if verdict.Outcome == entities.CleanupGone && resource.Kind == entities.ResourceKindWorktree {
		_, failure = c.writer.PruneWorktrees(ctx)
	}
	if verdict.Outcome == entities.CleanupRemove && resource.Kind == entities.ResourceKindWorktree {
		_, failure = c.writer.RemoveWorktree(ctx, c.locator.Absolute(resource.Location))
	}
	if verdict.Outcome == entities.CleanupRemove && resource.Kind == entities.ResourceKindBranch {
		_, failure = c.writer.DeleteBranch(ctx, resource.Branch)
	}
	if failure != nil {
		return "Git refused the removal: " + failure.Error()
	}
	return ""
}

func (c *Cleaner) preserve(ctx context.Context, verdict entities.CleanupVerdict, reason string) (entities.CleanupVerdict, error) {
	verdict.Outcome, verdict.Reason = entities.CleanupPreserve, reason
	if verdict.Resource.State == entities.ResourcePreserved {
		return verdict, nil
	}
	preserved, _, err := c.register.Move(ctx, verdict.Resource, transitionPreserve, reason)
	verdict.Resource = preserved
	return verdict, err
}

func (c *Cleaner) announce(ctx context.Context, resource entities.WorkspaceResource) error {
	if resource.Kind != entities.ResourceKindWorktree {
		return nil
	}
	_, err := c.hooks.Emit(ctx, eventWorktreeRemoved, entities.ScopeContext{DemandID: resource.Demand}, map[string]string{payloadLocation: resource.Location, payloadBranch: resource.Branch})
	return err
}

func failures(gate entities.GateResult) string {
	messages := []string{}
	for _, check := range gate.Failures() {
		messages = append(messages, check.Check.ID+": "+check.Message)
	}
	return strings.Join(messages, "; ")
}
