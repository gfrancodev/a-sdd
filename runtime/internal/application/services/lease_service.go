package services

import (
	"context"
	"strconv"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	concurrencyPolicy      = "policy.concurrency"
	leaseDurationParameter = "lease.duration-minutes"
	defaultLeaseMinutes    = 30
)

// LeaseService reserves tasks for one executor at a time. A lease lasts what the concurrency
// policy states and is renewed by the activity of its owner.
type LeaseService struct {
	protocol interfaces.ProtocolRepository
	store    interfaces.StateStore
	clock    interfaces.Clock
}

// NewLeaseService creates the service.
func NewLeaseService(protocol interfaces.ProtocolRepository, store interfaces.StateStore, clock interfaces.Clock) *LeaseService {
	return &LeaseService{protocol: protocol, store: store, clock: clock}
}

// Duration returns how long a lease lasts without renewal.
func (s *LeaseService) Duration(ctx context.Context) (time.Duration, error) {
	protocolPolicies, err := s.protocol.Policies(ctx)
	if err != nil {
		return 0, err
	}
	minutes := defaultLeaseMinutes
	for _, policy := range protocolPolicies {
		declared, err := strconv.Atoi(policy.Parameters[leaseDurationParameter])
		if policy.ID == concurrencyPolicy && err == nil && declared > 0 {
			minutes = declared
		}
	}
	return time.Duration(minutes) * time.Minute, nil
}

// Acquire gives a task to an owner. It fails when another owner holds a lease that did not expire.
func (s *LeaseService) Acquire(ctx context.Context, demand string, task string, owner string, writeScope []string) error {
	duration, err := s.Duration(ctx)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	return s.store.AcquireLease(ctx, entities.Lease{Demand: demand, Task: task, Owner: owner, WriteScope: writeScope, AcquiredAt: now.Format(TimeFormat), ExpiresAt: now.Add(duration).Format(TimeFormat)})
}

// Renew extends the leases an owner holds on a demand. Expired leases are not revived: the
// owner takes the task again, and the runtime tells whether someone else took it meanwhile.
func (s *LeaseService) Renew(ctx context.Context, demand string, owner string) error {
	if demand == "" || owner == "" {
		return nil
	}
	duration, err := s.Duration(ctx)
	if err != nil {
		return err
	}
	leases, err := s.store.Leases(ctx, demand)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	for _, lease := range leases {
		if lease.Owner != owner || lease.ExpiresAt < now.Format(TimeFormat) {
			continue
		}
		lease.ExpiresAt = now.Add(duration).Format(TimeFormat)
		if err := s.store.AcquireLease(ctx, lease); err != nil {
			return err
		}
	}
	return nil
}
