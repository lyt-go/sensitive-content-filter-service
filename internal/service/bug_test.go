package service

import (
	"testing"
	"sensitivefilter/internal/model"
)

func TestInvalidWhitelistUpdateKeepsExistingTerm(t *testing.T) {
	s := newEvaluatorService()
	w, err := s.CreateWhitelist(model.Whitelist{Term: "广告"})
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if _, err = s.CreateWord(model.Word{Term: "广告", Level: model.WordLevelHigh, Enabled: true}); err != nil { t.Fatalf("unexpected error: %v", err) }
	if _, err = s.UpdateWhitelist(w.ID, model.Whitelist{Term: "   "}); err == nil { t.Fatal("expected validation error") }
	res, err := s.Detect("包含广告")
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if res.Verdict != model.DetectResultPass || res.MatchedCount != 0 { t.Fatalf("whitelist term was lost after invalid update: %+v", res) }
}
