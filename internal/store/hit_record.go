package store

import (
	"sensitivefilter/internal/model"
)

// cloneHitRecord 返回 h 的深拷贝，用于在存储与调用方之间隔离内存。
func cloneHitRecord(h *model.HitRecord) *model.HitRecord {
	if h == nil {
		return nil
	}
	cp := *h
	return &cp
}

func (s *MemoryStore) CreateHitRecord(h *model.HitRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hitRecords[h.ID] = cloneHitRecord(h)
	return nil
}

func (s *MemoryStore) GetHitRecord(id string) (*model.HitRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	h, ok := s.hitRecords[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneHitRecord(h), nil
}

func (s *MemoryStore) ListHitRecords() []*model.HitRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.HitRecord, 0, len(s.hitRecords))
	for _, h := range s.hitRecords {
		list = append(list, cloneHitRecord(h))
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
