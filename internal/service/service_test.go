package service

import (
	"testing"
	"time"

	"cachesvc/internal/config"
	"cachesvc/internal/model"
	"cachesvc/internal/store"
	"cachesvc/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func mustCreateNamespace(t *testing.T, s *Service, name string, maxEntries int) *model.Namespace {
	t.Helper()
	n, err := s.CreateNamespace(model.Namespace{Name: name, MaxEntries: maxEntries})
	if err != nil {
		t.Fatalf("CreateNamespace: %v", err)
	}
	return n
}

func TestSetGetDelete(t *testing.T) {
	s := newTestService()
	ns := mustCreateNamespace(t, s, "default", 10)

	// 未命中
	if _, err := s.Get(ns.ID, "k1"); err != store.ErrNotFound {
		t.Fatalf("期望未命中 NotFound, got %v", err)
	}
	// 写入
	if _, err := s.Set(ns.ID, "k1", "v1", 60); err != nil {
		t.Fatalf("Set: %v", err)
	}
	// 命中
	e, err := s.Get(ns.ID, "k1")
	if err != nil || e.Value != "v1" || e.AccessCount != 1 {
		t.Fatalf("Get: %v %v", e, err)
	}
	// 删除
	if err := s.Delete(ns.ID, "k1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Get(ns.ID, "k1"); err != store.ErrNotFound {
		t.Fatalf("期望 NotFound, got %v", err)
	}
}

func TestTTLExpiry(t *testing.T) {
	s := newTestService()
	ns := mustCreateNamespace(t, s, "default", 10)
	// TTL 为 1 秒
	if _, err := s.Set(ns.ID, "k1", "v1", 1); err != nil {
		t.Fatalf("Set: %v", err)
	}
	time.Sleep(1100 * time.Millisecond)
	if _, err := s.Get(ns.ID, "k1"); err != store.ErrNotFound {
		t.Fatalf("期望过期 NotFound, got %v", err)
	}
	// 应有淘汰记录
	recs, _, _ := s.ListEvictionRecords(model.EvictionRecordFilter{NamespaceID: ns.ID}, 1, 100)
	if len(recs) != 1 || recs[0].Reason != model.EvictReasonExpired {
		t.Fatalf("期望 1 条 expired 淘汰记录, got %+v", recs)
	}
}

func TestLRUEviction(t *testing.T) {
	s := newTestService()
	ns := mustCreateNamespace(t, s, "default", 2)
	// 写入两条
	_, _ = s.Set(ns.ID, "k1", "v1", 600)
	_, _ = s.Set(ns.ID, "k2", "v2", 600)
	// 访问 k1，使其最近被访问
	_, _ = s.Get(ns.ID, "k1")
	// 写入第三条，触发 LRU 淘汰（应淘汰 k2）
	_, err := s.Set(ns.ID, "k3", "v3", 600)
	if err != nil {
		t.Fatalf("Set k3: %v", err)
	}
	if _, err := s.Get(ns.ID, "k2"); err != store.ErrNotFound {
		t.Fatalf("期望 k2 被淘汰, got %v", err)
	}
	if _, err := s.Get(ns.ID, "k1"); err != nil {
		t.Fatalf("k1 不应被淘汰, got %v", err)
	}
}

func TestTTLPolicyCheck(t *testing.T) {
	s := newTestService()
	ns := mustCreateNamespace(t, s, "default", 10)
	if _, err := s.CreateTTLPolicy(model.TTLPolicy{NamespaceID: ns.ID, Name: "p", DefaultTTL: 60, MaxTTL: 120}); err != nil {
		t.Fatalf("CreateTTLPolicy: %v", err)
	}
	// 超过 max_ttl 应失败
	if _, err := s.Set(ns.ID, "k1", "v1", 200); err == nil {
		t.Fatalf("期望 TTL 超限失败")
	}
	// 未指定 ttl 用默认值
	e, err := s.Set(ns.ID, "k1", "v1", 0)
	if err != nil || e.TTLSeconds != 60 {
		t.Fatalf("期望默认 TTL 60, got %v %v", e, err)
	}
}

func TestDisableNamespaceClearsEntries(t *testing.T) {
	s := newTestService()
	ns := mustCreateNamespace(t, s, "default", 10)
	_, _ = s.Set(ns.ID, "k1", "v1", 600)
	_, _ = s.Set(ns.ID, "k2", "v2", 600)

	n, cleared, err := s.DisableNamespace(ns.ID)
	if err != nil || n.Status != model.NamespaceStatusDisabled || cleared != 2 {
		t.Fatalf("DisableNamespace: %v %d %v", n, cleared, err)
	}
	// 禁用后 Get 应失败
	if _, err := s.Get(ns.ID, "k1"); err == nil {
		t.Fatalf("期望禁用后 Get 失败")
	}
}

func TestHitStatRate(t *testing.T) {
	s := newTestService()
	ns := mustCreateNamespace(t, s, "default", 10)
	_, _ = s.Set(ns.ID, "k1", "v1", 600)
	_, _ = s.Get(ns.ID, "k1") // hit
	_, _ = s.Get(ns.ID, "k2") // miss
	_, _ = s.Get(ns.ID, "k3") // miss

	stats := s.ListHitStats(model.HitStatFilter{NamespaceID: ns.ID})
	if len(stats) != 1 {
		t.Fatalf("期望 1 条命中统计, got %d", len(stats))
	}
	if stats[0].Hits != 1 || stats[0].Misses != 2 {
		t.Fatalf("期望 hits=1 misses=2, got %+v", stats[0])
	}
	if stats[0].Rate() != 1.0/3.0 {
		t.Fatalf("期望命中率 1/3, got %f", stats[0].Rate())
	}
}
