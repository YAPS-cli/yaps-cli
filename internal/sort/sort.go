package sort

import (
	"fmt"

	"github.com/YAPS-cli/yaps-cli/internal/youtube"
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
	default:
		return "", fmt.Errorf("invalid sort criterion: %s (valid options: date, dateAdded, name, views, duration)", s)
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
	}
}

// SortOptions defines how to sort videos
type SortOptions struct {
	Criterion SortCriterion
	Ascending bool
}

// Sort sorts a slice of videos according to the given options
func Sort(videos []*youtube.Video, opts SortOptions) []*youtube.Video {
	// Make a copy to avoid modifying the original
	sorted := make([]*youtube.Video, len(videos))
	copy(sorted, videos)

	// Apply the appropriate sort
	switch opts.Criterion {
	case SortByDate:
		sortByDate(sorted, opts.Ascending)
	case SortByDateAdded:
		sortByDateAdded(sorted, opts.Ascending)
	case SortByName:
		sortByName(sorted, opts.Ascending)
	case SortByViews:
		sortByViews(sorted, opts.Ascending)
	case SortByDuration:
		sortByDuration(sorted, opts.Ascending)
	default:
		// Default to date added (original position)
		sortByDateAdded(sorted, opts.Ascending)
	}

	return sorted
}
