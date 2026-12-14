package policies

import (
	"sort"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	CleanupCheckOwned      = "owned-by-runtime"
	CleanupCheckLease      = "no-active-lease"
	CleanupCheckClean      = "no-uncommitted-work"
	CleanupCheckIntegrated = "no-lost-commits"
	CleanupCheckEvidence   = "evidence-preserved"
	CleanupCheckUnlocked   = "not-locked"

	hoursPerDay = 24
)

// cleanupOrder is the order in which resources are removed: what runs first, what holds files last.
var cleanupOrder = map[string]int{
	entities.ResourceKindProcess: 0, entities.ResourceKindContainer: 1, entities.ResourceKindPort: 2, entities.ResourceKindDatabase: 3,
	entities.ResourceKindCredential: 4, entities.ResourceKindTemporaryFile: 5, entities.ResourceKindTemporaryDirectory: 6,
	entities.ResourceKindWorktree: 7, entities.ResourceKindBranch: 8,
}

// WorkspaceCleanupRules decides what the safe cleanup does with a resource. A resource is
// removed only when every check passed; anything else keeps it and says why.
type WorkspaceCleanupRules struct{}

// Verdict turns the checks of one resource into an outcome. A failed check preserves the
// resource with that check as the reason. When governance does not allow automatic cleanup
// and the owner did not ask for the removal, a resource that passed is only listed.
func (WorkspaceCleanupRules) Verdict(resource entities.WorkspaceResource, checks []entities.CleanupCheck, automatic bool, ownerAsked bool) entities.CleanupVerdict {
	verdict := entities.CleanupVerdict{Resource: resource, Checks: checks, Outcome: entities.CleanupRemove}
	for _, check := range checks {
		if !check.Passed {
			verdict.Outcome, verdict.Reason = entities.CleanupPreserve, check.ID+": "+check.Message
			return verdict
		}
	}
	if !automatic && !ownerAsked {
		verdict.Outcome = entities.CleanupEligible
		verdict.Reason = "governance does not allow automatic cleanup; the owner removes it with asdd workspace cleanup --authority user"
	}
	return verdict
}

// Ordered returns the resources in the order the cleanup removes them.
func (WorkspaceCleanupRules) Ordered(resources []entities.WorkspaceResource) []entities.WorkspaceResource {
	ordered := append([]entities.WorkspaceResource{}, resources...)
	sort.SliceStable(ordered, func(left int, right int) bool {
		return cleanupOrder[ordered[left].Kind] < cleanupOrder[ordered[right].Kind]
	})
	return ordered
}

// Stale reports whether the last activity of a resource is older than the limit of governance.
func (WorkspaceCleanupRules) Stale(lastActivity time.Time, now time.Time, afterDays int) bool {
	if afterDays <= 0 || lastActivity.IsZero() {
		return false
	}
	return now.Sub(lastActivity) > time.Duration(afterDays)*hoursPerDay*time.Hour
}
