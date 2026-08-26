package service

import (
	"sort"
	"time"

	"sensitivefilter/internal/model"
	"sensitivefilter/pkg/idgen"
)

func (s *Service) CreateWord(in model.Word) (*model.Word, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateWord(&in); err != nil {
		return nil, err
	}
	s.log.Infof("添加敏感词 %q (级别 %s)", in.Term, in.Level)
	return &in, nil
}

func (s *Service) GetWord(id string) (*model.Word, error) {
	return s.store.GetWord(id)
}

func (s *Service) ListWords(filter model.WordFilter, page, size int) ([]*model.Word, int, error) {
	all := s.store.ListWords()
	matched := make([]*model.Word, 0, len(all))
	for _, w := range all {
		if filter.Match(w) {
			matched = append(matched, w)
		}
	}
	sort.Slice(matched, func(a, b int) bool {
		if matched[a].Level == matched[b].Level {
			return matched[a].Term < matched[b].Term
		}
		return matched[a].Level < matched[b].Level
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Word{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateWord(id string, in model.Word) (*model.Word, error) {
	exist, err := s.store.GetWord(id)
	if err != nil {
		return nil, err
	}
	// 在副本上应用更新，校验或写入失败时不会破坏存储中的原始词条。
	updated := *exist
	updated.Term = in.Term
	updated.CategoryID = in.CategoryID
	updated.Level = in.Level
	updated.Enabled = in.Enabled
	if err := updated.Validate(); err != nil {
		return nil, err
	}
	updated.UpdatedAt = time.Now()
	if err := s.store.UpdateWord(&updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *Service) DeleteWord(id string) error {
	if _, err := s.store.GetWord(id); err != nil {
		return err
	}
	return s.store.DeleteWord(id)
}
