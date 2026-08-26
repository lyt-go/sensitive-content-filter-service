package service

import (
	"sort"
	"time"

	"sensitivefilter/internal/model"
	"sensitivefilter/pkg/idgen"
)

func (s *Service) CreateWhitelist(in model.Whitelist) (*model.Whitelist, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	in.ID = idgen.Hex()
	in.CreatedAt = time.Now()
	if err := s.store.CreateWhitelist(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetWhitelist(id string) (*model.Whitelist, error) {
	return s.store.GetWhitelist(id)
}

func (s *Service) ListWhitelist(filter model.WhitelistFilter, page, size int) ([]*model.Whitelist, int, error) {
	all := s.store.ListWhitelist()
	matched := make([]*model.Whitelist, 0, len(all))
	for _, w := range all {
		if filter.Match(w) {
			matched = append(matched, w)
		}
	}
	sort.Slice(matched, func(a, b int) bool { return matched[a].Term < matched[b].Term })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Whitelist{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateWhitelist(id string, in model.Whitelist) (*model.Whitelist, error) {
	exist, err := s.store.GetWhitelist(id)
	if err != nil {
		return nil, err
	}
	exist.Term = in.Term
	exist.Reason = in.Reason
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateWhitelist(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteWhitelist(id string) error {
	if _, err := s.store.GetWhitelist(id); err != nil {
		return err
	}
	return s.store.DeleteWhitelist(id)
}
