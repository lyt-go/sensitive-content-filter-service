package store

import (
	"sync"

	"sensitivefilter/internal/model"
)

type MemoryStore struct {
	mu         sync.RWMutex
	words      map[string]*model.Word
	categories map[string]*model.Category
	rules      map[string]*model.FilterRule
	whitelist  map[string]*model.Whitelist
	hitRecords map[string]*model.HitRecord
	detectLogs map[string]*model.DetectLog
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		words:      make(map[string]*model.Word),
		categories: make(map[string]*model.Category),
		rules:      make(map[string]*model.FilterRule),
		whitelist:  make(map[string]*model.Whitelist),
		hitRecords: make(map[string]*model.HitRecord),
		detectLogs: make(map[string]*model.DetectLog),
	}
}

var _ Store = (*MemoryStore)(nil)
