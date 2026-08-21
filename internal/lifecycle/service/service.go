package service

import (
	"context"
	"errors"
	"sync"

	"cachesvc/internal/lifecycle/model"
	"cachesvc/internal/lifecycle/store"
	"cachesvc/internal/lifecycle/worker"
)

type Service struct {
	store  *store.Store
	worker *worker.Worker
	pool   sync.Pool
}

func New() *Service {
	service := &Service{store: store.New(), worker: worker.New()}
	service.pool.New = func() any { return &model.Request{} }
	return service
}

func (s *Service) CancelledRequestIsolation(ctx context.Context, first, second model.Request) (model.Result, model.Result) {
	first = first.Snapshot()
	second = second.Snapshot()

	// First request inherits the caller's context: if it is cancelled, the
	// first request stops and its cancellation never touches the second.
	firstContext, cancelFirst := first.Context(ctx)
	defer cancelFirst()

	// Second request gets a fresh background context so it is never poisoned
	// by the first request's cancellation. They run on independent IDs.
	secondContext, cancelSecond := second.Context(context.Background())
	defer cancelSecond()

	firstErr := s.worker.Execute(firstContext, first)
	secondErr := s.worker.Execute(secondContext, second)
	return model.Result{Attempts: s.worker.Attempts(first.ID), Error: firstErr},
		model.Result{Attempts: s.worker.Attempts(second.ID), Error: secondErr}
}

func (s *Service) RetryTransaction(ctx context.Context, request model.Request) model.Result {
	s.worker.FailFirst(request.ID)
	err := s.worker.Execute(ctx, request)
	if errors.Is(err, model.ErrTemporary) {
		err = s.worker.Execute(ctx, request)
	}
	if err == nil {
		s.store.Commit(request.ID)
		s.store.Audit(request.ID, "committed")
	}
	return model.Result{Attempts: s.worker.Attempts(request.ID), Writes: s.store.Writes(request.ID), AuditStatus: s.store.AuditStatus(request.ID), Error: err}
}

func (s *Service) ValidateDefault(request model.Request, enabled bool) model.Result {
	validator := model.ValidatorOrNil(enabled)
	if validator != nil {
		if err := validator.Validate(request); err != nil {
			return model.Result{Status: "rejected", Error: err}
		}
	}
	s.store.SaveRequest(request)
	return model.Result{Status: "accepted", CacheVisible: true}
}

func (s *Service) ResourceTransaction(request model.Request, fail bool) model.Result {
	s.store.Acquire()
	defer s.store.Release()
	s.store.Commit(request.ID)
	if fail {
		s.store.Rollback(request.ID)
		return model.Result{Status: "failed", Released: s.store.OpenResources() == 1, Writes: s.store.Writes(request.ID), AuditStatus: s.store.AuditStatus(request.ID), Error: model.ErrRejected}
	}
	s.store.Audit(request.ID, "committed")
	return model.Result{Status: "committed", Released: s.store.OpenResources() == 1, Writes: s.store.Writes(request.ID), AuditStatus: s.store.AuditStatus(request.ID)}
}

func (s *Service) VersionedRetry(request model.Request) model.Result {
	s.store.SaveState(request.ID, model.VersionedState{Status: "running", Version: request.Version})
	s.store.Commit(request.ID)
	s.store.SaveState(request.ID, model.VersionedState{Status: "succeeded", Version: request.Version + 1})
	s.store.SaveState(request.ID, model.VersionedState{Status: "running", Version: request.Version})
	state := s.store.State(request.ID)
	return model.Result{Status: state.Status, Writes: s.store.Writes(request.ID)}
}

func (s *Service) RecoverWithoutPollution(request model.Request) model.Result {
	built, err := s.worker.RecoverBuild(request, true)
	if err == nil {
		s.store.SaveRequest(built)
	}
	_, visible := s.store.Request(request.ID)
	return model.Result{Status: "failed", CacheVisible: visible, Error: err}
}

func (s *Service) SnapshotAcrossRequests(first, second model.Request) model.Result {
	s.store.SaveRequest(first)
	first.Payload[0] = second.Payload[0]
	stored, _ := s.store.Request(first.ID)
	return model.Result{Payload: s.worker.ConsumeSnapshot(stored), CacheVisible: true}
}

func (s *Service) CancelAndShutdown(ctx context.Context, request model.Request) model.Result {
	s.store.SaveRequest(request)
	request, _ = s.store.Request(request.ID)
	calls := s.worker.StopOnCancel(ctx, request, 5)
	return model.Result{BackgroundCalls: calls, Status: "stopped"}
}

func (s *Service) CommitThenPublish(request model.Request, publishFails bool) model.Result {
	request = s.worker.PreparePublish(request)
	s.store.Commit(request.ID)
	if publishFails {
		s.store.Audit(request.ID, "pending")
		return model.Result{Status: "pending", Writes: s.store.Writes(request.ID), Events: s.store.Events(request.ID), AuditStatus: s.store.AuditStatus(request.ID), Error: model.ErrTemporary}
	}
	s.store.Publish(request.ID)
	s.store.Audit(request.ID, "published")
	return model.Result{Status: "published", Writes: s.store.Writes(request.ID), Events: s.store.Events(request.ID), AuditStatus: s.store.AuditStatus(request.ID)}
}

func (s *Service) PooledTenantIsolation(first, second model.Request) (model.Result, model.Result) {
	pooled := s.pool.Get().(*model.Request)
	*pooled = first.Snapshot()
	firstResult := model.Result{Tenant: pooled.Tenant, Payload: string(pooled.Payload)}
	*pooled = model.Request{}
	s.pool.Put(pooled)

	pooled = s.pool.Get().(*model.Request)
	*pooled = second.Snapshot()
	secondResult := model.Result{Tenant: pooled.Tenant, Payload: string(pooled.Payload)}
	*pooled = model.Request{}
	s.pool.Put(pooled)
	return firstResult, secondResult
}
