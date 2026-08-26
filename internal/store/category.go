package store

import (
	"sensitivefilter/internal/model"
)

// cloneCategory 返回 c 的深拷贝，用于在存储与调用方之间隔离内存。
func cloneCategory(c *model.Category) *model.Category {
	if c == nil {
		return nil
	}
	cp := *c
	return &cp
}

func (s *MemoryStore) CreateCategory(c *model.Category) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.categories {
		if exist.Name == c.Name {
			return ErrConflict
		}
	}
	s.categories[c.ID] = cloneCategory(c)
	return nil
}

func (s *MemoryStore) GetCategory(id string) (*model.Category, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.categories[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneCategory(c), nil
}

func (s *MemoryStore) ListCategories() []*model.Category {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Category, 0, len(s.categories))
	for _, c := range s.categories {
		list = append(list, cloneCategory(c))
	}
	return list
}

func (s *MemoryStore) UpdateCategory(c *model.Category) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.categories[c.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.categories {
		if exist.ID != c.ID && exist.Name == c.Name {
			return ErrConflict
		}
	}
	s.categories[c.ID] = cloneCategory(c)
	return nil
}

func (s *MemoryStore) DeleteCategory(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.categories[id]; !ok {
		return ErrNotFound
	}
	delete(s.categories, id)
	return nil
}
