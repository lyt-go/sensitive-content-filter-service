package service

import (
	"testing"
	"sensitivefilter/internal/model"
)

func TestInvalidCategoryUpdateKeepsExistingName(t *testing.T) {
	s := newEvaluatorService()
	c, err := s.CreateCategory(model.Category{Name: "暴力"})
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if _, err = s.UpdateCategory(c.ID, model.Category{Name: "   "}); err == nil { t.Fatal("expected validation error") }
	got, err := s.GetCategory(c.ID)
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if got.Name != "暴力" { t.Fatalf("category name was cleared after invalid update: %q", got.Name) }
}
