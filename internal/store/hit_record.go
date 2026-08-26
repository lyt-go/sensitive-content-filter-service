package store

import (
	"sensitivefilter/internal/model"
)

// cloneHitRecord 返回 h 的值拷贝。HitRecord 仅含值类型字段，
// 解引用即等价于深拷贝，确保调用方对返回指针的修改不会泄漏回存储。
func cloneHitRecord(h *model.HitRecord) *model.HitRecord {
	cp := *h
	return &cp
}

// CreateHitRecord 存入传入记录的拷贝，避免调用方后续修改其指针
// 而污染已落库的状态。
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
