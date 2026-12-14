package workspace

import (
	"context"
	"fmt"
	"strconv"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	notApplicableText = "not applicable to this kind of resource"
	goneText          = "the resource no longer exists"
)

// resourceCheck answers one question of the safe cleanup about one resource.
type resourceCheck func(ctx context.Context, resource entities.WorkspaceResource, governance entities.EffectiveGovernance) (bool, string, error)

// SafetyChecks answers the questions of the safe cleanup gate about one resource: who owns
// it, whether it holds uncommitted work or commits that exist nowhere else, whether the
// evidence lives outside it and whether somebody locked it. Probes and cleanup share it.
type SafetyChecks struct {
	reader    interfaces.WorkingCopyReader
	provider  interfaces.ChangeRequestProvider
	inspector interfaces.LocalResourceInspector
	store     interfaces.StateStore
	state     interfaces.WorkspaceStore
	clock     interfaces.Clock
	locator   *Locator
}

// NewSafetyChecks creates the checks.
func NewSafetyChecks(reader interfaces.WorkingCopyReader, provider interfaces.ChangeRequestProvider, inspector interfaces.LocalResourceInspector, store interfaces.StateStore, state interfaces.WorkspaceStore, clock interfaces.Clock, locator *Locator) *SafetyChecks {
	return &SafetyChecks{reader: reader, provider: provider, inspector: inspector, store: store, state: state, clock: clock, locator: locator}
}

// Exists reports whether a resource is still there. Kinds the runtime cannot observe are
// taken as existing until somebody declares them removed.
func (c *SafetyChecks) Exists(ctx context.Context, resource entities.WorkspaceResource) bool {
	observers := map[string]func() bool{
		entities.ResourceKindWorktree:           func() bool { return c.inspector.PathExists(c.locator.Absolute(resource.Location)) },
		entities.ResourceKindTemporaryDirectory: func() bool { return c.inspector.PathExists(c.locator.Absolute(resource.Location)) },
		entities.ResourceKindTemporaryFile:      func() bool { return c.inspector.PathExists(c.locator.Absolute(resource.Location)) },
		entities.ResourceKindProcess:            func() bool { return c.inspector.ProcessAlive(resource.ProcessID) },
		entities.ResourceKindBranch: func() bool {
			_, found := c.reader.Resolve(ctx, branchReference(resource.Branch))
			return found
		},
	}
	observe, observable := observers[resource.Kind]
	return !observable || observe()
}

// Observable reports whether the runtime can tell by itself that a resource is gone.
func (c *SafetyChecks) Observable(resource entities.WorkspaceResource) bool {
	return resource.Kind == entities.ResourceKindWorktree || resource.Kind == entities.ResourceKindBranch || resource.Kind == entities.ResourceKindProcess ||
		resource.Kind == entities.ResourceKindTemporaryDirectory || resource.Kind == entities.ResourceKindTemporaryFile
}

// All runs every check of the safe cleanup for one resource, in the order of the gate.
func (c *SafetyChecks) All(ctx context.Context, resource entities.WorkspaceResource, governance entities.EffectiveGovernance) ([]entities.CleanupCheck, error) {
	ordered := []struct {
		id    string
		check resourceCheck
	}{
		{policies.CleanupCheckOwned, c.Owned},
		{policies.CleanupCheckLease, c.Unleased},
		{policies.CleanupCheckClean, c.Clean},
		{policies.CleanupCheckIntegrated, c.Integrated},
		{policies.CleanupCheckEvidence, c.EvidencePreserved},
		{policies.CleanupCheckUnlocked, c.Unlocked},
	}
	checks := []entities.CleanupCheck{}
	for _, entry := range ordered {
		passed, message, err := entry.check(ctx, resource, governance)
		if err != nil {
			return nil, err
		}
		checks = append(checks, entities.CleanupCheck{ID: entry.id, Passed: passed, Message: message})
	}
	return checks, nil
}

