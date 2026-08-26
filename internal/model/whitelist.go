package model

import (
	"strings"
	"time"
)

// Whitelist 表示一个白名单词，命中白名单的词不会被过滤。
type Whitelist struct {
	ID        string    `json:"id"`
	Term      string    `json:"term"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

func (w *Whitelist) Validate() error {
	w.Term = strings.TrimSpace(w.Term)
	w.Reason = strings.TrimSpace(w.Reason)
	if w.Term == "" {
		return NewValidationError("term", "白名单词不能为空")
	}
	return nil
}

type WhitelistFilter struct {
	Keyword string
}

func (f WhitelistFilter) Match(w *Whitelist) bool {
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(w.Term), k) {
			return false
		}
	}
	return true
}
