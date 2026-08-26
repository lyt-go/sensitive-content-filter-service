package store

import (
	"sensitivefilter/internal/model"
)

// cloneWord 返回 w 的深拷贝，用于在存储与调用方之间隔离内存。
// 这样调用方修改读出的词条不会污染存储内部状态，反之亦然。
func cloneWord(w *model.Word) *model.Word {
	if w == nil {
		return nil
	}
	cp := *w
	return &cp
}

func (s *MemoryStore) CreateWord(w *model.Word) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.words {
		if exist.Term == w.Term {
			return ErrConflict
		}
	}
	// 存拷贝，避免调用方持有的指针与存储内部别名共享。
	s.words[w.ID] = cloneWord(w)
	return nil
}

func (s *MemoryStore) GetWord(id string) (*model.Word, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.words[id]
	if !ok {
		return nil, ErrNotFound
	}
	// 返回拷贝，防止外部修改读出的词条污染存储内部数据。
	return cloneWord(w), nil
}

func (s *MemoryStore) GetWordByTerm(term string) (*model.Word, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, w := range s.words {
		if w.Term == term {
			return cloneWord(w), nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListWords() []*model.Word {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Word, 0, len(s.words))
	for _, w := range s.words {
		list = append(list, cloneWord(w))
	}
	return list
}

func (s *MemoryStore) UpdateWord(w *model.Word) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.words[w.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.words {
		if exist.ID != w.ID && exist.Term == w.Term {
			return ErrConflict
		}
	}
	// 存拷贝，确保写入后的存储条目独立于调用方继续持有的对象。
	s.words[w.ID] = cloneWord(w)
	return nil
}

func (s *MemoryStore) DeleteWord(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.words[id]; !ok {
		return ErrNotFound
	}
	delete(s.words, id)
	return nil
}
