package service

import (
	"context"
	"errors"
	"testing"

	"cachesvc/internal/lifecycle/model"
)

func TestCancelledRequestDoesNotPoisonNextRequest(t *testing.T) {
	service := New()
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	first, second := service.CancelledRequestIsolation(cancelled, model.Request{ID: "first"}, model.Request{ID: "second"})
	if !errors.Is(first.Error, context.Canceled) || first.Attempts != 0 {
		t.Fatalf("cancelled request continued: %+v", first)
	}
	if second.Error != nil || second.Attempts != 1 {
		t.Fatalf("next request inherited cancellation: %+v", second)
	}
}

func TestTemporaryFailureRetriesWithoutDuplicateWrite(t *testing.T) {
	result := New().RetryTransaction(context.Background(), model.Request{ID: "retry"})
	if result.Error != nil || result.Attempts != 2 {
		t.Fatalf("retry did not recover: %+v", result)
	}
	if result.Writes != 1 || result.AuditStatus != "committed" {
		t.Fatalf("duplicate or missing commit: %+v", result)
	}
}

func TestDisabledValidatorUsesSafeDefault(t *testing.T) {
	result := New().ValidateDefault(model.Request{ID: "default", Tenant: "tenant-a"}, false)
	if result.Error != nil || result.Status != "accepted" {
		t.Fatalf("default validation failed: %+v", result)
	}
	if !result.CacheVisible {
		t.Fatalf("accepted request was not cached: %+v", result)
	}
}

func TestFailedResourceTransactionRollsBackAndReleases(t *testing.T) {
	result := New().ResourceTransaction(model.Request{ID: "resource"}, true)
	if !errors.Is(result.Error, model.ErrRejected) || result.Writes != 0 {
		t.Fatalf("failed transaction left writes: %+v", result)
	}
	if !result.Released || result.AuditStatus != "failed" {
		t.Fatalf("resource or audit lifecycle broken: %+v", result)
	}
}

func TestLateCallbackCannotRegressSuccessfulRetry(t *testing.T) {
	result := New().VersionedRetry(model.Request{ID: "version", Version: 4})
	if result.Status != "succeeded" {
		t.Fatalf("late callback regressed state: %+v", result)
	}
	if result.Writes != 1 {
		t.Fatalf("retry duplicated side effect: %+v", result)
	}
}

func TestRecoveredBuildDoesNotExposePartialObject(t *testing.T) {
	result := New().RecoverWithoutPollution(model.Request{ID: "panic", Tenant: "tenant-a"})
	if !errors.Is(result.Error, model.ErrRejected) {
		t.Fatalf("panic was not converted: %+v", result)
	}
	if result.CacheVisible {
		t.Fatalf("partial object leaked into cache: %+v", result)
	}
}

func TestAsyncSnapshotKeepsFirstPayloadStable(t *testing.T) {
	first := model.Request{ID: "batch-a", Payload: []byte("alpha")}
	second := model.Request{ID: "batch-b", Payload: []byte("bravo")}
	result := New().SnapshotAcrossRequests(first, second)
	if result.Payload != "alpha" {
		t.Fatalf("first payload changed after second request: %+v", result)
	}
	if !result.CacheVisible {
		t.Fatalf("snapshot disappeared from cache: %+v", result)
	}
}

func TestShutdownStopsRetryExpansionAfterAbort(t *testing.T) {
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	result := New().CancelAndShutdown(cancelled, model.Request{ID: "shutdown", Tenant: "tenant-a"})
	if result.BackgroundCalls != 0 {
		t.Fatalf("background retries continued: %+v", result)
	}
	if result.Status != "stopped" {
		t.Fatalf("shutdown did not finish: %+v", result)
	}
	if result.Tenant != "tenant-a" || !result.CacheVisible {
		t.Fatalf("shutdown lost the queued request: %+v", result)
	}
}

func TestPublishFailureLeavesCommittedPendingOutbox(t *testing.T) {
	result := New().CommitThenPublish(model.Request{ID: "publish"}, true)
	if !errors.Is(result.Error, model.ErrTemporary) || result.Writes != 1 {
		t.Fatalf("commit boundary was lost: %+v", result)
	}
	if result.Events != 0 || result.AuditStatus != "pending" {
		t.Fatalf("failed publish claimed success: %+v", result)
	}
}

func TestPooledRequestsKeepTenantAndPayloadIsolated(t *testing.T) {
	first, second := New().PooledTenantIsolation(model.Request{ID: "a", Tenant: "tenant-a", Payload: []byte("alpha")}, model.Request{ID: "b", Tenant: "tenant-b", Payload: []byte("bravo")})
	if first.Tenant != "tenant-a" || first.Payload != "alpha" {
		t.Fatalf("first request polluted: %+v", first)
	}
	if second.Tenant != "tenant-b" || second.Payload != "bravo" {
		t.Fatalf("second request inherited pooled data: %+v", second)
	}
}
