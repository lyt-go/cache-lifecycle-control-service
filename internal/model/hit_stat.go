package model

import (
	"strings"
	"time"
)

// HitStat 表示某个命名空间在某天的命中统计。
type HitStat struct {
	ID          string    `json:"id"`
	NamespaceID string    `json:"namespace_id"`
	Date        string    `json:"date"`
	Hits        int64     `json:"hits"`
	Misses      int64     `json:"misses"`
	Total       int64     `json:"total"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (h *HitStat) Validate() error {
	h.NamespaceID = strings.TrimSpace(h.NamespaceID)
	h.Date = strings.TrimSpace(h.Date)
	if h.NamespaceID == "" {
		return NewValidationError("namespace_id", "命名空间不能为空")
	}
	if h.Date == "" {
		return NewValidationError("date", "日期不能为空")
	}
	if h.Hits < 0 || h.Misses < 0 {
		return NewValidationError("hits", "命中/未命中次数不能为负数")
	}
	h.Total = h.Hits + h.Misses
	return nil
}

// Rate 返回命中率（0~1），无访问时返回 0。
func (h *HitStat) Rate() float64 {
	if h.Total == 0 {
		return 0
	}
	return float64(h.Hits) / float64(h.Total)
}

// HitStatFilter 命中统计筛选条件。
type HitStatFilter struct {
	NamespaceID string
	Date        string
}

func (f HitStatFilter) Match(h *HitStat) bool {
	if f.NamespaceID != "" && h.NamespaceID != f.NamespaceID {
		return false
	}
	if f.Date != "" && h.Date != f.Date {
		return false
	}
	return true
}
