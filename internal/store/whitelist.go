package store

import (
	"sensitivefilter/internal/model"
)

// cloneWhitelist 返回 w 的深拷贝，用于在存储与调用方之间隔离内存。
// 这样调用方修改读出的词条不会污染存储内部状态，反之亦然。
func cloneWhitelist(w *model.Whitelist) *model.Whitelist {
	if w == nil {
		return nil
	}
	cp := *w
	return &cp
}

func (s *MemoryStore) CreateWhitelist(w *model.Whitelist) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.whitelist {
		if exist.Term == w.Term {
			return ErrConflict
		}
	}
	// 存拷贝，避免调用方持有的指针与存储内部别名共享。
	s.whitelist[w.ID] = cloneWhitelist(w)
	return nil
}

func (s *MemoryStore) GetWhitelist(id string) (*model.Whitelist, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.whitelist[id]
	if !ok {
		return nil, ErrNotFound
	}
	// 返回拷贝，防止外部修改读出的词条污染存储内部数据。
	return cloneWhitelist(w), nil
}

func (s *MemoryStore) ListWhitelist() []*model.Whitelist {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Whitelist, 0, len(s.whitelist))
	for _, w := range s.whitelist {
		list = append(list, cloneWhitelist(w))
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
	// 存拷贝，确保写入后的存储条目独立于调用方继续持有的对象。
	s.whitelist[w.ID] = cloneWhitelist(w)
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
