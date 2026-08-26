package service

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"sensitivefilter/internal/model"
	"sensitivefilter/pkg/idgen"
)

// Match 表示一次命中的敏感词结果。
type Match struct {
	WordID   string `json:"word_id"`
	Term     string `json:"term"`
	Level    string `json:"level"`
	Position int    `json:"position"`
}

// DetectResult 表示内容检测结果。
type DetectResult struct {
	ContentHash string  `json:"content_hash"`
	Matched     []Match `json:"matched"`
	MatchedCount int    `json:"matched_count"`
	Verdict     string  `json:"verdict"`
}

func contentHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// Detect 检测文本内容，返回命中的敏感词与最终判定。
// 白名单中的词不会被命中；命中 forbidden 级别直接判 reject，其余判 block。
func (s *Service) Detect(content string) (*DetectResult, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, model.NewValidationError("content", "待检测内容不能为空")
	}

	// 白名单集合
	whitelist := make(map[string]bool)
	for _, wl := range s.store.ListWhitelist() {
		whitelist[wl.Term] = true
	}

	hash := contentHash(content)
	res := &DetectResult{ContentHash: hash, Matched: []Match{}, Verdict: model.DetectResultPass}

	reject := false
	for _, w := range s.store.ListWords() {
		if !w.Enabled {
			continue
		}
		if whitelist[w.Term] {
			continue
		}
		idx := strings.Index(content, w.Term)
		if idx < 0 {
			continue
		}
		res.Matched = append(res.Matched, Match{
			WordID: w.ID, Term: w.Term, Level: w.Level, Position: idx,
		})
		if w.Level == model.WordLevelForbidden {
			reject = true
		}
		// 命中记录持久化
		rec := &model.HitRecord{
			ID:          idgen.Hex(),
			WordID:      w.ID,
			Term:        w.Term,
			ContentHash: hash,
			Position:    idx,
			Mode:        model.RuleModeBlock,
			CreatedAt:   time.Now(),
		}
		_ = s.store.CreateHitRecord(rec)
	}

	res.MatchedCount = len(res.Matched)
	if reject {
		res.Verdict = model.DetectResultReject
	} else if res.MatchedCount > 0 {
		res.Verdict = model.DetectResultBlock
	}

	s.persistDetectLog(hash, content, res.Verdict, res.MatchedCount)
	s.log.Infof("检测内容 %s，命中 %d，判定 %s", hash[:8], res.MatchedCount, res.Verdict)
	return res, nil
}
