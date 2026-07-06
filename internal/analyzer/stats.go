package analyzer

import (
	"sort"

	"github.com/showx/systemshow/internal/model"
)

// Compute 从快照计算统计摘要。
func Compute(snap *model.Snapshot) model.Stats {
	stats := model.Stats{
		Total:    len(snap.Services),
		ByEnable: make(map[string]int),
		ByActive: make(map[string]int),
	}

	var canEnableNames []string

	for _, s := range snap.Services {
		stats.ByEnable[s.EnableState]++
		active := s.ActiveState
		if active == "" {
			active = "-"
		}
		stats.ByActive[active]++

		if s.BootEnabled {
			stats.BootEnabled++
		}
		if s.CanEnable {
			stats.CanEnable++
			canEnableNames = append(canEnableNames, s.Name)
		}
		if s.ActiveState == "active" {
			stats.Active++
		}
		if s.ActiveState == "failed" {
			stats.Failed++
		}
	}

	sort.Strings(canEnableNames)
	stats.TopCanEnable = namesToCounts(canEnableNames, 20)
	return stats
}

func namesToCounts(names []string, limit int) []model.NameCount {
	if len(names) == 0 {
		return nil
	}
	if limit <= 0 || limit > len(names) {
		limit = len(names)
	}
	items := make([]model.NameCount, 0, limit)
	for i := 0; i < limit && i < len(names); i++ {
		items = append(items, model.NameCount{Name: names[i], Count: 1})
	}
	return items
}
