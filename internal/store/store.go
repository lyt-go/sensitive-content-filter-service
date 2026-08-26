// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"sensitivefilter/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// word 敏感词
	CreateWord(w *model.Word) error
	GetWord(id string) (*model.Word, error)
	GetWordByTerm(term string) (*model.Word, error)
	ListWords() []*model.Word
	UpdateWord(w *model.Word) error
	DeleteWord(id string) error

	// category 词库分类
	CreateCategory(c *model.Category) error
	GetCategory(id string) (*model.Category, error)
	ListCategories() []*model.Category
	UpdateCategory(c *model.Category) error
	DeleteCategory(id string) error

	// rule 过滤规则
	CreateRule(r *model.FilterRule) error
	GetRule(id string) (*model.FilterRule, error)
	ListRules() []*model.FilterRule
	UpdateRule(r *model.FilterRule) error
	DeleteRule(id string) error

	// whitelist 白名单
	CreateWhitelist(w *model.Whitelist) error
	GetWhitelist(id string) (*model.Whitelist, error)
	ListWhitelist() []*model.Whitelist
	UpdateWhitelist(w *model.Whitelist) error
	DeleteWhitelist(id string) error

	// hit_record 命中记录
	CreateHitRecord(h *model.HitRecord) error
	GetHitRecord(id string) (*model.HitRecord, error)
	ListHitRecords() []*model.HitRecord
	DeleteHitRecord(id string) error

	// detect_log 检测日志
	CreateDetectLog(l *model.DetectLog) error
	GetDetectLog(id string) (*model.DetectLog, error)
	ListDetectLogs() []*model.DetectLog
	DeleteDetectLog(id string) error
}
