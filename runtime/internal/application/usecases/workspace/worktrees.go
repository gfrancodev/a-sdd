package workspace

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// WorktreeRequest asks for the isolated working tree of a demand, or of one of its tasks.
type WorktreeRequest struct {
	Demand     string
	Task       string
	Branch     string
	Base       string
	Governance entities.EffectiveGovernance
}

// WorktreeProvision is what a request for a worktree produced. A refusal is a decision of
// governance or of the repository, not a failure: nothing was changed.
type WorktreeProvision struct {
	Resource entities.WorkspaceResource
	Branch   string
	Base     string
	Path     string
	Created  bool
	Reused   bool
	Refusal  string
	Notes    []string
}

// worktreePlan is a validated request: every name and path it will use.
type worktreePlan struct {
	demand     entities.Demand
	recorded   bool
	branch     string
	base       string
	startPoint string
	path       string
	location   string
	notes      []string
}

// Worktrees creates, lists and adopts working trees, and keeps the register in step with them.
type Worktrees struct {
	reader   interfaces.WorkingCopyReader
	writer   interfaces.WorkingCopyWriter
	register *ResourceRegister
	checks   *SafetyChecks
	locator  *Locator
	hooks    *services.HookService
	clock    interfaces.Clock
	branches policies.WorkspaceBranchRules
	cleanup  policies.WorkspaceCleanupRules
}

// NewWorktrees creates the collaborator.
func NewWorktrees(reader interfaces.WorkingCopyReader, writer interfaces.WorkingCopyWriter, register *ResourceRegister, checks *SafetyChecks, locator *Locator, hooks *services.HookService, clock interfaces.Clock) *Worktrees {
	return &Worktrees{reader: reader, writer: writer, register: register, checks: checks, locator: locator, hooks: hooks, clock: clock}
}

// Create gives a demand its worktree under the strategy, the root and the limit of governance.
// A worktree the demand already has is reused. The branch is created from the freshest known
// revision of the base, and both worktree and branch are registered as resources of the runtime.
func (w *Worktrees) Create(ctx context.Context, request WorktreeRequest) (WorktreeProvision, error) {
	if refusal := w.refusedByStrategy(request); refusal != "" {
		return WorktreeProvision{Refusal: refusal}, nil
	}
	existing, err := w.register.Of(ctx, request.Demand)
	if err != nil {
		return WorktreeProvision{}, err
	}
	if reusable, found := w.reusable(ctx, existing, request.Task); found {
		return w.reuse(ctx, reusable)
	}
	if refusal, err := w.refusedByLimit(ctx, request); refusal != "" || err != nil {
		return WorktreeProvision{Refusal: refusal}, err
	}
	plan, refusal, err := w.plan(ctx, request)
	if refusal != "" || err != nil {
		return WorktreeProvision{Refusal: refusal}, err
	}
	return w.provision(ctx, request, plan)
}

// Discover lists every working tree of the repository joined with the register: who owns
// it, whether it has uncommitted work and whether it is stale.
func (w *Worktrees) Discover(ctx context.Context, governance entities.EffectiveGovernance) ([]entities.WorkspaceWorktree, error) {
	trees, err := w.reader.Worktrees(ctx)
	if err != nil {
		return nil, err
	}
	resources, err := w.register.All(ctx)
	if err != nil {
		return nil, err
	}
	staleAfter := settings{governance}.number(PolicyStaleAfterDays, defaultStaleAfterDays)
	discovered := []entities.WorkspaceWorktree{}
	for _, worktree := range trees {
		entry := entities.WorkspaceWorktree{Worktree: worktree}
		entry.Resource, entry.Registered = w.registered(resources, worktree.Path)
		status, failure := w.reader.Status(ctx, worktree.Path)
		if failure == nil {
			entry.Dirty, entry.ChangedFiles = status.Dirty(), len(status.Changed)
		}
		entry.Stale = entry.Registered && w.cleanup.Stale(w.lastActivity(ctx, entry), w.clock.Now(), staleAfter)
		discovered = append(discovered, entry)
	}
	return discovered, nil
}

// Adoptable returns the working tree at a path when the runtime may take it over: it is a
// linked worktree of this repository and nobody registered it yet.
func (w *Worktrees) Adoptable(ctx context.Context, path string) (entities.Worktree, string, error) {
	trees, err := w.reader.Worktrees(ctx)
	if err != nil {
		return entities.Worktree{}, "", err
	}
	absolute := w.locator.Absolute(path)
	for _, worktree := range trees {
		if w.locator.Absolute(worktree.Path) != absolute {
			continue
		}
		if worktree.Main {
			return worktree, "the main working tree cannot be adopted", nil
		}
		return worktree, "", nil
	}
	return entities.Worktree{}, path + " is not a worktree of this repository", nil
}

