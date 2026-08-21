package model

import (
	"strings"
	"time"
)

const (
	NamespaceStatusActive   = "active"
	NamespaceStatusDisabled = "disabled"
)

// Namespace 表示一个缓存命名空间，用于隔离不同业务的缓存。
type Namespace struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	MaxEntries  int       `json:"max_entries"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (n *Namespace) Validate() error {
	n.Name = strings.TrimSpace(n.Name)
	if n.Name == "" {
		return NewValidationError("name", "命名空间名称不能为空")
	}
	if n.MaxEntries <= 0 {
		return NewValidationError("max_entries", "最大条目数必须大于 0")
	}
	if n.Status == "" {
		n.Status = NamespaceStatusActive
	}
	if n.Status != NamespaceStatusActive && n.Status != NamespaceStatusDisabled {
		return NewValidationError("status", "命名空间状态不合法")
	}
	return nil
}

// NamespaceFilter 命名空间筛选条件。
type NamespaceFilter struct {
	Status  string
	Keyword string
}

func (f NamespaceFilter) Match(n *Namespace) bool {
	if f.Status != "" && n.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(n.Name), k) &&
			!strings.Contains(strings.ToLower(n.Description), k) {
			return false
		}
	}
	return true
}
