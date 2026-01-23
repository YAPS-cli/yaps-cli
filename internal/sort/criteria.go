package sort

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/YAPS-cli/yaps-cli/internal/youtube"
)

// sortByDate sorts videos by their published date
func sortByDate(videos []*youtube.Video, ascending bool) {
	sort.SliceStable(videos, func(i, j int) bool {
		if ascending {
			return videos[i].PublishedAt.Before(videos[j].PublishedAt)
		}
		return videos[i].PublishedAt.After(videos[j].PublishedAt)
	})
}

// sortByDateAdded sorts videos by their position in the original playlist
func sortByDateAdded(videos []*youtube.Video, ascending bool) {
	sort.SliceStable(videos, func(i, j int) bool {
		if ascending {
			return videos[i].Position < videos[j].Position
		}
		return videos[i].Position > videos[j].Position
	})
}

// sortByName sorts videos alphabetically by title (case-insensitive)
func sortByName(videos []*youtube.Video, ascending bool) {
	sort.SliceStable(videos, func(i, j int) bool {
		titleI := strings.ToLower(videos[i].Title)
		titleJ := strings.ToLower(videos[j].Title)

		if ascending {
			return titleI < titleJ
		}
		return titleI > titleJ
	})
}

// sortByViews sorts videos by view count
func sortByViews(videos []*youtube.Video, ascending bool) {
	sort.SliceStable(videos, func(i, j int) bool {
		if ascending {
			return videos[i].ViewCount < videos[j].ViewCount
		}
		return videos[i].ViewCount > videos[j].ViewCount
	})
}

// sortByDuration sorts videos by duration
func sortByDuration(videos []*youtube.Video, ascending bool) {
	sort.SliceStable(videos, func(i, j int) bool {
		durI := videos[i].Duration
		durJ := videos[j].Duration

		if ascending {
			return durI < durJ
		}
		return durI > durJ
	})
}

// sortByChannel sorts videos alphabetically by channel name (case-insensitive)
func sortByChannel(videos []*youtube.Video, ascending bool) {
	sort.SliceStable(videos, func(i, j int) bool {
		channelI := strings.ToLower(videos[i].ChannelTitle)
		channelJ := strings.ToLower(videos[j].ChannelTitle)

		if ascending {
			return channelI < channelJ
		}
		return channelI > channelJ
	})
}

// sortByLanguage sorts videos alphabetically by language code
func sortByLanguage(videos []*youtube.Video, ascending bool) {
	sort.SliceStable(videos, func(i, j int) bool {
		langI := strings.ToLower(videos[i].Language)
		langJ := strings.ToLower(videos[j].Language)

		// Put empty languages at the end
		if langI == "" && langJ != "" {
			return false
		}
		if langI != "" && langJ == "" {
			return true
		}

		if ascending {
			return langI < langJ
		}
		return langI > langJ
	})
}

// sortByViewsPerTime sorts videos by views per hour since release
func sortByViewsPerTime(videos []*youtube.Video, ascending bool) {
	sort.SliceStable(videos, func(i, j int) bool {
		// Calculate views per hour for each video
		var viewsPerHourI, viewsPerHourJ float64

		if !videos[i].PublishedAt.IsZero() {
			hoursSinceI := float64(time.Since(videos[i].PublishedAt).Hours())
			if hoursSinceI > 0 {
				viewsPerHourI = float64(videos[i].ViewCount) / hoursSinceI
			}
		}

		if !videos[j].PublishedAt.IsZero() {
			hoursSinceJ := float64(time.Since(videos[j].PublishedAt).Hours())
			if hoursSinceJ > 0 {
				viewsPerHourJ = float64(videos[j].ViewCount) / hoursSinceJ
			}
		}

		if ascending {
			return viewsPerHourI < viewsPerHourJ
		}
		return viewsPerHourI > viewsPerHourJ
	})
}

// Helper functions for displaying sort information

// GetSortLabel returns a human-readable label for a sort criterion
func GetSortLabel(criterion SortCriterion) string {
	switch criterion {
	case SortByDate:
		return "Publish Date"
	case SortByDateAdded:
		return "Date Added to Playlist"
	case SortByName:
		return "Name (A-Z)"
	case SortByViews:
		return "View Count"
	case SortByDuration:
		return "Duration"
	case SortByChannel:
		return "Channel Name"
	case SortByLanguage:
		return "Language"
	case SortByViewsPerTime:
		return "Views Per Hour"
	default:
		return string(criterion)
	}
}

// GetSortDirection returns a human-readable direction label
func GetSortDirection(ascending bool) string {
	if ascending {
		return "Ascending"
	}
	return "Descending"
}

// FormatDuration formats a duration in a human-readable way
func FormatDuration(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}

// FormatViewCount formats a view count in a human-readable way
func FormatViewCount(count int64) string {
	if count >= 1_000_000_000 {
		return fmt.Sprintf("%.1fB", float64(count)/1_000_000_000)
	}
	if count >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(count)/1_000_000)
	}
	if count >= 1_000 {
		return fmt.Sprintf("%.1fK", float64(count)/1_000)
	}
	return fmt.Sprintf("%d", count)
}
