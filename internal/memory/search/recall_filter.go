package search

import "github.com/mnemon-dev/mnemon/internal/memory/model"

// RecallFilter limits candidates and graph traversal to matching stored fields.
// Empty fields impose no restriction, matching the basic recall filter contract.
type RecallFilter struct {
	Category string
	Source   string
}

func (f RecallFilter) active() bool {
	return f.Category != "" || f.Source != ""
}

func filterRecallInsights(all []*model.Insight, filter RecallFilter) []*model.Insight {
	if !filter.active() {
		return all
	}
	filtered := make([]*model.Insight, 0, len(all))
	for _, insight := range all {
		if filter.Category != "" && string(insight.Category) != filter.Category {
			continue
		}
		if filter.Source != "" && insight.Source != filter.Source {
			continue
		}
		filtered = append(filtered, insight)
	}
	return filtered
}
