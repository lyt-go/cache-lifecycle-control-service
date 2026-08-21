package service

import (
	"sort"
	"time"

	"cachesvc/internal/model"
)

// Overview 缓存服务总览统计。
type Overview struct {
	NamespaceCount int   `json:"namespace_count"`
	EntryCount     int   `json:"entry_count"`
	ExpiredCount   int   `json:"expired_count"`
	PolicyCount    int   `json:"policy_count"`
	ClientCount    int   `json:"client_count"`
	EvictionCount  int   `json:"eviction_count"`
	TotalHits      int64 `json:"total_hits"`
	TotalMisses    int64 `json:"total_misses"`
}

// Overview 计算总览。
func (s *Service) Overview() *Overview {
	o := &Overview{
		NamespaceCount: len(s.store.ListNamespaces()),
		PolicyCount:    len(s.store.ListTTLPolicies()),
		ClientCount:    len(s.store.ListClients()),
		EvictionCount:  len(s.store.ListEvictionRecords()),
	}
	now := time.Now()
	for _, e := range s.store.ListEntries() {
		o.EntryCount++
		if e.Expired(now) {
			o.ExpiredCount++
		}
	}
	for _, h := range s.store.ListHitStats() {
		o.TotalHits += h.Hits
		o.TotalMisses += h.Misses
	}
	return o
}

// TopKeys 返回访问最频繁的缓存键前 N 名。
func (s *Service) TopKeys(limit int) []*model.Entry {
	if limit <= 0 {
		limit = 10
	}
	all := s.store.ListEntries()
	sort.Slice(all, func(i, j int) bool {
		if all[i].AccessCount != all[j].AccessCount {
			return all[i].AccessCount > all[j].AccessCount
		}
		return all[i].LastAccessAt.After(all[j].LastAccessAt)
	})
	if len(all) > limit {
		all = all[:limit]
	}
	return all
}

// NamespaceEntryCount 统计每个命名空间的条目数。
type NamespaceEntryCount struct {
	NamespaceID string `json:"namespace_id"`
	Name        string `json:"name"`
	Count       int    `json:"count"`
}

// NamespaceEntryCounts 返回每个命名空间的条目数。
func (s *Service) NamespaceEntryCounts() []*NamespaceEntryCount {
	agg := map[string]*NamespaceEntryCount{}
	for _, e := range s.store.ListEntries() {
		item, ok := agg[e.NamespaceID]
		if !ok {
			item = &NamespaceEntryCount{NamespaceID: e.NamespaceID}
			agg[e.NamespaceID] = item
		}
		item.Count++
	}
	out := make([]*NamespaceEntryCount, 0, len(agg))
	for _, item := range agg {
		if n, err := s.store.GetNamespace(item.NamespaceID); err == nil {
			item.Name = n.Name
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Count > out[j].Count
	})
	return out
}