// Owned reports whether the runtime created or adopted the resource and the resource is
// still what was registered.
func (c *SafetyChecks) Owned(ctx context.Context, resource entities.WorkspaceResource, _ entities.EffectiveGovernance) (bool, string, error) {
	if resource.Origin != entities.ResourceOriginRuntime && resource.Origin != entities.ResourceOriginAdopted {
		return false, resource.ID + " has the origin " + resource.Origin + ", which the runtime does not own", nil
	}
	if resource.Kind != entities.ResourceKindWorktree {
		return true, "registered with the origin " + resource.Origin, nil
	}
	path := c.locator.Absolute(resource.Location)
	if path == c.locator.Root() {
		return false, "the main working tree is never a resource of the runtime", nil
	}
	if !c.inspector.PathExists(path) {
		return true, goneText, nil
	}
	worktree, present, err := c.worktreeAt(ctx, path)
	if err != nil {
		return false, "", err
	}
	if !present {
		return false, resource.Location + " is no longer a worktree of this repository", nil
	}
	if resource.Branch != "" && worktree.Branch != resource.Branch {
		return false, resource.Location + " was registered on " + resource.Branch + " and is now on " + branchLabel(worktree), nil
	}
	return true, "registered with the origin " + resource.Origin, nil
}

// Unleased reports whether no task holds a lease on the resource.
func (c *SafetyChecks) Unleased(ctx context.Context, resource entities.WorkspaceResource, _ entities.EffectiveGovernance) (bool, string, error) {
	if resource.Demand == "" {
		return true, "the resource belongs to no demand", nil
	}
	leases, err := c.store.Leases(ctx, resource.Demand)
	if err != nil {
		return false, "", err
	}
	now := c.clock.Now().Format(services.TimeFormat)
	for _, lease := range leases {
		if lease.ExpiresAt != "" && lease.ExpiresAt < now {
			continue
		}
		if resource.Task == "" || resource.Task == lease.Task {
			return false, "in use: task " + lease.Task + " is leased by " + lease.Owner, nil
		}
	}
	return true, "no task holds a lease on it", nil
}

// Clean reports whether a working tree has no uncommitted change and no untracked file.
func (c *SafetyChecks) Clean(ctx context.Context, resource entities.WorkspaceResource, _ entities.EffectiveGovernance) (bool, string, error) {
	if resource.Kind != entities.ResourceKindWorktree {
		return true, notApplicableText, nil
	}
	path := c.locator.Absolute(resource.Location)
	if !c.inspector.PathExists(path) {
		return true, goneText, nil
	}
	status, err := c.reader.Status(ctx, path)
	if err != nil {
		return false, "the working tree could not be read: " + err.Error(), nil
	}
	if status.Dirty() {
		return false, fmt.Sprintf("uncommitted work in %s: %s", resource.Location, listed(status.Changed)), nil
	}
	return true, "nothing uncommitted and nothing untracked", nil
}

// Integrated reports whether every commit of the resource exists somewhere else: in the
// base branch, or in a pull request the provider merged. A worktree whose branch is on the
// remote also counts, because removing it keeps the branch; a branch never does, because
// deleting a branch that is not merged is never safe.
func (c *SafetyChecks) Integrated(ctx context.Context, resource entities.WorkspaceResource, governance entities.EffectiveGovernance) (bool, string, error) {
	if resource.Kind != entities.ResourceKindWorktree && resource.Kind != entities.ResourceKindBranch {
		return true, notApplicableText, nil
	}
	branch, tip, found, err := c.tip(ctx, resource)
	if err != nil {
		return false, "", err
	}
	if !found {
		return true, goneText, nil
	}
	base := resource.BaseBranch
	if base == "" {
		base = settings{governance}.text(PolicyBranchBase, defaultBaseBranch)
	}
	baseRevision, known := c.locator.BaseRevision(ctx, base)
	if contained, _ := c.contained(ctx, tip, baseRevision, known); contained {
		return true, "every commit is in " + baseRevision, nil
	}
	if branch == "" {
		return false, "the working tree is detached at " + shortRevision(tip) + ", which is not in " + base, nil
	}
	remote, address, configured := c.reader.Remote(ctx)
	published, _ := c.reader.Resolve(ctx, remote+"/"+branch)
	if configured && published == tip && resource.Kind == entities.ResourceKindWorktree {
		return true, "every commit is on " + remote + "/" + branch, nil
	}
	return c.mergedByProvider(ctx, resource, branch, tip, base, address, governance)
}

