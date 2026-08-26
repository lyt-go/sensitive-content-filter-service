package service

import (
	"testing"
	"sensitivefilter/internal/model"
)

func TestInvalidWordUpdateKeepsExistingTerm(t *testing.T) {
	s := newEvaluatorService()
	w, err := s.CreateWord(model.Word{Term: "广告", Level: model.WordLevelHigh, Enabled: true})
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if _, err = s.UpdateWord(w.ID, model.Word{Term: "   ", Level: model.WordLevelHigh}); err == nil { t.Fatal("expected validation error") }
	res, err := s.Detect("包含广告")
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if res.Verdict != model.DetectResultBlock || res.MatchedCount != 1 { t.Fatalf("word term was cleared after invalid update: %+v", res) }
}
