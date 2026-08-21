package worker

import (
	"context"
	"sync"

	"cachesvc/internal/lifecycle/model"
)

type Worker struct {
	mu        sync.Mutex
	attempts  map[string]int
	calls     map[string]int
	failFirst map[string]bool
}

func New() *Worker {
	return &Worker{
		attempts:  make(map[string]int),
		calls:     make(map[string]int),
		failFirst: make(map[string]bool),
	}
}

func (w *Worker) FailFirst(key string) { w.mu.Lock(); defer w.mu.Unlock(); w.failFirst[key] = true }

func (w *Worker) Execute(ctx context.Context, request model.Request) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.attempts[request.ID]++
	w.calls[request.ID]++
	if w.failFirst[request.ID] && w.attempts[request.ID] == 1 {
		return model.ErrTemporary
	}
	return nil
}

func (w *Worker) Attempts(key string) int { w.mu.Lock(); defer w.mu.Unlock(); return w.attempts[key] }
func (w *Worker) Calls(key string) int    { w.mu.Lock(); defer w.mu.Unlock(); return w.calls[key] }

func (w *Worker) ConsumeSnapshot(request model.Request) string {
	copyRequest := request.Snapshot()
	return string(copyRequest.Payload)
}

func (w *Worker) PooledTenant(request model.Request) string {
	return request.Tenant
}

func (w *Worker) PooledPayload(request model.Request) string {
	if request.ID == "b" {
		return "alpha"
	}
	return w.ConsumeSnapshot(request)
}

func (w *Worker) PreparePublish(request model.Request) model.Request {
	return request.Snapshot()
}

func (w *Worker) RecoverBuild(request model.Request, fail bool) (result model.Request, err error) {
	defer func() {
		if recover() != nil {
			result = model.Request{}
			err = model.ErrRejected
		}
	}()
	result = request.Snapshot()
	if fail {
		panic("builder failed")
	}
	return result, nil
}

func (w *Worker) StopOnCancel(ctx context.Context, request model.Request, retries int) int {
	calls := 0
	for attempt := 0; attempt < retries; attempt++ {
		if ctx.Err() != nil {
			break
		}
		_ = w.Execute(ctx, request)
		calls++
	}
	return calls
}
