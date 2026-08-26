package model

import (
	"strings"
	"time"
)

const (
	WordLevelNormal   = "normal"
	WordLevelHigh     = "high"
	WordLevelForbidden = "forbidden"
)

var wordLevels = map[string]bool{
	WordLevelNormal: true, WordLevelHigh: true, WordLevelForbidden: true,
}

// Word 表示一个敏感词条目。
type Word struct {
	ID         string    `json:"id"`
	Term       string    `json:"term"`
	CategoryID string    `json:"category_id"`
	Level      string    `json:"level"`
	Enabled    bool      `json:"enabled"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (w *Word) Validate() error {
	w.Term = strings.TrimSpace(w.Term)
	w.CategoryID = strings.TrimSpace(w.CategoryID)
	if w.Term == "" {
		return NewValidationError("term", "敏感词不能为空")
	}
	if w.Level == "" {
		w.Level = WordLevelNormal
	}
	if !wordLevels[w.Level] {
		return NewValidationError("level", "敏感词级别不合法")
	}
	return nil
}

type WordFilter struct {
	CategoryID string
	Level      string
	Keyword    string
	Enabled    *bool
}

func (f WordFilter) Match(w *Word) bool {
	if f.CategoryID != "" && w.CategoryID != f.CategoryID {
		return false
	}
	if f.Level != "" && w.Level != f.Level {
		return false
	}
	if f.Enabled != nil && w.Enabled != *f.Enabled {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(w.Term), k) {
			return false
		}
	}
	return true
}
