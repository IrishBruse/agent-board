package board

import (
	"slices"
	"strings"
)

// MatchItems returns items that match the search query and label filter.
// Query matches key, title, or any label (case-insensitive). When labels is
// non-empty, an item must include at least one selected label.
func MatchItems(items []Item, query string, labels []string) []Item {
	q := strings.ToLower(strings.TrimSpace(query))
	filterLabels := make([]string, 0, len(labels))
	for _, label := range labels {
		if label != "" {
			filterLabels = append(filterLabels, label)
		}
	}
	var out []Item
	for _, item := range items {
		if q != "" && !itemMatchesQuery(item, q) {
			continue
		}
		if len(filterLabels) > 0 && !itemHasLabel(item, filterLabels) {
			continue
		}
		out = append(out, item)
	}
	return out
}

// DistinctLabels returns sorted unique labels across items.
func DistinctLabels(items []Item) []string {
	seen := map[string]struct{}{}
	for _, item := range items {
		for _, label := range item.Labels {
			if label == "" {
				continue
			}
			seen[label] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for label := range seen {
		out = append(out, label)
	}
	slices.Sort(out)
	return out
}

func itemMatchesQuery(item Item, q string) bool {
	if strings.Contains(strings.ToLower(item.Key), q) {
		return true
	}
	if strings.Contains(strings.ToLower(item.Title), q) {
		return true
	}
	for _, label := range item.Labels {
		if strings.Contains(strings.ToLower(label), q) {
			return true
		}
	}
	return false
}

func itemHasLabel(item Item, labels []string) bool {
	for _, want := range labels {
		if slices.Contains(item.Labels, want) {
			return true
		}
	}
	return false
}

// ColumnItems returns work items for one Kanban column after search, label filter,
// and archive rules. Archived items stay hidden unless the user is searching.
func ColumnItems(items []Item, query string, labels []string, column Status) []Item {
	matched := MatchItems(items, query, labels)
	searchActive := strings.TrimSpace(query) != ""
	var out []Item
	for _, item := range matched {
		if item.Archived && !searchActive {
			continue
		}
		if item.Status == column {
			out = append(out, item)
		}
	}
	return out
}
