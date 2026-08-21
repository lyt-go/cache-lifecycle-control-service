package store

import (
	"cachesvc/internal/model"
)

func (s *MemoryStore) CreateNamespace(n *model.Namespace) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.namespaces {
		if exist.Name == n.Name {
			return ErrConflict
		}
	}
	s.namespaces[n.ID] = n
	return nil
}

func (s *MemoryStore) GetNamespace(id string) (*model.Namespace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n, ok := s.namespaces[id]
	if !ok {
		return nil, ErrNotFound
	}
	return n, nil
}

func (s *MemoryStore) GetNamespaceByName(name string) (*model.Namespace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, n := range s.namespaces {
		if n.Name == name {
			return n, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListNamespaces() []*model.Namespace {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Namespace, 0, len(s.namespaces))
	for _, n := range s.namespaces {
		list = append(list, n)
	}
	return list
}

func (s *MemoryStore) UpdateNamespace(n *model.Namespace) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.namespaces[n.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.namespaces {
		if exist.ID != n.ID && exist.Name == n.Name {
			return ErrConflict
		}
	}
	s.namespaces[n.ID] = n
	return nil
}

func (s *MemoryStore) DeleteNamespace(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.namespaces[id]; !ok {
		return ErrNotFound
	}
	delete(s.namespaces, id)
	return nil
}
