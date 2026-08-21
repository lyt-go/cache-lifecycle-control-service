package store

import (
	"cachesvc/internal/model"
)

func (s *MemoryStore) CreateTTLPolicy(p *model.TTLPolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.ttlPolicies {
		if exist.NamespaceID == p.NamespaceID {
			return ErrConflict
		}
	}
	s.ttlPolicies[p.ID] = p
	return nil
}

func (s *MemoryStore) GetTTLPolicy(id string) (*model.TTLPolicy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.ttlPolicies[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) GetTTLPolicyByNamespace(namespaceID string) (*model.TTLPolicy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.ttlPolicies {
		if p.NamespaceID == namespaceID {
			return p, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListTTLPolicies() []*model.TTLPolicy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.TTLPolicy, 0, len(s.ttlPolicies))
	for _, p := range s.ttlPolicies {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) UpdateTTLPolicy(p *model.TTLPolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.ttlPolicies[p.ID]; !ok {
		return ErrNotFound
	}
	s.ttlPolicies[p.ID] = p
	return nil
}

func (s *MemoryStore) DeleteTTLPolicy(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.ttlPolicies[id]; !ok {
		return ErrNotFound
	}
	delete(s.ttlPolicies, id)
	return nil
}
