package service

import (
	"sort"
	"time"

	"sensitivefilter/internal/model"
	"sensitivefilter/pkg/idgen"
)

func (s *Service) CreateHitRecord(in model.HitRecord) (*model.HitRecord, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetWord(in.WordID); err != nil {
		return nil, model.NewValidationError("word_id", "关联敏感词不存在")
	}
	in.ID = idgen.Hex()
	in.CreatedAt = time.Now()
	if err := s.store.CreateHitRecord(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetHitRecord(id string) (*model.HitRecord, error) {
	return s.store.GetHitRecord(id)
}

func (s *Service) ListHitRecords(filter model.HitRecordFilter, page, size int) ([]*model.HitRecord, int, error) {
	all := s.store.ListHitRecords()
	matched := make([]*model.HitRecord, 0, len(all))
	for _, h := range all {
		if filter.Match(h) {
			matched = append(matched, h)
		}
	}
	sort.Slice(matched, func(a, b int) bool {
		return matched[a].CreatedAt.After(matched[b].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.HitRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteHitRecord(id string) error {
	if _, err := s.store.GetHitRecord(id); err != nil {
		return err
	}
	return s.store.DeleteHitRecord(id)
}
