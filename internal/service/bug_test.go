package service

import (
	"testing"
	"sensitivefilter/internal/model"
)

func TestWordListEditCannotRewriteDetectionDictionary(t *testing.T) {
	s := newEvaluatorService()
	if _, err := s.CreateWord(model.Word{Term: "广告", Level: model.WordLevelHigh, Enabled: true}); err != nil { t.Fatalf("unexpected error: %v", err) }
	list, _, err := s.ListWords(model.WordFilter{}, 1, 10)
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	list[0].Term = "普通"
	res, err := s.Detect("这是一条广告")
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if res.Verdict != model.DetectResultBlock || res.MatchedCount != 1 { t.Fatalf("store changed through list result: %+v", res) }
}
