package store

import (
	"sensitivefilter/internal/model"
)

func (s *MemoryStore) CreateDetectLog(l *model.DetectLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *l
	s.detectLogs[l.ID] = &cp
	return nil
}

func (s *MemoryStore) GetDetectLog(id string) (*model.DetectLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.detectLogs[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *l
	return &cp, nil
}

func (s *MemoryStore) ListDetectLogs() []*model.DetectLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.DetectLog, 0, len(s.detectLogs))
	for _, l := range s.detectLogs {
		cp := *l
		list = append(list, &cp)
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
