package service

import (
	"sort"

	"cachesvc/internal/model"
)

// ListHitStats 查询命中统计。
func (s *Service) ListHitStats(filter model.HitStatFilter) []*model.HitStat {
	all := s.store.ListHitStats()
	out := make([]*model.HitStat, 0, len(all))
	for _, h := range all {
		if filter.Match(h) {
			out = append(out, h)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].NamespaceID != out[j].NamespaceID {
			return out[i].NamespaceID < out[j].NamespaceID
		}
		return out[i].Date < out[j].Date
	})
	return out
}
