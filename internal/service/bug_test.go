package service

import (
	"testing"
	"sensitivefilter/internal/model"
)

func TestStoredWordSurvivesReturnedObjectEdit(t *testing.T) {
	s := newEvaluatorService()
	w, err := s.CreateWord(model.Word{Term: "广告", Level: model.WordLevelHigh, Enabled: true})
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	stored, err := s.GetWord(w.ID)
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	stored.Term = "普通"
	res, err := s.Detect("这是一条广告")
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if res.Verdict != model.DetectResultBlock || res.MatchedCount != 1 { t.Fatalf("expected stored word to remain active, got %+v", res) }
}
