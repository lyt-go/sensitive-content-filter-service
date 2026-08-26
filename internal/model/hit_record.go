package model

import (
	"strings"
	"time"
)

// HitRecord 表示一次命中的敏感词记录。
type HitRecord struct {
	ID          string    `json:"id"`
	WordID      string    `json:"word_id"`
	Term        string    `json:"term"`
	ContentHash string    `json:"content_hash"`
	Position    int       `json:"position"`
	Mode        string    `json:"mode"`
	CreatedAt   time.Time `json:"created_at"`
}

func (h *HitRecord) Validate() error {
	h.WordID = strings.TrimSpace(h.WordID)
	h.Term = strings.TrimSpace(h.Term)
	h.ContentHash = strings.TrimSpace(h.ContentHash)
	if h.WordID == "" {
		return NewValidationError("word_id", "敏感词 ID 不能为空")
	}
	if h.Term == "" {
		return NewValidationError("term", "命中词不能为空")
	}
	if h.Position < 0 {
		return NewValidationError("position", "命中位置不能为负")
	}
	return nil
}

type HitRecordFilter struct {
	WordID      string
	ContentHash string
}

func (f HitRecordFilter) Match(h *HitRecord) bool {
	if f.WordID != "" && h.WordID != f.WordID {
		return false
	}
	if f.ContentHash != "" && h.ContentHash != f.ContentHash {
		return false
	}
	return true
}
