package service

import (
	"sort"
	"time"

	"cachesvc/internal/model"
	"cachesvc/internal/store"
	"cachesvc/pkg/idgen"
)

// CreateTTLPolicy 创建 TTL 策略，命名空间必须存在且每个命名空间仅一条策略。
func (s *Service) CreateTTLPolicy(input model.TTLPolicy) (*model.TTLPolicy, error) {
	if _, err := s.store.GetNamespace(input.NamespaceID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("namespace_id", "命名空间不存在")
		}
		return nil, err
	}
	p := &model.TTLPolicy{
		ID:          idgen.Hex(),
		NamespaceID: input.NamespaceID,
		Name:        input.Name,
		DefaultTTL:  input.DefaultTTL,
		MaxTTL:      input.MaxTTL,
		CreatedAt:   time.Now(),
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateTTLPolicy(p); err != nil {
		return nil, err
	}
	return p, nil
}

// GetTTLPolicy 按 ID 查询策略。
func (s *Service) GetTTLPolicy(id string) (*model.TTLPolicy, error) {
	return s.store.GetTTLPolicy(id)
}

// ListTTLPolicies 查询全部策略。
func (s *Service) ListTTLPolicies(namespaceID string) []*model.TTLPolicy {
	all := s.store.ListTTLPolicies()
	out := make([]*model.TTLPolicy, 0, len(all))
	for _, p := range all {
		if namespaceID == "" || p.NamespaceID == namespaceID {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}

// UpdateTTLPolicy 更新策略。
func (s *Service) UpdateTTLPolicy(id string, input model.TTLPolicy) (*model.TTLPolicy, error) {
	existing, err := s.store.GetTTLPolicy(id)
	if err != nil {
		return nil, err
	}
	existing.Name = input.Name
	existing.DefaultTTL = input.DefaultTTL
	existing.MaxTTL = input.MaxTTL
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateTTLPolicy(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteTTLPolicy 删除策略。
func (s *Service) DeleteTTLPolicy(id string) error {
	return s.store.DeleteTTLPolicy(id)
}
