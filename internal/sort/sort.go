package sort

import (
	"fmt"

	"yaps-cli/internal/youtube"
)

// SortCriterion defines the available sorting options
type SortCriterion string

const (
	// SortByDate sorts by video publish date
	SortByDate SortCriterion = "date"
	// SortByDateAdded sorts by position in the original playlist (date added)
	SortByDateAdded SortCriterion = "dateAdded"
	// SortByName sorts alphabetically by video title
	SortByName SortCriterion = "name"
	// SortByViews sorts by view count
	SortByViews SortCriterion = "views"
	// SortByDuration sorts by video duration
	SortByDuration SortCriterion = "duration"
	// SortByChannel sorts alphabetically by channel name
	SortByChannel SortCriterion = "channel"
	// SortByLanguage sorts alphabetically by language code
	SortByLanguage SortCriterion = "language"
	// SortByViewsPerTime sorts by views per hour since release
	SortByViewsPerTime SortCriterion = "viewsPerTime"
)

// String returns the string representation of the sort criterion
func (s SortCriterion) String() string {
	return string(s)
}

// ParseSortCriterion parses a string into a SortCriterion
func ParseSortCriterion(s string) (SortCriterion, error) {
	switch s {
	case string(SortByDate):
		return SortByDate, nil
	case string(SortByDateAdded):
		return SortByDateAdded, nil
	case string(SortByName):
		return SortByName, nil
	case string(SortByViews):
		return SortByViews, nil
	case string(SortByDuration):
		return SortByDuration, nil
	case string(SortByChannel):
		return SortByChannel, nil
	case string(SortByLanguage):
		return SortByLanguage, nil
	case string(SortByViewsPerTime):
		return SortByViewsPerTime, nil
	default:
		return "", fmt.Errorf("invalid sort criterion: %s (valid options: date, dateAdded, name, views, duration, channel, language, viewsPerTime)", s)
	}
}

// AllSortCriteria returns all available sort criteria
func AllSortCriteria() []SortCriterion {
	return []SortCriterion{
		SortByDate,
		SortByDateAdded,
		SortByName,
		SortByViews,
		SortByDuration,
		SortByChannel,
		SortByLanguage,
		SortByViewsPerTime,
	}
}

// SortOption defines a single sort criterion with direction
type SortOption struct {
	Criterion SortCriterion
	Ascending bool
}

// SortOptions defines multiple sort criteria with their directions
// Criteria are applied in order (first is primary, then secondary, etc.)
type SortOptions struct {
	Criteria []SortOption
}

// SingleOption creates a SortOptions with a single criterion
func SingleOption(criterion SortCriterion, ascending bool) SortOptions {
	return SortOptions{
		Criteria: []SortOption{{Criterion: criterion, Ascending: ascending}},
	}
}

// Sort sorts a slice of videos according to the given options
// For multiple criteria, uses stable sort applied in reverse order
// (so the first criterion has the highest priority)
func Sort(videos []*youtube.Video, opts SortOptions) []*youtube.Video {
	// Make a copy to avoid modifying the original
	sorted := make([]*youtube.Video, len(videos))
	copy(sorted, videos)

	if len(opts.Criteria) == 0 {
		// Default to date added (original position)
		sortByDateAdded(sorted, true)
		return sorted
	}

	// Apply sorts in REVERSE order for stable sorting
	// Last criterion is applied first (lowest priority)
	// First criterion is applied last (highest priority)
	for i := len(opts.Criteria) - 1; i >= 0; i-- {
		opt := opts.Criteria[i]
		switch opt.Criterion {
		case SortByDate:
			sortByDate(sorted, opt.Ascending)
		case SortByDateAdded:
			sortByDateAdded(sorted, opt.Ascending)
		case SortByName:
			sortByName(sorted, opt.Ascending)
		case SortByViews:
			sortByViews(sorted, opt.Ascending)
		case SortByDuration:
			sortByDuration(sorted, opt.Ascending)
		case SortByChannel:
			sortByChannel(sorted, opt.Ascending)
		case SortByLanguage:
			sortByLanguage(sorted, opt.Ascending)
		case SortByViewsPerTime:
			sortByViewsPerTime(sorted, opt.Ascending)
		default:
			// Unknown criterion, skip
		}
	}

	return sorted
}
