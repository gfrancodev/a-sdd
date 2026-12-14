// Package workspace holds the use cases of the workspace context: worktrees, branches,
// synchronization, the register of temporary resources, safe cleanup, the hooks of Git and
// the state of a delivery. Its collaborators are also what the builtin providers and the
// probes of the context call.
package workspace

import (
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	EntityResource = "resource"

	PolicyBranchBase            = "git.branch.base"
	PolicyBranchPattern         = "git.branch.pattern"
	PolicyBranchUpdateStrategy  = "git.branch.update-strategy"
	PolicyProtectedBranches     = "git.protected-branches"
	PolicySyncStrategy          = "git.sync.strategy"
	PolicyCommitStrategy        = "git.commits.strategy"
	PolicyCommitConvention      = "git.commits.convention"
	PolicyHarnessCoAuthor       = "git.commits.harness-co-author"
	PolicySigningRequired       = "git.commits.signing-required"
	PolicyProtectedCommit       = "git.commits.protected-branch-allowed"
	PolicyForcePush             = "git.force-push.agent-allowed"
	PolicyMergeAllowed          = "git.merge.agent-allowed"
	PolicyWorktreeStrategy      = "worktrees.strategy"
	PolicyWorktreeRoot          = "worktrees.root"
	PolicyWorktreeLimit         = "worktrees.max-concurrent"
	PolicyCleanupAutomatic      = "worktrees.cleanup.automatic"
	PolicyDeleteMergedBranches  = "worktrees.cleanup.delete-merged-branches"
	PolicyStaleAfterDays        = "worktrees.stale.after-days"
	PolicyPullRequestRequired   = "pull-request.required"
	PolicyRequiredApprovals     = "pull-request.required-approvals"
	PolicyChecksWait            = "pull-request.checks.wait"
	PolicyDeliveryTarget        = "engineering.delivery-target"
	GateSafeCleanup             = "workspace.safe"
	GateDeliverySatisfied       = "demand.delivery-satisfied"
	WorktreeStrategyNever       = "never"
	WorktreeStrategyAlways      = "always"
	CommitStrategyManual        = "manual"
	checksWaitRequired          = "required"
	defaultBaseBranch           = "main"
	defaultBranchPattern        = "{type}/{demand}-{slug}"
	defaultWorktreeRoot         = ".worktrees"
	defaultWorktreeLimit        = 4
	defaultStaleAfterDays       = 7
	defaultRequiredApprovals    = 1
	policyEnabled               = "true"
	shortRevisionLength         = 8
	maximumListedFiles          = 8
	eventWorktreeBeforeCreate   = "worktree.before-create"
	eventWorktreeCreated        = "worktree.created"
	eventWorktreeRemoved        = "worktree.removed"
	eventCleanupCompleted       = "workspace.cleanup.completed"
	eventDeliveryAfterPush      = "delivery.after-push"
	transitionCreate            = "create"
	transitionRelease           = "release"
	transitionReuse             = "reuse"
	transitionPreserve          = "preserve"
	transitionRemove            = "remove"
	payloadResource             = "resource"
	payloadKind                 = "kind"
	payloadLocation             = "location"
	payloadBranch               = "branch"
	payloadReason               = "reason"
	payloadRevision             = "revision"
	resourceSequence            = "resource"
	settingDeliveryPushedPrefix = "workspace.delivery.pushed."
)

// settings reads the policies of the effective governance with the defaults of the plugin.
type settings struct {
	governance entities.EffectiveGovernance
}

func (s settings) text(policy string, fallback string) string {
	value, found := s.governance.Value(policy)
	if !found || strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func (s settings) enabled(policy string) bool {
	return s.governance.Is(policy, policyEnabled)
}

// enabledByDefault is true unless governance sets the policy to something else.
func (s settings) enabledByDefault(policy string) bool {
	return s.text(policy, policyEnabled) == policyEnabled
}

func (s settings) number(policy string, fallback int) int {
	value, err := strconv.Atoi(s.text(policy, ""))
	if err != nil {
		return fallback
	}
	return value
}

func (s settings) list(policy string) []string {
	return strings.Fields(s.text(policy, ""))
}

func shortRevision(revision string) string {
	if len(revision) <= shortRevisionLength {
		return revision
	}
	return revision[:shortRevisionLength]
}

// listed joins the first names of a list and says how many were left out.
func listed(names []string) string {
	if len(names) <= maximumListedFiles {
		return strings.Join(names, ", ")
	}
	return strings.Join(names[:maximumListedFiles], ", ") + " and " + strconv.Itoa(len(names)-maximumListedFiles) + " more"
}
