package model

import (
	"strings"
	"time"
)

const (
	RuleModeBlock   = "block"
	RuleModeReplace = "replace"
	RuleModeFlag    = "flag"
)

var ruleModes = map[string]bool{
	RuleModeBlock: true, RuleModeReplace: true, RuleModeFlag: true,
}

// FilterRule 表示一条过滤规则（决定命中后如何处置）。
type FilterRule struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Mode        string    `json:"mode"`
	Replacement string    `json:"replacement"`
	CategoryIDs string    `json:"category_ids"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (r *FilterRule) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Mode = strings.TrimSpace(r.Mode)
	r.Replacement = strings.TrimSpace(r.Replacement)
	r.CategoryIDs = strings.TrimSpace(r.CategoryIDs)
	if r.Name == "" {
		return NewValidationError("name", "规则名称不能为空")
	}
	if r.Mode == "" {
		r.Mode = RuleModeBlock
	}
	if !ruleModes[r.Mode] {
		return NewValidationError("mode", "过滤模式不合法")
	}
	if r.Mode == RuleModeReplace && r.Replacement == "" {
		return NewValidationError("replacement", "替换模式下必须提供替换文本")
	}
	return nil
}

// CategoryIDsSlice 返回规则关联的分类 ID 列表。
func (r *FilterRule) CategoryIDsSlice() []string {
	if r.CategoryIDs == "" {
		return nil
	}
	parts := strings.Split(r.CategoryIDs, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

type RuleFilter struct {
	Mode    string
	Keyword string
	Enabled *bool
}

func (f RuleFilter) Match(r *FilterRule) bool {
	if f.Mode != "" && r.Mode != f.Mode {
		return false
	}
	if f.Enabled != nil && r.Enabled != *f.Enabled {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(r.Name), k) {
			return false
		}
	}
	return true
}
