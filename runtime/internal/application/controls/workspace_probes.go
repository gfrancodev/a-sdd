package controls

import (
	"context"
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// workspaceResourceCheck answers one question of the safe cleanup about one resource.
type workspaceResourceCheck func(ctx context.Context, resource entities.WorkspaceResource, governance entities.EffectiveGovernance) (bool, string, error)

// Probes returns the probes of the workspace context. The probes of the safe cleanup judge
// the resources of the demand that still exist and are not preserved; the probes of a
// delivery read the remote, and fail closed when a fact cannot be observed.
func (w *Workspace) Probes() map[string]interfaces.Probe {
	return map[string]interfaces.Probe{
		"branch-published":           w.branchPublished,
		"commits-integrated":         w.everyResource(w.checks.Integrated),
		"evidence-preserved":         w.everyResource(w.checks.EvidencePreserved),
		"no-open-resources":          w.noOpenResources,
		"remote-checks-passed":       w.remoteChecksPassed,
		"resources-owned-by-runtime": w.everyResource(w.checks.Owned),
		"review-approved":            w.reviewApproved,
		"worktrees-clean":            w.everyResource(w.checks.Clean),
		"worktrees-unlocked":         w.everyResource(w.checks.Unlocked),
	}
}

// everyResource turns a check of one resource into a probe over the resources the cleanup
// of the demand would remove.
func (w *Workspace) everyResource(check workspaceResourceCheck) interfaces.Probe {
	return func(ctx context.Context, input interfaces.ProbeInput) (bool, string, error) {
		resources, err := w.register.Of(ctx, input.Demand)
		if err != nil {
			return false, "", err
		}
		judged, refusals := 0, []string{}
		for _, resource := range resources {
			if !judgedNow(resource, input.Resource) || !w.checks.Exists(ctx, resource) {
				continue
			}
			judged++
			passed, message, err := check(ctx, resource, input.Governance)
			if err != nil {
				return false, "", err
			}
			if !passed {
				refusals = append(refusals, resource.ID+": "+message)
			}
		}
		if len(refusals) > 0 {
			return false, strings.Join(refusals, "; "), nil
		}
		return true, fmt.Sprintf("%d resources to remove were checked", judged), nil
	}
}

// judgedNow keeps the resources the gate is about: the one being removed when the scope names
// it, and otherwise every resource the cleanup of the demand would remove.
func judgedNow(resource entities.WorkspaceResource, named string) bool {
	if named != "" {
		return resource.ID == named
	}
	return resource.Removable()
}

func (w *Workspace) noOpenResources(ctx context.Context, input interfaces.ProbeInput) (bool, string, error) {
	resources, err := w.register.Of(ctx, input.Demand)
	if err != nil {
		return false, "", err
	}
	open := []string{}
	for _, resource := range resources {
		if resource.Open() {
			open = append(open, resource.ID+" "+resource.Kind+" "+resource.Location+" is "+resource.State)
		}
	}
	if len(open) > 0 {
		return false, listed(open), nil
	}
	return true, fmt.Sprintf("%d registered resources, none open", len(resources)), nil
}

func (w *Workspace) branchPublished(ctx context.Context, input interfaces.ProbeInput) (bool, string, error) {
	observation, err := w.observer.Observe(ctx, input.Demand, input.Governance)
	if err != nil {
		return false, "the branch could not be observed: " + err.Error(), nil
	}
	if !observation.Pushed {
		return false, observation.PushProblem, nil
	}
	return true, "the remote has " + observation.Branch + " at the local revision", nil
}

func (w *Workspace) remoteChecksPassed(ctx context.Context, input interfaces.ProbeInput) (bool, string, error) {
	requirements := w.observer.Requirements(input.Governance)
	if !requirements.PullRequestRequired {
		passed, message := w.observer.ChecksPassed(entities.DeliveryObservation{}, requirements)
		return passed, message, nil
	}
	observation, err := w.observer.Observe(ctx, input.Demand, input.Governance)
	if err != nil {
		return false, "the remote checks could not be observed: " + err.Error(), nil
	}
	passed, message := w.observer.ChecksPassed(observation, requirements)
	return passed, message, nil
}

func (w *Workspace) reviewApproved(ctx context.Context, input interfaces.ProbeInput) (bool, string, error) {
	requirements := w.observer.Requirements(input.Governance)
	if !requirements.PullRequestRequired || requirements.RequiredApprovals == 0 {
		passed, message := w.observer.ReviewApproved(entities.DeliveryObservation{}, requirements)
		return passed, message, nil
	}
	observation, err := w.observer.Observe(ctx, input.Demand, input.Governance)
	if err != nil {
		return false, "the review could not be observed: " + err.Error(), nil
	}
	passed, message := w.observer.ReviewApproved(observation, requirements)
	return passed, message, nil
}
