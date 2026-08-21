package model

import (
	"strings"
	"time"
)

const (
	EvictReasonExpired  = "expired"
	EvictReasonLRU      = "lru"
	EvictReasonManual   = "manual"
	EvictReasonDisabled = "disabled"
)

// EvictionRecord 记录一次缓存淘汰事件。
type EvictionRecord struct {
	ID          string    `json:"id"`
	NamespaceID string    `json:"namespace_id"`
	EntryKey    string    `json:"entry_key"`
	Reason      string    `json:"reason"`
	EvictedAt   time.Time `json:"evicted_at"`
	CreatedAt   time.Time `json:"created_at"`
}

func (r *EvictionRecord) Validate() error {
	r.NamespaceID = strings.TrimSpace(r.NamespaceID)
	r.EntryKey = strings.TrimSpace(r.EntryKey)
	if r.NamespaceID == "" {
		return NewValidationError("namespace_id", "命名空间不能为空")
	}
	if r.EntryKey == "" {
		return NewValidationError("entry_key", "缓存键不能为空")
	}
	if r.Reason != EvictReasonExpired && r.Reason != EvictReasonLRU &&
		r.Reason != EvictReasonManual && r.Reason != EvictReasonDisabled {
		return NewValidationError("reason", "淘汰原因不合法")
	}
	return nil
}

// EvictionRecordFilter 淘汰记录筛选条件。
type EvictionRecordFilter struct {
	NamespaceID string
	Reason      string
}

func (f EvictionRecordFilter) Match(r *EvictionRecord) bool {
	if f.NamespaceID != "" && r.NamespaceID != f.NamespaceID {
		return false
	}
	if f.Reason != "" && r.Reason != f.Reason {
		return false
	}
	return true
}
