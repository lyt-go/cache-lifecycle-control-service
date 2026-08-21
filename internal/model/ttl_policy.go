package model

import (
	"strings"
	"time"
)

// TTLPolicy 表示某个命名空间的 TTL 策略，约束缓存条目的存活时间。
type TTLPolicy struct {
	ID          string    `json:"id"`
	NamespaceID string    `json:"namespace_id"`
	Name        string    `json:"name"`
	DefaultTTL  int       `json:"default_ttl"`
	MaxTTL      int       `json:"max_ttl"`
	CreatedAt   time.Time `json:"created_at"`
}

func (p *TTLPolicy) Validate() error {
	p.NamespaceID = strings.TrimSpace(p.NamespaceID)
	p.Name = strings.TrimSpace(p.Name)
	if p.NamespaceID == "" {
		return NewValidationError("namespace_id", "命名空间不能为空")
	}
	if p.Name == "" {
		return NewValidationError("name", "策略名称不能为空")
	}
	if p.DefaultTTL <= 0 {
		return NewValidationError("default_ttl", "默认 TTL 必须大于 0")
	}
	if p.MaxTTL <= 0 {
		return NewValidationError("max_ttl", "最大 TTL 必须大于 0")
	}
	if p.DefaultTTL > p.MaxTTL {
		return NewValidationError("default_ttl", "默认 TTL 不能大于最大 TTL")
	}
	return nil
}

// CheckTTL 校验请求的 ttl 是否落在策略允许范围内。
func (p *TTLPolicy) CheckTTL(ttl int) error {
	if ttl > p.MaxTTL {
		return NewValidationError("ttl_seconds", "TTL 超过策略允许的最大值")
	}
	return nil
}
