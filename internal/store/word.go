package store

import (
	"sensitivefilter/internal/model"
)

func (s *MemoryStore) CreateWord(w *model.Word) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.words {
		if exist.Term == w.Term {
			return ErrConflict
		}
	}
	cp := *w
	s.words[w.ID] = &cp
	return nil
}

func (s *MemoryStore) GetWord(id string) (*model.Word, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.words[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *w
	return &cp, nil
}

func (s *MemoryStore) GetWordByTerm(term string) (*model.Word, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, w := range s.words {
		if w.Term == term {
			cp := *w
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListWords() []*model.Word {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Word, 0, len(s.words))
	for _, w := range s.words {
		cp := *w
		list = append(list, &cp)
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
	cp := *w
	s.words[w.ID] = &cp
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
