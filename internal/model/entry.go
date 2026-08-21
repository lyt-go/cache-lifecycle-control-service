package model

import (
	"strings"
	"time"
)

// Entry 表示一条缓存数据。
type Entry struct {
	ID           string    `json:"id"`
	NamespaceID  string    `json:"namespace_id"`
	Key          string    `json:"key"`
	Value        string    `json:"value"`
	TTLSeconds   int       `json:"ttl_seconds"`
	CreatedAt    time.Time `json:"created_at"`
	ExpiresAt    time.Time `json:"expires_at"`
	LastAccessAt time.Time `json:"last_access_at"`
	AccessCount  int64     `json:"access_count"`
}

func (e *Entry) Validate() error {
	e.NamespaceID = strings.TrimSpace(e.NamespaceID)
	e.Key = strings.TrimSpace(e.Key)
	if e.NamespaceID == "" {
		return NewValidationError("namespace_id", "命名空间不能为空")
	}
	if e.Key == "" {
		return NewValidationError("key", "缓存键不能为空")
	}
	if len(e.Key) > 256 {
		return NewValidationError("key", "缓存键长度不能超过 256 个字符")
	}
	if e.Value == "" {
		return NewValidationError("value", "缓存值不能为空")
	}
	if e.TTLSeconds <= 0 {
		return NewValidationError("ttl_seconds", "TTL 必须大于 0")
	}
	if e.AccessCount < 0 {
		return NewValidationError("access_count", "访问次数不能为负数")
	}
	return nil
}

// Expired 判断条目在 now 时刻是否已过期。
func (e *Entry) Expired(now time.Time) bool {
	return !e.ExpiresAt.IsZero() && now.After(e.ExpiresAt)
}

// EntryFilter 缓存条目筛选条件。
type EntryFilter struct {
	NamespaceID string
	Key         string
	Expired     *bool
}

func (f EntryFilter) Match(e *Entry, now time.Time) bool {
	if f.NamespaceID != "" && e.NamespaceID != f.NamespaceID {
		return false
	}
	if f.Key != "" && !strings.Contains(e.Key, f.Key) {
		return false
	}
	if f.Expired != nil {
		if e.Expired(now) != *f.Expired {
			return false
		}
	}
	return true
}
