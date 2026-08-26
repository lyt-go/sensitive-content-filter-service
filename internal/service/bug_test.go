package service

import (
	"testing"
	"sensitivefilter/internal/model"
	"sensitivefilter/internal/store"
	"sensitivefilter/internal/config"
	"sensitivefilter/pkg/logger"
)

func TestHitRecordReadIsIsolatedFromCallerMutation(t *testing.T) {
	s := New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 10})
	w, err := s.CreateWord(model.Word{Term: "广告", Level: model.WordLevelHigh, Enabled: true})
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	h, err := s.CreateHitRecord(model.HitRecord{WordID: w.ID, Term: "广告", ContentHash: "hash", Position: 1})
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	got, err := s.store.GetHitRecord(h.ID)
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	got.WordID = "changed"
	stored, _ := s.store.GetHitRecord(h.ID)
	if stored.WordID != w.ID { t.Fatalf("caller mutation changed stored hit record: %q", stored.WordID) }
}
