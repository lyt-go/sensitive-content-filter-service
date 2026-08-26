package service

import (
	"errors"
	"testing"
	"sensitivefilter/internal/model"
	"sensitivefilter/internal/store"
	"sensitivefilter/internal/config"
	"sensitivefilter/pkg/logger"
)

type failingHitStore struct{ store.Store }
func (f failingHitStore) CreateHitRecord(*model.HitRecord) error { return errors.New("hit record storage unavailable") }

func TestDetectReportsHitRecordStorageFailure(t *testing.T) {
	s := New(failingHitStore{Store: store.NewMemoryStore()}, logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 10})
	if _, err := s.CreateWord(model.Word{Term: "广告", Level: model.WordLevelHigh, Enabled: true}); err != nil { t.Fatalf("unexpected error: %v", err) }
	if _, err := s.Detect("包含广告"); err == nil { t.Fatal("expected hit record storage error") }
}
