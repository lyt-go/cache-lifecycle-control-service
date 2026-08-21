package service

import (
	"sort"
	"time"

	"cachesvc/internal/model"
	"cachesvc/internal/store"
	"cachesvc/pkg/idgen"
)

// recordEviction 写一条淘汰记录。
func (s *Service) recordEviction(namespaceID, key, reason string) error {
	now := time.Now()
	rec := &model.EvictionRecord{
		ID:          idgen.Hex(),
		NamespaceID: namespaceID,
		EntryKey:    key,
		Reason:      reason,
		EvictedAt:   now,
		CreatedAt:   now,
	}
	return s.store.CreateEvictionRecord(rec)
}

// recordHit 记录一次命中，更新当日命中统计。
func (s *Service) recordHit(namespaceID string) {
	s.recordAccess(namespaceID, true)
}

// recordMiss 记录一次未命中。
func (s *Service) recordMiss(namespaceID string) {
	s.recordAccess(namespaceID, false)
}

func (s *Service) recordAccess(namespaceID string, hit bool) {
	now := time.Now()
	date := now.Format("2006-01-02")
	stat, err := s.store.GetHitStat(namespaceID, date)
	if err == store.ErrNotFound {
		stat = &model.HitStat{
			ID:          idgen.Hex(),
			NamespaceID: namespaceID,
			Date:        date,
			UpdatedAt:   now,
		}
		if hit {
			stat.Hits = 1
		} else {
			stat.Misses = 1
		}
		stat.Total = stat.Hits + stat.Misses
		_ = s.store.CreateHitStat(stat)
		return
	}
	if hit {
		stat.Hits++
	} else {
		stat.Misses++
	}
	stat.Total = stat.Hits + stat.Misses
	stat.UpdatedAt = now
	_ = s.store.UpdateHitStat(stat)
}

// ensureNamespaceActive 校验命名空间存在且可用。
func (s *Service) ensureNamespaceActive(namespaceID string) error {
	n, err := s.store.GetNamespace(namespaceID)
	if err != nil {
		return err
	}
	if n.Status != model.NamespaceStatusActive {
		return model.NewValidationError("namespace_id", "命名空间已禁用")
	}
	return nil
}

// evictLRU 淘汰命名空间内最久未被访问的条目。
func (s *Service) evictLRU(namespaceID string) error {
	var oldest *model.Entry
	for _, e := range s.store.ListEntries() {
		if e.NamespaceID != namespaceID {
			continue
		}
		if oldest == nil || e.LastAccessAt.Before(oldest.LastAccessAt) {
			oldest = e
		}
	}
	if oldest == nil {
		return nil
	}
	if err := s.store.DeleteEntry(oldest.ID); err != nil {
		return err
	}
	return s.recordEviction(namespaceID, oldest.Key, model.EvictReasonLRU)
}

// Get 读取缓存，返回条目；未命中或已过期返回 ErrNotFound。
func (s *Service) Get(namespaceID, key string) (*model.Entry, error) {
	if err := s.ensureNamespaceActive(namespaceID); err != nil {
		return nil, err
	}
	e, err := s.store.GetEntryByKey(namespaceID, key)
	if err != nil {
		if err == store.ErrNotFound {
			s.recordMiss(namespaceID)
		}
		return nil, err
	}
	now := time.Now()
	if e.Expired(now) {
		// 已过期：删除并记录淘汰，算未命中
		_ = s.store.DeleteEntry(e.ID)
		_ = s.recordEviction(namespaceID, e.Key, model.EvictReasonExpired)
		s.recordMiss(namespaceID)
		return nil, store.ErrNotFound
	}
	e.LastAccessAt = now
	e.AccessCount++
	_ = s.store.UpdateEntry(e)
	s.recordHit(namespaceID)
	return e, nil
}

// Set 写入缓存；若命名空间已满触发 LRU 淘汰。key 已存在时更新。
func (s *Service) Set(namespaceID, key, value string, ttl int) (*model.Entry, error) {
	if err := s.ensureNamespaceActive(namespaceID); err != nil {
		return nil, err
	}
	ns, _ := s.store.GetNamespace(namespaceID)
	// TTL 策略校验
	if policy, err := s.store.GetTTLPolicyByNamespace(namespaceID); err == nil {
		if ttl <= 0 {
			ttl = policy.DefaultTTL
		}
		if err := policy.CheckTTL(ttl); err != nil {
			return nil, err
		}
	} else if ttl <= 0 {
		ttl = 300 // 默认 5 分钟
	}

	now := time.Now()
	// 已存在则更新
	if existing, err := s.store.GetEntryByKey(namespaceID, key); err == nil {
		existing.Value = value
		existing.TTLSeconds = ttl
		existing.ExpiresAt = now.Add(time.Duration(ttl) * time.Second)
		existing.LastAccessAt = now
		if err := s.store.UpdateEntry(existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	// 新增前检查容量，触发 LRU 淘汰
	if count := s.countEntries(namespaceID); count >= ns.MaxEntries {
		_ = s.evictLRU(namespaceID)
	}

	e := &model.Entry{
		ID:           idgen.Hex(),
		NamespaceID:  namespaceID,
		Key:          key,
		Value:        value,
		TTLSeconds:   ttl,
		CreatedAt:    now,
		ExpiresAt:    now.Add(time.Duration(ttl) * time.Second),
		LastAccessAt: now,
		AccessCount:  0,
	}
	if err := e.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateEntry(e); err != nil {
		return nil, err
	}
	return e, nil
}

// countEntries 统计命名空间下的条目数。
func (s *Service) countEntries(namespaceID string) int {
	n := 0
	for _, e := range s.store.ListEntries() {
		if e.NamespaceID == namespaceID {
			n++
		}
	}
	return n
}

// Delete 删除缓存条目并记录手动淘汰。
func (s *Service) Delete(namespaceID, key string) error {
	if err := s.ensureNamespaceActive(namespaceID); err != nil {
		return err
	}
	e, err := s.store.GetEntryByKey(namespaceID, key)
	if err != nil {
		return err
	}
	if err := s.store.DeleteEntry(e.ID); err != nil {
		return err
	}
	return s.recordEviction(namespaceID, key, model.EvictReasonManual)
}

// ListEntries 分页查询缓存条目。
func (s *Service) ListEntries(filter model.EntryFilter, page, size int) ([]*model.Entry, int, error) {
	now := time.Now()
	all := s.store.ListEntries()
	matched := make([]*model.Entry, 0, len(all))
	for _, e := range all {
		if filter.Match(e, now) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Entry{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// BatchDeleteExpired 批量删除命名空间下所有已过期条目。
func (s *Service) BatchDeleteExpired(namespaceID string) (int, error) {
	now := time.Now()
	deleted := 0
	for _, e := range s.store.ListEntries() {
		if e.NamespaceID != namespaceID || !e.Expired(now) {
			continue
		}
		if err := s.store.DeleteEntry(e.ID); err == nil {
			_ = s.recordEviction(namespaceID, e.Key, model.EvictReasonExpired)
			deleted++
		}
	}
	return deleted, nil
}
