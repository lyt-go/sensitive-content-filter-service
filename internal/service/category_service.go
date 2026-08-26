package service

import (
	"sort"
	"time"

	"sensitivefilter/internal/model"
	"sensitivefilter/pkg/idgen"
)

func (s *Service) CreateCategory(in model.Category) (*model.Category, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateCategory(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetCategory(id string) (*model.Category, error) {
	return s.store.GetCategory(id)
}

func (s *Service) ListCategories(filter model.CategoryFilter, page, size int) ([]*model.Category, int, error) {
	all := s.store.ListCategories()
	matched := make([]*model.Category, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(a, b int) bool { return matched[a].Name < matched[b].Name })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Category{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCategory(id string, in model.Category) (*model.Category, error) {
	exist, err := s.store.GetCategory(id)
	if err != nil {
		return nil, err
	}
	exist.Name = in.Name
	exist.Description = in.Description
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateCategory(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteCategory(id string) error {
	if _, err := s.store.GetCategory(id); err != nil {
		return err
	}
	return s.store.DeleteCategory(id)
}
