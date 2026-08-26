package store

import (
	"sensitivefilter/internal/model"
)

// cloneDetectLog 返回 l 的深拷贝，用于在存储与调用方之间隔离内存。
func cloneDetectLog(l *model.DetectLog) *model.DetectLog {
	if l == nil {
		return nil
	}
	cp := *l
	return &cp
}

func (s *MemoryStore) CreateDetectLog(l *model.DetectLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.detectLogs[l.ID] = cloneDetectLog(l)
	return nil
}

func (s *MemoryStore) GetDetectLog(id string) (*model.DetectLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.detectLogs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneDetectLog(l), nil
}

func (s *MemoryStore) ListDetectLogs() []*model.DetectLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.DetectLog, 0, len(s.detectLogs))
	for _, l := range s.detectLogs {
		list = append(list, cloneDetectLog(l))
	}
	return list
}

func (s *MemoryStore) DeleteDetectLog(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.detectLogs[id]; !ok {
		return ErrNotFound
	}
	delete(s.detectLogs, id)
	return nil
}
