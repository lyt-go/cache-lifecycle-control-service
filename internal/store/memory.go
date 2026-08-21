package store

import (
	"sync"

	"cachesvc/internal/model"
)

// MemoryStore 是基于内存的 Store 实现，线程安全。
type MemoryStore struct {
	mu              sync.RWMutex
	namespaces      map[string]*model.Namespace
	entries         map[string]*model.Entry
	ttlPolicies     map[string]*model.TTLPolicy
	evictionRecords map[string]*model.EvictionRecord
	hitStats        map[string]*model.HitStat
	clients         map[string]*model.Client
}

// NewMemoryStore 创建一个空的 MemoryStore。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		namespaces:      make(map[string]*model.Namespace),
		entries:         make(map[string]*model.Entry),
		ttlPolicies:     make(map[string]*model.TTLPolicy),
		evictionRecords: make(map[string]*model.EvictionRecord),
		hitStats:        make(map[string]*model.HitStat),
		clients:         make(map[string]*model.Client),
	}
}

var _ Store = (*MemoryStore)(nil)