func (w *Worktrees) refusedByStrategy(request WorktreeRequest) string {
	strategy := settings{request.Governance}.text(PolicyWorktreeStrategy, WorktreeStrategyNever)
	if request.Demand == "" {
		return "a worktree belongs to a demand: create or select one first"
	}
	if strategy == WorktreeStrategyNever {
		return "governance sets worktrees.strategy to never: the work happens in the working tree that is checked out"
	}
	if request.Task != "" && strategy != WorktreeStrategyAlways {
		return "governance sets worktrees.strategy to " + strategy + ": only the demand gets a worktree, not a task"
	}
	return ""
}

func (w *Worktrees) reusable(ctx context.Context, resources []entities.WorkspaceResource, task string) (entities.WorkspaceResource, bool) {
	for _, resource := range resources {
		live := resource.State == entities.ResourceActive || resource.State == entities.ResourceIdle || resource.State == entities.ResourcePreserved
		if resource.Kind == entities.ResourceKindWorktree && resource.Task == task && live && w.checks.Exists(ctx, resource) {
			return resource, true
		}
	}
	return entities.WorkspaceResource{}, false
}

func (w *Worktrees) reuse(ctx context.Context, resource entities.WorkspaceResource) (WorktreeProvision, error) {
	provision := WorktreeProvision{Resource: resource, Branch: resource.Branch, Base: resource.BaseBranch, Path: w.locator.Absolute(resource.Location), Reused: true}
	if resource.State == entities.ResourceActive {
		return provision, nil
	}
	moved, _, err := w.register.Move(ctx, resource, transitionReuse, "")
	provision.Resource = moved
	return provision, err
}

func (w *Worktrees) refusedByLimit(ctx context.Context, request WorktreeRequest) (string, error) {
	resources, err := w.register.All(ctx)
	if err != nil {
		return "", err
	}
	limit := settings{request.Governance}.number(PolicyWorktreeLimit, defaultWorktreeLimit)
	kept := 0
	for _, resource := range resources {
		if resource.Kind == entities.ResourceKindWorktree && resource.State != entities.ResourceRemoved && w.checks.Exists(ctx, resource) {
			kept++
		}
	}
	if kept >= limit {
		return fmt.Sprintf("the runtime already keeps %d worktrees and governance allows %d: clean up or work in the current working tree", kept, limit), nil
	}
	return "", nil
}

// plan validates names and paths before anything is created.
func (w *Worktrees) plan(ctx context.Context, request WorktreeRequest) (worktreePlan, string, error) {
	plan := worktreePlan{}
	plan.demand, plan.recorded = w.locator.Demand(ctx, request.Demand)
	rules := settings{request.Governance}
	plan.base = firstText(request.Base, plan.demand.Workspace.BaseBranch, rules.text(PolicyBranchBase, defaultBaseBranch))
	demandBranch := firstText(plan.demand.Workspace.Branch, w.branches.Compose(rules.text(PolicyBranchPattern, defaultBranchPattern), plan.demand.Classification.Type, request.Demand, plan.demand.Title))
	plan.branch = firstText(request.Branch, demandBranch)
	directory := strings.ToLower(request.Demand)
	if request.Task != "" {
		plan.base = demandBranch
		plan.branch = firstText(request.Branch, w.branches.TaskBranch(demandBranch, request.Task))
		directory += "-" + strings.ToLower(request.Task)
	}
	if !w.reader.ValidBranchName(ctx, plan.branch) {
		return plan, "the branch name " + plan.branch + " is not a valid reference name", nil
	}
	if w.locator.Protected(plan.branch, request.Governance) {
		return plan, "the branch " + plan.branch + " is protected: a worktree of the runtime never works on it", nil
	}
	refusal, err := w.planBranch(ctx, request, &plan)
	if refusal != "" || err != nil {
		return plan, refusal, err
	}
	plan.path = filepath.Join(w.locator.Absolute(rules.text(PolicyWorktreeRoot, defaultWorktreeRoot)), directory)
	plan.location = w.locator.Relative(plan.path)
	if w.checks.inspector.PathExists(plan.path) {
		return plan, "the path " + plan.location + " already exists and is not a worktree the runtime registered", nil
	}
	return plan, "", nil
}

