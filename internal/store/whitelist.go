package store

import (
	"sensitivefilter/internal/model"
)

func (s *MemoryStore) CreateWhitelist(w *model.Whitelist) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.whitelist {
		if exist.Term == w.Term {
			return ErrConflict
		}
	}
	cp := *w
	s.whitelist[w.ID] = &cp
	return nil
}

func (s *MemoryStore) GetWhitelist(id string) (*model.Whitelist, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.whitelist[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *w
	return &cp, nil
}

func (s *MemoryStore) ListWhitelist() []*model.Whitelist {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Whitelist, 0, len(s.whitelist))
	for _, w := range s.whitelist {
		cp := *w
		list = append(list, &cp)
	}
	return list
}

func (s *MemoryStore) UpdateWhitelist(w *model.Whitelist) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.whitelist[w.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.whitelist {
		if exist.ID != w.ID && exist.Term == w.Term {
			return ErrConflict
		}
	}
	cp := *w
	s.whitelist[w.ID] = &cp
	return nil
}

func (s *MemoryStore) DeleteWhitelist(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.whitelist[id]; !ok {
		return ErrNotFound
	}
	delete(s.whitelist, id)
	return nil
}
