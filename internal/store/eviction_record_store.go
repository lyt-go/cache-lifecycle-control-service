package store

import (
	"cachesvc/internal/model"
)

func (s *MemoryStore) CreateEvictionRecord(r *model.EvictionRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.evictionRecords[r.ID] = r
	return nil
}

func (s *MemoryStore) GetEvictionRecord(id string) (*model.EvictionRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.evictionRecords[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) ListEvictionRecords() []*model.EvictionRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.EvictionRecord, 0, len(s.evictionRecords))
	for _, r := range s.evictionRecords {
		list = append(list, r)
	}
	return list
}