// planBranch decides whether the branch is created, and from which revision.
func (w *Worktrees) planBranch(ctx context.Context, request WorktreeRequest, plan *worktreePlan) (string, error) {
	branches, err := w.reader.Branches(ctx)
	if err != nil {
		return "", err
	}
	for _, branch := range branches {
		if branch.Name != plan.branch {
			continue
		}
		if branch.CheckedOutAt != "" {
			return "the branch " + plan.branch + " is checked out at " + branch.CheckedOutAt, nil
		}
		plan.notes = append(plan.notes, "the branch "+plan.branch+" already existed and is used as it is")
		return "", nil
	}
	pattern := settings{request.Governance}.text(PolicyBranchPattern, defaultBranchPattern)
	if request.Branch != "" && request.Task == "" && !w.branches.Follows(pattern, plan.branch) {
		return "the branch name " + plan.branch + " does not follow the pattern of governance " + pattern, nil
	}
	if remote, _, configured := w.reader.Remote(ctx); configured {
		if _, failure := w.writer.Fetch(ctx, remote); failure != nil {
			plan.notes = append(plan.notes, "the remote "+remote+" could not be fetched; the base may be behind")
		}
	}
	startPoint, known := w.locator.BaseRevision(ctx, plan.base)
	if request.Task != "" {
		startPoint = plan.base
		_, known = w.reader.Resolve(ctx, plan.base)
	}
	if !known {
		return "the base branch " + plan.base + " does not exist", nil
	}
	plan.startPoint = startPoint
	return "", nil
}

// provision creates the worktree and records everything that now exists.
func (w *Worktrees) provision(ctx context.Context, request WorktreeRequest, plan worktreePlan) (WorktreeProvision, error) {
	provision := WorktreeProvision{Branch: plan.branch, Base: plan.base, Path: plan.path, Notes: plan.notes}
	scope := entities.ScopeContext{DemandID: request.Demand, TaskID: request.Task}
	payload := map[string]string{payloadLocation: plan.location, payloadBranch: plan.branch}
	before, err := w.hooks.Emit(ctx, eventWorktreeBeforeCreate, scope, payload)
	if err != nil {
		return provision, err
	}
	if before.Blocked() {
		provision.Refusal = "a blocking hook of " + eventWorktreeBeforeCreate + " failed"
		return provision, nil
	}
	if w.locator.Inside(plan.path, w.locator.Root()) {
		root, _, _ := strings.Cut(plan.location, "/")
		if err := w.writer.Exclude(ctx, "/"+root+"/"); err != nil {
			return provision, err
		}
	}
	if _, err := w.writer.AddWorktree(ctx, plan.path, plan.branch, plan.startPoint); err != nil {
		return provision, err
	}
	provision.Created = true
	draft := entities.WorkspaceResource{Kind: entities.ResourceKindWorktree, Demand: request.Demand, Task: request.Task, Location: plan.location, Branch: plan.branch, BaseBranch: plan.base}
	provision.Resource, err = w.register.Record(ctx, draft, entities.ResourceOriginRuntime)
	if err != nil {
		return provision, err
	}
	if err := w.recordBranch(ctx, request, plan); err != nil {
		return provision, err
	}
	if _, err := w.hooks.Emit(ctx, eventWorktreeCreated, scope, payload); err != nil {
		return provision, err
	}
	return provision, nil
}

// recordBranch registers the branch the runtime created and binds the worktree to the demand.
func (w *Worktrees) recordBranch(ctx context.Context, request WorktreeRequest, plan worktreePlan) error {
	if plan.startPoint != "" {
		draft := entities.WorkspaceResource{Kind: entities.ResourceKindBranch, Demand: request.Demand, Task: request.Task, Location: plan.branch, Branch: plan.branch, BaseBranch: plan.base}
		if _, err := w.register.Record(ctx, draft, entities.ResourceOriginRuntime); err != nil {
			return err
		}
	}
	if !plan.recorded || request.Task != "" {
		return nil
	}
	plan.demand.Workspace = entities.DemandWorkspace{Branch: plan.branch, BaseBranch: plan.base, Worktree: plan.location}
	return w.locator.documents.SaveDemand(ctx, plan.demand)
}

func (w *Worktrees) registered(resources []entities.WorkspaceResource, path string) (entities.WorkspaceResource, bool) {
	absolute := w.locator.Absolute(path)
	for _, resource := range resources {
		if resource.Kind == entities.ResourceKindWorktree && resource.State != entities.ResourceRemoved && w.locator.Absolute(resource.Location) == absolute {
			return resource, true
		}
	}
	return entities.WorkspaceResource{}, false
}

// lastActivity is the most recent of the last commit and the last change of the registration.
func (w *Worktrees) lastActivity(ctx context.Context, entry entities.WorkspaceWorktree) time.Time {
	latest, _ := time.Parse(services.TimeFormat, entry.Resource.UpdatedAt)
	committed, known := w.reader.CommitTime(ctx, entry.Worktree.Head)
	if !known {
		return latest
	}
	commitTime, err := time.Parse(time.RFC3339, committed)
	if err == nil && commitTime.After(latest) {
		return commitTime
	}
	return latest
}

func firstText(candidates ...string) string {
	for _, candidate := range candidates {
		if strings.TrimSpace(candidate) != "" {
			return strings.TrimSpace(candidate)
		}
	}
	return ""
}
