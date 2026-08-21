package service

import (
	"sort"
	"time"

	"cachesvc/internal/model"
	"cachesvc/pkg/idgen"
)

// CreateNamespace 创建命名空间。
func (s *Service) CreateNamespace(input model.Namespace) (*model.Namespace, error) {
	n := &model.Namespace{
		ID:          idgen.Hex(),
		Name:        input.Name,
		Description: input.Description,
		MaxEntries:  input.MaxEntries,
		Status:      input.Status,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := n.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateNamespace(n); err != nil {
		return nil, err
	}
	return n, nil
}

// GetNamespace 按 ID 查询命名空间。
func (s *Service) GetNamespace(id string) (*model.Namespace, error) {
	return s.store.GetNamespace(id)
}

// ListNamespaces 分页查询命名空间。
func (s *Service) ListNamespaces(filter model.NamespaceFilter, page, size int) ([]*model.Namespace, int, error) {
	all := s.store.ListNamespaces()
	matched := make([]*model.Namespace, 0, len(all))
	for _, n := range all {
		if filter.Match(n) {
			matched = append(matched, n)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Namespace{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateNamespace 更新命名空间。
func (s *Service) UpdateNamespace(id string, input model.Namespace) (*model.Namespace, error) {
	existing, err := s.store.GetNamespace(id)
	if err != nil {
		return nil, err
	}
	existing.Name = input.Name
	existing.Description = input.Description
	if input.MaxEntries > 0 {
		existing.MaxEntries = input.MaxEntries
	}
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateNamespace(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteNamespace 删除命名空间。
func (s *Service) DeleteNamespace(id string) error {
	return s.store.DeleteNamespace(id)
}

// DisableNamespace 禁用命名空间，并清空其下所有缓存条目。
func (s *Service) DisableNamespace(id string) (*model.Namespace, int, error) {
	n, err := s.store.GetNamespace(id)
	if err != nil {
		return nil, 0, err
	}
	if n.Status == model.NamespaceStatusDisabled {
		return nil, 0, model.NewValidationError("status", "命名空间已处于禁用状态")
	}
	n.Status = model.NamespaceStatusDisabled
	n.UpdatedAt = time.Now()
	if err := s.store.UpdateNamespace(n); err != nil {
		return nil, 0, err
	}
	// 清空条目并写淘汰记录
	cleared := 0
	for _, e := range s.store.ListEntries() {
		if e.NamespaceID != id {
			continue
		}
		if err := s.store.DeleteEntry(e.ID); err == nil {
			_ = s.recordEviction(id, e.Key, model.EvictReasonDisabled)
			cleared++
		}
	}
	return n, cleared, nil
}
