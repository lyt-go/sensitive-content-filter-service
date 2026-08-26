package store

import (
	"sensitivefilter/internal/model"
)

// cloneRule 返回 r 的深拷贝，用于在存储与调用方之间隔离内存。
func cloneRule(r *model.FilterRule) *model.FilterRule {
	if r == nil {
		return nil
	}
	cp := *r
	return &cp
}

func (s *MemoryStore) CreateRule(r *model.FilterRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.rules {
		if exist.Name == r.Name {
			return ErrConflict
		}
	}
	s.rules[r.ID] = cloneRule(r)
	return nil
}

func (s *MemoryStore) GetRule(id string) (*model.FilterRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.rules[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneRule(r), nil
}

func (s *MemoryStore) ListRules() []*model.FilterRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.FilterRule, 0, len(s.rules))
	for _, r := range s.rules {
		list = append(list, cloneRule(r))
	}
	return list
}

func (s *MemoryStore) UpdateRule(r *model.FilterRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.rules[r.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.rules {
		if exist.ID != r.ID && exist.Name == r.Name {
			return ErrConflict
		}
	}
	s.rules[r.ID] = cloneRule(r)
	return nil
}

func (s *MemoryStore) DeleteRule(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.rules[id]; !ok {
		return ErrNotFound
	}
	delete(s.rules, id)
	return nil
}