// EvidencePreserved reports whether the evidence of the demand lives outside the resource
// and every output the evidence points to is still stored.
func (c *SafetyChecks) EvidencePreserved(ctx context.Context, resource entities.WorkspaceResource, _ entities.EffectiveGovernance) (bool, string, error) {
	holdsFiles := resource.Kind == entities.ResourceKindWorktree || resource.Kind == entities.ResourceKindTemporaryDirectory
	if holdsFiles && c.locator.Inside(c.state.Root(), c.locator.Absolute(resource.Location)) {
		return false, "the state of the runtime is stored inside " + resource.Location, nil
	}
	if resource.Demand == "" {
		return true, "the resource belongs to no demand", nil
	}
	records, err := c.store.Evidence(ctx, entities.EvidenceQuery{Demand: resource.Demand})
	if err != nil {
		return false, "", err
	}
	for _, record := range records {
		if record.Output != "" && !c.state.Exists(ctx, record.Output) {
			return false, "the output of " + record.ID + " is missing from the state of the project: " + record.Output, nil
		}
	}
	return true, strconv.Itoa(len(records)) + " evidence records are stored outside the resource", nil
}

// Unlocked reports whether nobody locked the working tree.
func (c *SafetyChecks) Unlocked(ctx context.Context, resource entities.WorkspaceResource, _ entities.EffectiveGovernance) (bool, string, error) {
	if resource.Kind != entities.ResourceKindWorktree {
		return true, notApplicableText, nil
	}
	worktree, present, err := c.worktreeAt(ctx, c.locator.Absolute(resource.Location))
	if err != nil {
		return false, "", err
	}
	if present && worktree.Locked {
		return false, resource.Location + " is locked by its owner: " + worktree.LockReason, nil
	}
	return true, "not locked", nil
}

// tip returns the branch and the last commit a resource holds.
func (c *SafetyChecks) tip(ctx context.Context, resource entities.WorkspaceResource) (string, string, bool, error) {
	if resource.Kind == entities.ResourceKindBranch {
		head, found := c.reader.Resolve(ctx, branchReference(resource.Branch))
		return resource.Branch, head, found, nil
	}
	worktree, present, err := c.worktreeAt(ctx, c.locator.Absolute(resource.Location))
	return worktree.Branch, worktree.Head, present, err
}

func (c *SafetyChecks) contained(ctx context.Context, tip string, baseRevision string, known bool) (bool, error) {
	if !known {
		return false, nil
	}
	return c.reader.IsAncestor(ctx, tip, baseRevision)
}

// mergedByProvider proves the integration of a branch merged by squash: commit ancestry
// cannot show it, the state of the pull request and the revision it merged can.
func (c *SafetyChecks) mergedByProvider(ctx context.Context, resource entities.WorkspaceResource, branch string, tip string, base string, address string, governance entities.EffectiveGovernance) (bool, string, error) {
	missing := "commits of " + branch + " are not in " + base
	if resource.Kind == entities.ResourceKindWorktree {
		missing += " nor on the remote"
	}
	if rules := (settings{governance}); !rules.enabled(PolicyPullRequestRequired) {
		return false, missing + "; governance does not deliver through pull requests, so no provider is asked", nil
	}
	request := c.provider.Status(ctx, entities.ChangeRequestQuery{Directory: c.locator.Root(), Branch: branch, RemoteURL: address})
	if !request.Observable {
		return false, missing + "; the pull request could not be read: " + request.Problem, nil
	}
	if !request.Found || request.State != entities.ChangeRequestMerged {
		return false, missing + " and no merged pull request holds them", nil
	}
	if request.HeadRevision != tip {
		return false, "the pull request " + request.Number + " merged " + shortRevision(request.HeadRevision) + " and " + branch + " is at " + shortRevision(tip), nil
	}
	return true, "the pull request " + request.Number + " merged " + shortRevision(tip) + " of " + resource.Branch, nil
}

func (c *SafetyChecks) worktreeAt(ctx context.Context, path string) (entities.Worktree, bool, error) {
	worktrees, err := c.reader.Worktrees(ctx)
	if err != nil {
		return entities.Worktree{}, false, err
	}
	for _, worktree := range worktrees {
		if c.locator.Absolute(worktree.Path) == path {
			return worktree, true, nil
		}
	}
	return entities.Worktree{}, false, nil
}

func branchReference(branch string) string {
	return "refs/heads/" + branch
}

func branchLabel(worktree entities.Worktree) string {
	if worktree.Branch == "" {
		return "a detached revision"
	}
	return worktree.Branch
}
