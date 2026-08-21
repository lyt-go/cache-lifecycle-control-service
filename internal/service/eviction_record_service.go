package service

import (
	"sort"

	"cachesvc/internal/model"
)

// ListEvictionRecords 分页查询淘汰记录。
func (s *Service) ListEvictionRecords(filter model.EvictionRecordFilter, page, size int) ([]*model.EvictionRecord, int, error) {
	all := s.store.ListEvictionRecords()
	matched := make([]*model.EvictionRecord, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].EvictedAt.After(matched[j].EvictedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.EvictionRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}
