package service

import (
	"testing"
	"sensitivefilter/internal/model"
)

func TestCreatedRuleRemainsQueryableAfterResponseEdit(t *testing.T) {
	s := newEvaluatorService()
	r, err := s.CreateRule(model.FilterRule{Name: "默认规则", Mode: model.RuleModeBlock, Enabled: true})
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	stored, err := s.GetRule(r.ID)
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	stored.Name = "被改名"
	list, _, err := s.ListRules(model.RuleFilter{Keyword: "默认"}, 1, 10)
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if len(list) != 1 { t.Fatalf("stored rule changed through input mutation: %d", len(list)) }
}
