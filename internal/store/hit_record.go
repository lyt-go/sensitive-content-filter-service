package store

import (
	"sensitivefilter/internal/model"
)

func (s *MemoryStore) CreateHitRecord(h *model.HitRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *h
	s.hitRecords[h.ID] = &cp
	return nil
}

func (s *MemoryStore) GetHitRecord(id string) (*model.HitRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	h, ok := s.hitRecords[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *h
	return &cp, nil
}

func (s *MemoryStore) ListHitRecords() []*model.HitRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.HitRecord, 0, len(s.hitRecords))
	for _, h := range s.hitRecords {
		cp := *h
		list = append(list, &cp)
	}
	return list
}

func (s *MemoryStore) DeleteHitRecord(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.hitRecords[id]; !ok {
		return ErrNotFound
	}
	delete(s.hitRecords, id)
	return nil
}
