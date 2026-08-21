package store

import (
	"testing"
	"time"

	"cachesvc/internal/model"
)

func TestNamespaceCRUD(t *testing.T) {
	s := NewMemoryStore()
	n := &model.Namespace{ID: "n1", Name: "default", MaxEntries: 10, Status: model.NamespaceStatusActive}
	if err := s.CreateNamespace(n); err != nil {
		t.Fatalf("CreateNamespace: %v", err)
	}
	if err := s.CreateNamespace(&model.Namespace{ID: "n2", Name: "default", MaxEntries: 10}); err != ErrConflict {
		t.Fatalf("期望冲突, got %v", err)
	}
	got, err := s.GetNamespace("n1")
	if err != nil || got.Name != "default" {
		t.Fatalf("GetNamespace: %v %v", got, err)
	}
	if _, err := s.GetNamespaceByName("default"); err != nil {
		t.Fatalf("GetNamespaceByName: %v", err)
	}
	if err := s.DeleteNamespace("n1"); err != nil {
		t.Fatalf("DeleteNamespace: %v", err)
	}
}

func TestEntryUniqueAndByKey(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Entry{ID: "e1", NamespaceID: "n1", Key: "k1", Value: "v1", TTLSeconds: 60}
	if err := s.CreateEntry(e); err != nil {
		t.Fatalf("CreateEntry: %v", err)
	}
	if err := s.CreateEntry(&model.Entry{ID: "e2", NamespaceID: "n1", Key: "k1", Value: "v2", TTLSeconds: 60}); err != ErrConflict {
		t.Fatalf("期望冲突, got %v", err)
	}
	got, err := s.GetEntryByKey("n1", "k1")
	if err != nil || got.Value != "v1" {
		t.Fatalf("GetEntryByKey: %v %v", got, err)
	}
	if _, err := s.GetEntryByKey("n1", "missing"); err != ErrNotFound {
		t.Fatalf("期望 NotFound, got %v", err)
	}
}

func TestTTLPolicyUnique(t *testing.T) {
	s := NewMemoryStore()
	p := &model.TTLPolicy{ID: "p1", NamespaceID: "n1", Name: "policy", DefaultTTL: 60, MaxTTL: 600}
	if err := s.CreateTTLPolicy(p); err != nil {
		t.Fatalf("CreateTTLPolicy: %v", err)
	}
	if err := s.CreateTTLPolicy(&model.TTLPolicy{ID: "p2", NamespaceID: "n1", Name: "policy2", DefaultTTL: 60, MaxTTL: 600}); err != ErrConflict {
		t.Fatalf("期望冲突, got %v", err)
	}
	if _, err := s.GetTTLPolicyByNamespace("n1"); err != nil {
		t.Fatalf("GetTTLPolicyByNamespace: %v", err)
	}
}

func TestHitStatCRUD(t *testing.T) {
	s := NewMemoryStore()
	h := &model.HitStat{ID: "h1", NamespaceID: "n1", Date: "2026-08-19", Hits: 3, Misses: 1, Total: 4}
	if err := s.CreateHitStat(h); err != nil {
		t.Fatalf("CreateHitStat: %v", err)
	}
	got, err := s.GetHitStat("n1", "2026-08-19")
	if err != nil || got.Hits != 3 {
		t.Fatalf("GetHitStat: %v %v", got, err)
	}
	got.Hits++
	got.Total = got.Hits + got.Misses
	if err := s.UpdateHitStat(got); err != nil {
		t.Fatalf("UpdateHitStat: %v", err)
	}
}

func TestClientUniqueAPIKey(t *testing.T) {
	s := NewMemoryStore()
	c := &model.Client{ID: "c1", Name: "app", APIKey: "key-1", Status: model.ClientStatusActive}
	if err := s.CreateClient(c); err != nil {
		t.Fatalf("CreateClient: %v", err)
	}
	if err := s.CreateClient(&model.Client{ID: "c2", Name: "app2", APIKey: "key-1"}); err != ErrConflict {
		t.Fatalf("期望冲突, got %v", err)
	}
	if _, err := s.GetClientByAPIKey("key-1"); err != nil {
		t.Fatalf("GetClientByAPIKey: %v", err)
	}
}

func TestEvictionRecord(t *testing.T) {
	s := NewMemoryStore()
	r := &model.EvictionRecord{ID: "r1", NamespaceID: "n1", EntryKey: "k1", Reason: model.EvictReasonLRU, EvictedAt: time.Now()}
	if err := s.CreateEvictionRecord(r); err != nil {
		t.Fatalf("CreateEvictionRecord: %v", err)
	}
	if len(s.ListEvictionRecords()) != 1 {
		t.Fatalf("期望 1 条记录, got %d", len(s.ListEvictionRecords()))
	}
}
