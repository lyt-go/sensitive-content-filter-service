package service

// StatsOverview 汇总敏感词过滤服务的统计指标。
type StatsOverview struct {
	TotalWords       int            `json:"total_words"`
	WordsByLevel     map[string]int `json:"words_by_level"`
	TotalCategories  int            `json:"total_categories"`
	TotalRules       int            `json:"total_rules"`
	TotalWhitelist   int            `json:"total_whitelist"`
	TotalHits        int            `json:"total_hits"`
	TotalDetections  int            `json:"total_detections"`
	DetectionsByVerdict map[string]int `json:"detections_by_verdict"`
}

// Stats 计算全局统计指标。
func (s *Service) Stats() *StatsOverview {
	words := s.store.ListWords()
	categories := s.store.ListCategories()
	rules := s.store.ListRules()
	whitelist := s.store.ListWhitelist()
	hits := s.store.ListHitRecords()
	logs := s.store.ListDetectLogs()

	ov := &StatsOverview{
		TotalWords:          len(words),
		WordsByLevel:        make(map[string]int),
		TotalCategories:     len(categories),
		TotalRules:          len(rules),
		TotalWhitelist:      len(whitelist),
		TotalHits:           len(hits),
		TotalDetections:     len(logs),
		DetectionsByVerdict: make(map[string]int),
	}
	for _, w := range words {
		ov.WordsByLevel[w.Level]++
	}
	for _, l := range logs {
		ov.DetectionsByVerdict[l.Result]++
	}
	return ov
}
