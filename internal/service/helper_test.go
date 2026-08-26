package service

import (
	"sensitivefilter/internal/config"
	"sensitivefilter/internal/store"
	"sensitivefilter/pkg/logger"
)

func newEvaluatorService() *Service {
	return New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
}
