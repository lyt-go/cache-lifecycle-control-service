// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"cachesvc/internal/model"
)

var (
	// ErrNotFound 表示记录不存在。
	ErrNotFound = errors.New("记录不存在")
	// ErrConflict 表示记录已存在或状态冲突。
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// Namespace 命名空间
	CreateNamespace(n *model.Namespace) error
	GetNamespace(id string) (*model.Namespace, error)
	GetNamespaceByName(name string) (*model.Namespace, error)
	ListNamespaces() []*model.Namespace
	UpdateNamespace(n *model.Namespace) error
	DeleteNamespace(id string) error

	// Entry 缓存条目
	CreateEntry(e *model.Entry) error
	GetEntry(id string) (*model.Entry, error)
	GetEntryByKey(namespaceID, key string) (*model.Entry, error)
	ListEntries() []*model.Entry
	UpdateEntry(e *model.Entry) error
	DeleteEntry(id string) error

	// TTLPolicy TTL 策略
	CreateTTLPolicy(p *model.TTLPolicy) error
	GetTTLPolicy(id string) (*model.TTLPolicy, error)
	GetTTLPolicyByNamespace(namespaceID string) (*model.TTLPolicy, error)
	ListTTLPolicies() []*model.TTLPolicy
	UpdateTTLPolicy(p *model.TTLPolicy) error
	DeleteTTLPolicy(id string) error

	// EvictionRecord 淘汰记录
	CreateEvictionRecord(r *model.EvictionRecord) error
	GetEvictionRecord(id string) (*model.EvictionRecord, error)
	ListEvictionRecords() []*model.EvictionRecord

	// HitStat 命中统计
	GetHitStat(namespaceID, date string) (*model.HitStat, error)
	CreateHitStat(h *model.HitStat) error
	UpdateHitStat(h *model.HitStat) error
	ListHitStats() []*model.HitStat

	// Client 客户端
	CreateClient(c *model.Client) error
	GetClient(id string) (*model.Client, error)
	GetClientByAPIKey(apiKey string) (*model.Client, error)
	ListClients() []*model.Client
	UpdateClient(c *model.Client) error
	DeleteClient(id string) error
}
