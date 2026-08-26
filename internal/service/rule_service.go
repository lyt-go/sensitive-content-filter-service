package service

import (
	"sort"
	"time"

	"sensitivefilter/internal/model"
	"sensitivefilter/pkg/idgen"
)

func (s *Service) CreateRule(in model.FilterRule) (*model.FilterRule, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateRule(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetRule(id string) (*model.FilterRule, error) {
	return s.store.GetRule(id)
}

func (s *Service) ListRules(filter model.RuleFilter, page, size int) ([]*model.FilterRule, int, error) {
	all := s.store.ListRules()
	matched := make([]*model.FilterRule, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(a, b int) bool { return matched[a].Name < matched[b].Name })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.FilterRule{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateRule(id string, in model.FilterRule) (*model.FilterRule, error) {
	exist, err := s.store.GetRule(id)
	if err != nil {
		return nil, err
	}
	exist.Name = in.Name
	exist.Mode = in.Mode
	exist.Replacement = in.Replacement
	exist.CategoryIDs = in.CategoryIDs
	exist.Enabled = in.Enabled
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateRule(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteRule(id string) error {
	if _, err := s.store.GetRule(id); err != nil {
		return err
	}
	return s.store.DeleteRule(id)
}
