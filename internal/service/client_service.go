package service

import (
	"sort"
	"time"

	"cachesvc/internal/model"
	"cachesvc/pkg/idgen"
)

// CreateClient 创建客户端。
func (s *Service) CreateClient(input model.Client) (*model.Client, error) {
	c := &model.Client{
		ID:        idgen.Hex(),
		Name:      input.Name,
		APIKey:    input.APIKey,
		Status:    input.Status,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateClient(c); err != nil {
		return nil, err
	}
	return c, nil
}

// GetClient 按 ID 查询客户端。
func (s *Service) GetClient(id string) (*model.Client, error) {
	return s.store.GetClient(id)
}

// ListClients 分页查询客户端。
func (s *Service) ListClients(filter model.ClientFilter, page, size int) ([]*model.Client, int, error) {
	all := s.store.ListClients()
	matched := make([]*model.Client, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Client{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateClient 更新客户端。
func (s *Service) UpdateClient(id string, input model.Client) (*model.Client, error) {
	existing, err := s.store.GetClient(id)
	if err != nil {
		return nil, err
	}
	existing.Name = input.Name
	if input.APIKey != "" {
		existing.APIKey = input.APIKey
	}
	if input.Status != "" {
		existing.Status = input.Status
	}
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateClient(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteClient 删除客户端。
func (s *Service) DeleteClient(id string) error {
	return s.store.DeleteClient(id)
}
