package service

import (
	"testing"
	"sensitivefilter/internal/model"
)

func TestWhitelistLookupEditCannotAlterFiltering(t *testing.T) {
	s := newEvaluatorService()
	w, err := s.CreateWhitelist(model.Whitelist{Term: "广告"})
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	stored, err := s.GetWhitelist(w.ID)
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	stored.Term = "普通"
	if _, err := s.CreateWord(model.Word{Term: "广告", Level: model.WordLevelHigh, Enabled: true}); err != nil { t.Fatalf("unexpected error: %v", err) }
	res, err := s.Detect("包含广告")
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if res.Verdict != model.DetectResultPass || res.MatchedCount != 0 { t.Fatalf("stored whitelist changed through input mutation: %+v", res) }
}
