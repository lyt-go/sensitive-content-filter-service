package model

import (
	"strings"
	"time"
)

const (
	DetectResultPass   = "pass"
	DetectResultBlock  = "block"
	DetectResultReject = "reject"
)

// DetectLog 表示一次内容检测的日志记录。
type DetectLog struct {
	ID           string    `json:"id"`
	ContentHash  string    `json:"content_hash"`
	Content      string    `json:"content"`
	MatchedCount int       `json:"matched_count"`
	Result       string    `json:"result"`
	CreatedAt    time.Time `json:"created_at"`
}

func (l *DetectLog) Validate() error {
	l.ContentHash = strings.TrimSpace(l.ContentHash)
	if l.ContentHash == "" {
		return NewValidationError("content_hash", "内容哈希不能为空")
	}
	if l.Result == "" {
		l.Result = DetectResultPass
	}
	return nil
}

type DetectLogFilter struct {
	Result  string
	Keyword string
}

func (f DetectLogFilter) Match(l *DetectLog) bool {
	if f.Result != "" && l.Result != f.Result {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(l.Content), k) {
			return false
		}
	}
	return true
}
