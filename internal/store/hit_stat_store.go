package store

import (
	"cachesvc/internal/model"
)

// hitStatKey 生成命中统计的唯一键。
func hitStatKey(namespaceID, date string) string {
	return namespaceID + "|" + date
}

func (s *MemoryStore) GetHitStat(namespaceID, date string) (*model.HitStat, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	h, ok := s.hitStats[hitStatKey(namespaceID, date)]
	if !ok {
		return nil, ErrNotFound
	}
	return h, nil
}

func (s *MemoryStore) CreateHitStat(h *model.HitStat) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := hitStatKey(h.NamespaceID, h.Date)
	if _, ok := s.hitStats[key]; ok {
		return ErrConflict
	}
	s.hitStats[key] = h
	return nil
}

func (s *MemoryStore) UpdateHitStat(h *model.HitStat) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := hitStatKey(h.NamespaceID, h.Date)
	if _, ok := s.hitStats[key]; !ok {
		return ErrNotFound
	}
	s.hitStats[key] = h
	return nil
}

func (s *MemoryStore) ListHitStats() []*model.HitStat {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.HitStat, 0, len(s.hitStats))
	for _, h := range s.hitStats {
		list = append(list, h)
	}
	return list
}
