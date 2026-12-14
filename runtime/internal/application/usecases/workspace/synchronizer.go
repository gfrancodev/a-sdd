package workspace

import (
	"context"
	"fmt"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// SynchronizationRequest asks to bring the local branches up to date. Update also brings the
// base into the branch of the demand, with the strategy of governance.
type SynchronizationRequest struct {
	Demand     string
	Update     bool
	Governance entities.EffectiveGovernance
}

// Synchronizer fetches and fast forwards the branches that follow a remote, and updates the
// branch of a demand from its base by merge or rebase. A branch with local work, a diverged
// branch and a conflict are left exactly as they were and reported.
type Synchronizer struct {
	reader  interfaces.WorkingCopyReader
	writer  interfaces.WorkingCopyWriter
	locator *Locator
	rules   policies.WorkspaceSynchronizationRules
}

// NewSynchronizer creates the collaborator.
func NewSynchronizer(reader interfaces.WorkingCopyReader, writer interfaces.WorkingCopyWriter, locator *Locator) *Synchronizer {
	return &Synchronizer{reader: reader, writer: writer, locator: locator}
}

// Synchronize fetches, prunes and fast forwards.
func (s *Synchronizer) Synchronize(ctx context.Context, request SynchronizationRequest) (entities.SynchronizationReport, error) {
	if !s.reader.Repository(ctx) {
		return entities.SynchronizationReport{}, domainerrors.New(domainerrors.NotARepository, s.locator.Root())
	}
	report := entities.SynchronizationReport{}
	remote, _, configured := s.reader.Remote(ctx)
	if configured {
		_, failure := s.writer.Fetch(ctx, remote)
		report.Remote, report.Fetched = remote, failure == nil
	}
	demand, _ := s.locator.Demand(ctx, request.Demand)
	current, err := s.reader.Status(ctx, s.locator.Directory(demand))
	if err != nil {
		return report, err
	}
	demandBranch := firstText(demand.Workspace.Branch, current.Branch)
	base := s.locator.BaseBranch(demand, request.Governance)
	branches, err := s.reader.Branches(ctx)
	if err != nil {
		return report, err
	}
	strategy := settings{request.Governance}.text(PolicySyncStrategy, policies.SynchronizationFastForwardOnly)
	for _, branch := range branches {
		followed := branch.Name == base || branch.Name == demandBranch || branch.Name == current.Branch || s.locator.Protected(branch.Name, request.Governance)
		if followed && branch.Upstream != "" {
			report.Branches = append(report.Branches, s.follow(ctx, branch, strategy))
		}
	}
	if !request.Update {
		return report, nil
	}
	update, err := s.update(ctx, demandBranch, base, request.Governance)
	report.Branches = append(report.Branches, update)
	return report, err
}

// follow fast forwards one branch when nothing local would be touched.
func (s *Synchronizer) follow(ctx context.Context, branch entities.BranchTracking, strategy string) entities.BranchSynchronization {
	dirty := false
	if branch.CheckedOutAt != "" {
		status, err := s.reader.Status(ctx, branch.CheckedOutAt)
		dirty = err != nil || status.Dirty()
	}
	decision := s.rules.Follow(branch, dirty, strategy)
	if decision.Action != entities.SynchronizationFastForwarded {
		return decision
	}
	var failure error
	if branch.CheckedOutAt != "" {
		_, failure = s.writer.FastForward(ctx, branch.CheckedOutAt, branch.Upstream)
	}
	if branch.CheckedOutAt == "" {
		_, failure = s.writer.FastForwardBranch(ctx, branch.Name, branch.Upstream)
	}
	if failure != nil {
		decision.Action, decision.Detail = entities.SynchronizationPreserved, "left as it was: "+failure.Error()
	}
	return decision
}

// update brings the base into the branch of the demand. It predicts a conflict before it
// touches the working tree and undoes the operation when Git still stops on one.
func (s *Synchronizer) update(ctx context.Context, branch string, base string, governance entities.EffectiveGovernance) (entities.BranchSynchronization, error) {
	result := entities.BranchSynchronization{Branch: branch, Action: entities.SynchronizationSkipped}
	if branch == "" || branch == base || s.locator.Protected(branch, governance) {
		result.Detail = "it is not the branch of a demand, so the base is not merged into it"
		return result, nil
	}
	baseRevision, known := s.locator.BaseRevision(ctx, base)
	if !known {
		result.Detail = "the base branch " + base + " does not exist"
		return result, nil
	}
	behind, err := s.reader.CountCommits(ctx, branch, baseRevision)
	if err != nil {
		return result, err
	}
	if behind == 0 {
		result.Action, result.Detail = entities.SynchronizationCurrent, "contains "+baseRevision
		return result, nil
	}
	rules := settings{governance}
	method := s.rules.UpdateMethod(rules.text(PolicyBranchUpdateStrategy, policies.BranchUpdateMerge), s.publishedCommits(ctx, branch, baseRevision), rules.enabled(PolicyForcePush))
	if method == policies.BranchUpdateManual {
		result.Action = entities.SynchronizationBehind
		result.Detail = fmt.Sprintf("%d commits behind %s; governance leaves the update to the owner", behind, baseRevision)
		return result, nil
	}
	directory, blocked := s.updatable(ctx, branch)
	if blocked != "" {
		result.Detail = fmt.Sprintf("%d commits behind %s and %s", behind, baseRevision, blocked)
		return result, nil
	}
	if method == policies.BranchUpdateRebase {
		return s.rebase(ctx, result, directory, baseRevision)
	}
	return s.merge(ctx, result, directory, branch, baseRevision)
}

func (s *Synchronizer) merge(ctx context.Context, result entities.BranchSynchronization, directory string, branch string, baseRevision string) (entities.BranchSynchronization, error) {
	conflicts, predicted, err := s.reader.ConflictingFiles(ctx, branch, baseRevision)
	if err != nil {
		return result, err
	}
	if predicted && len(conflicts) > 0 {
		result.Action, result.Detail = entities.SynchronizationConflict, "merging "+baseRevision+" conflicts in "+listed(conflicts)+"; nothing was changed"
		return result, nil
	}
	_, conflicted, err := s.writer.Merge(ctx, directory, baseRevision)
	if conflicted {
		result.Action, result.Detail = entities.SynchronizationConflict, "merging "+baseRevision+" stopped on a conflict and was undone; nothing was changed"
		return result, nil
	}
	if err != nil {
		result.Action, result.Detail = entities.SynchronizationPreserved, "left as it was: "+err.Error()
		return result, nil
	}
	result.Action, result.Detail = entities.SynchronizationMerged, baseRevision+" was merged; the branch has a new revision, verify the demand again"
	return result, nil
}

func (s *Synchronizer) rebase(ctx context.Context, result entities.BranchSynchronization, directory string, baseRevision string) (entities.BranchSynchronization, error) {
	_, conflicted, err := s.writer.Rebase(ctx, directory, baseRevision)
	if conflicted {
		result.Action, result.Detail = entities.SynchronizationConflict, "rebasing onto "+baseRevision+" stopped on a conflict and was undone; nothing was changed"
		return result, nil
	}
	if err != nil {
		result.Action, result.Detail = entities.SynchronizationPreserved, "left as it was: "+err.Error()
		return result, nil
	}
	result.Action, result.Detail = entities.SynchronizationRebased, "rebased onto "+baseRevision+"; the branch has a new revision, verify the demand again"
	return result, nil
}

// publishedCommits counts the commits of the branch that are already on the remote.
func (s *Synchronizer) publishedCommits(ctx context.Context, branch string, baseRevision string) int {
	remote, _, configured := s.reader.Remote(ctx)
	if _, published := s.reader.Resolve(ctx, remote+"/"+branch); !configured || !published {
		return 0
	}
	count, err := s.reader.CountCommits(ctx, baseRevision, remote+"/"+branch)
	if err != nil {
		return 1
	}
	return count
}

// updatable returns the working tree where the branch is checked out, or why it cannot be updated.
func (s *Synchronizer) updatable(ctx context.Context, branch string) (string, string) {
	branches, err := s.reader.Branches(ctx)
	if err != nil {
		return "", "the branches could not be read"
	}
	for _, candidate := range branches {
		if candidate.Name != branch {
			continue
		}
		if candidate.CheckedOutAt == "" {
			return "", "it is not checked out in any working tree"
		}
		status, err := s.reader.Status(ctx, candidate.CheckedOutAt)
		if err != nil || status.Dirty() {
			return "", "its working tree has uncommitted changes"
		}
		return candidate.CheckedOutAt, ""
	}
	return "", "the branch does not exist"
}
