package controls

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	writableProbeFile    = "state/.writable"
	deliveryTargetPolicy = "engineering.delivery-target"
	demandFilesPattern   = "demands/%s/**"
	passedText           = "passed"
)

// deliveryRank orders the delivery states so a target can be compared with the state reached.
var deliveryRank = map[string]int{
	"not-started": 0, "rejected": 0, "implemented": 1, "verified": 2, "ready-for-review": 3, "awaiting-checks": 4,
	"awaiting-approval": 5, "merge-ready": 6, "merged": 7, "deployed": 8, "completed": 9,
}

// Probes returns the probes of the kernel by identifier.
func (k *Kernel) Probes() map[string]interfaces.Probe {
	return map[string]interfaces.Probe{
		"runtime-state-writable":     k.stateWritable,
		"governance-compiles":        k.governanceCompiles,
		"task-graph-acyclic":         k.graphAcyclic,
		"task-dependencies-verified": k.dependenciesVerified,
		"task-lease-held":            k.leaseHeld,
		"no-active-leases":           k.noActiveLeases,
		"registers-without-secrets":  k.registersWithoutSecrets,
		"working-tree-clean":         k.workingTreeClean,
		"delivery-target-reached":    k.deliveryTargetReached,
	}
}

func (k *Kernel) stateWritable(ctx context.Context, _ interfaces.ProbeInput) (bool, string, error) {
	if err := k.state.Write(ctx, writableProbeFile, []byte{}); err != nil {
		return false, "the runtime cannot write its state: " + err.Error(), nil
	}
	_ = k.state.Remove(ctx, writableProbeFile)
	return true, passedText, nil
}

func (k *Kernel) governanceCompiles(ctx context.Context, input interfaces.ProbeInput) (bool, string, error) {
	governance, err := k.governance.Effective(ctx, input.Demand)
	if err != nil {
		return false, "", err
	}
	for _, conflict := range governance.Conflicts {
		if conflict.Blocking {
			return false, conflict.Policy + ": " + conflict.Message, nil
		}
	}
	return true, passedText, nil
}

func (k *Kernel) graphAcyclic(ctx context.Context, input interfaces.ProbeInput) (bool, string, error) {
	graph, _, err := k.tasks.Snapshot(ctx, input.Demand)
	if err != nil {
		return false, "", err
	}
	known := map[string]bool{}
	for _, task := range graph.Tasks {
		known[task.ID] = true
	}
	for _, task := range graph.Tasks {
		for _, dependency := range task.Dependencies {
			if !known[dependency] {
				return false, "task " + task.ID + " depends on " + dependency + ", which does not exist", nil
			}
		}
	}
	if cycle := k.rules.Cycle(graph); len(cycle) > 0 {
		return false, "dependency cycle: " + strings.Join(cycle, " -> "), nil
	}
	return true, passedText, nil
}

func (k *Kernel) dependenciesVerified(ctx context.Context, input interfaces.ProbeInput) (bool, string, error) {
	graph, states, err := k.tasks.Snapshot(ctx, input.Demand)
	if err != nil {
		return false, "", err
	}
	task, found := graph.Task(input.Task)
	if !found {
		return false, "task " + input.Task + " is not in the task graph", nil
	}
	if !k.rules.DependenciesSatisfied(task, states) {
		return false, "a dependency of " + input.Task + " is not verified", nil
	}
	return true, passedText, nil
}

func (k *Kernel) leaseHeld(ctx context.Context, input interfaces.ProbeInput) (bool, string, error) {
	leases, err := k.activeLeases(ctx, input.Demand)
	if err != nil {
		return false, "", err
	}
	for _, lease := range leases {
		if lease.Task == input.Task {
			return true, "held by " + lease.Owner, nil
		}
	}
	return false, "no lease is held for " + input.Task, nil
}

func (k *Kernel) noActiveLeases(ctx context.Context, input interfaces.ProbeInput) (bool, string, error) {
	leases, err := k.activeLeases(ctx, input.Demand)
	if err != nil {
		return false, "", err
	}
	if len(leases) > 0 {
		return false, "task " + leases[0].Task + " is still leased by " + leases[0].Owner, nil
	}
	return true, passedText, nil
}

func (k *Kernel) registersWithoutSecrets(ctx context.Context, input interfaces.ProbeInput) (bool, string, error) {
	firewall, err := k.evidence.Firewall(ctx)
	if err != nil {
		return false, "", err
	}
	files, err := k.state.List(ctx, strings.Replace(demandFilesPattern, "%s", input.Demand, 1))
	if err != nil {
		return false, "", err
	}
	for _, file := range files {
		content, err := k.state.Read(ctx, file)
		if err != nil {
			continue
		}
		if findings := firewall.Scan(string(content)); len(findings) > 0 {
			return false, file + " holds a possible secret (" + findings[0].Kind + ")", nil
		}
	}
	return true, passedText, nil
}

func (k *Kernel) workingTreeClean(_ context.Context, input interfaces.ProbeInput) (bool, string, error) {
	if !input.Revision.Clean {
		return false, "the working tree has uncommitted changes", nil
	}
	return true, passedText, nil
}

func (k *Kernel) deliveryTargetReached(ctx context.Context, input interfaces.ProbeInput) (bool, string, error) {
	scope := entities.ScopeContext{DemandID: input.Demand}
	reached, err := k.transitions.Current(ctx, services.EntityDelivery, scope, input.Demand)
	if err != nil {
		return false, "", err
	}
	target, _ := input.Governance.Value(deliveryTargetPolicy)
	if deliveryRank[reached] < deliveryRank[target] {
		return false, "the delivery is " + reached + " and governance requires " + target, nil
	}
	return true, "the delivery is " + reached, nil
}

func (k *Kernel) activeLeases(ctx context.Context, demand string) ([]entities.Lease, error) {
	leases, err := k.store.Leases(ctx, demand)
	if err != nil {
		return nil, err
	}
	now := k.clock.Now().Format(services.TimeFormat)
	active := []entities.Lease{}
	for _, lease := range leases {
		if lease.ExpiresAt >= now {
			active = append(active, lease)
		}
	}
	return active, nil
}
