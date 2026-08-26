package service

import (
	"errors"
	"testing"
	"sensitivefilter/internal/model"
	"sensitivefilter/internal/store"
	"sensitivefilter/internal/config"
	"sensitivefilter/pkg/logger"
)

type failingLogStore struct{ store.Store }
func (f failingLogStore) CreateDetectLog(*model.DetectLog) error { return errors.New("detect log storage unavailable") }

func TestDetectReportsDetectLogStorageFailure(t *testing.T) {
	s := New(failingLogStore{Store: store.NewMemoryStore()}, logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 10})
	if _, err := s.CreateWord(model.Word{Term: "广告", Level: model.WordLevelHigh, Enabled: true}); err != nil { t.Fatalf("unexpected error: %v", err) }
	if _, err := s.Detect("包含广告"); err == nil { t.Fatal("expected detect log storage error") }
}
