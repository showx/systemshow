package display

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/showx/systemshow/internal/model"
)

// Format 输出格式。
type Format string

const (
	FormatTable Format = "table"
	FormatJSON  Format = "json"
)

// PrintServices 输出服务列表。
func PrintServices(w io.Writer, services []model.Service, format Format) error {
	switch format {
	case FormatJSON:
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(services)
	default:
		tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "UNIT\tLOAD\tACTIVE\tSUB\tENABLE\tBOOT\tCAN_ENABLE\tDESCRIPTION")
		for _, s := range services {
			boot := "-"
			if s.BootEnabled {
				boot = "yes"
			}
			can := "-"
			if s.CanEnable {
				can = "yes"
			}
			desc := s.Description
			if len(desc) > 48 {
				desc = desc[:45] + "..."
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
				s.Name,
				emptyDash(s.LoadState),
				emptyDash(s.ActiveState),
				emptyDash(s.SubState),
				emptyDash(s.EnableState),
				boot,
				can,
				desc,
			)
		}
		return tw.Flush()
	}
}

// PrintStats 输出统计摘要。
func PrintStats(w io.Writer, stats model.Stats, format Format) error {
	switch format {
	case FormatJSON:
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(stats)
	default:
		fmt.Fprintf(w, "Total services:     %d\n", stats.Total)
		fmt.Fprintf(w, "Boot enabled:       %d\n", stats.BootEnabled)
		fmt.Fprintf(w, "Can enable:         %d\n", stats.CanEnable)
		fmt.Fprintf(w, "Active (running):   %d\n", stats.Active)
		fmt.Fprintf(w, "Failed:             %d\n\n", stats.Failed)

		fmt.Fprintln(w, "By enable state:")
		for _, item := range sortedMap(stats.ByEnable) {
			fmt.Fprintf(w, "  %-20s %d\n", item.Key, item.Value)
		}

		fmt.Fprintln(w, "\nBy active state:")
		for _, item := range sortedMap(stats.ByActive) {
			fmt.Fprintf(w, "  %-20s %d\n", item.Key, item.Value)
		}

		if len(stats.TopCanEnable) > 0 {
			fmt.Fprintln(w, "\nServices that can be enabled (sample):")
			limit := len(stats.TopCanEnable)
			if limit > 10 {
				limit = 10
			}
			for i := 0; i < limit; i++ {
				fmt.Fprintf(w, "  %s\n", stats.TopCanEnable[i].Name)
			}
			if len(stats.TopCanEnable) > limit {
				fmt.Fprintf(w, "  ... and %d more\n", len(stats.TopCanEnable)-limit)
			}
		}
		return nil
	}
}

func emptyDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func sortedMap(m map[string]int) []struct {
	Key   string
	Value int
} {
	items := make([]struct {
		Key   string
		Value int
	}, 0, len(m))
	for k, v := range m {
		items = append(items, struct {
			Key   string
			Value int
		}{k, v})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Value == items[j].Value {
			return items[i].Key < items[j].Key
		}
		return items[i].Value > items[j].Value
	})
	return items
}

// FormatEnableResult 格式化 enable/disable 结果。
func FormatEnableResult(w io.Writer, unit, action, detail string) {
	fmt.Fprintf(w, "%s %s", action, unit)
	if detail != "" {
		fmt.Fprintf(w, ": %s", strings.TrimSpace(detail))
	}
	fmt.Fprintln(w)
}
