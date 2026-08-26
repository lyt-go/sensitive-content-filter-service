package service

import (
	"sort"
	"time"

	"sensitivefilter/internal/model"
	"sensitivefilter/pkg/idgen"
)

func (s *Service) GetDetectLog(id string) (*model.DetectLog, error) {
	return s.store.GetDetectLog(id)
}

func (s *Service) ListDetectLogs(filter model.DetectLogFilter, page, size int) ([]*model.DetectLog, int, error) {
	all := s.store.ListDetectLogs()
	matched := make([]*model.DetectLog, 0, len(all))
	for _, l := range all {
		if filter.Match(l) {
			matched = append(matched, l)
		}
	}
	sort.Slice(matched, func(a, b int) bool {
		return matched[a].CreatedAt.After(matched[b].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.DetectLog{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteDetectLog(id string) error {
	if _, err := s.store.GetDetectLog(id); err != nil {
		return err
	}
	return s.store.DeleteDetectLog(id)
}

// persistDetectLog 记录一次检测结果。
func (s *Service) persistDetectLog(hash, content, result string, matched int) {
	log := &model.DetectLog{
		ID:           idgen.Hex(),
		ContentHash:  hash,
		Content:      content,
		MatchedCount: matched,
		Result:       result,
		CreatedAt:    time.Now(),
	}
	_ = s.store.CreateDetectLog(log)
}
