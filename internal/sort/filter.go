package sort

import (
	"strings"

	"github.com/YAPS-cli/yaps-cli/internal/youtube"
)

// FilterCriterion defines the available filtering options
type FilterCriterion string

const (
	// FilterByChannel filters by channel name or ID
	FilterByChannel FilterCriterion = "channel"
	// FilterByLanguage filters by language code
	FilterByLanguage FilterCriterion = "language"
)

// FilterOptions defines how to filter videos
type FilterOptions struct {
	Criterion FilterCriterion
	Value     string // The value to filter by (e.g., channel name or language code)
	Exclude   bool   // If true, exclude matching videos instead of including them
}

// Filter filters a slice of videos according to the given options
func Filter(videos []*youtube.Video, opts FilterOptions) []*youtube.Video {
	var filtered []*youtube.Video
	value := strings.ToLower(opts.Value)

	for _, video := range videos {
		match := false

		switch opts.Criterion {
		case FilterByChannel:
			match = strings.ToLower(video.ChannelTitle) == value ||
				strings.ToLower(video.ChannelID) == value ||
				strings.Contains(strings.ToLower(video.ChannelTitle), value)
		case FilterByLanguage:
			match = strings.ToLower(video.Language) == value ||
				strings.HasPrefix(strings.ToLower(video.Language), value)
		}

		// Include or exclude based on match and Exclude flag
		if opts.Exclude {
			if !match {
				filtered = append(filtered, video)
			}
		} else {
			if match {
				filtered = append(filtered, video)
			}
		}
	}

	return filtered
}

// ExtractUniqueChannels returns a list of unique channels from the videos
func ExtractUniqueChannels(videos []*youtube.Video) []string {
	seen := make(map[string]bool)
	var channels []string

	for _, video := range videos {
		if video.ChannelTitle != "" && !seen[video.ChannelTitle] {
			seen[video.ChannelTitle] = true
			channels = append(channels, video.ChannelTitle)
		}
	}

	return channels
}

// ExtractUniqueLanguages returns a list of unique languages from the videos
func ExtractUniqueLanguages(videos []*youtube.Video) []string {
	seen := make(map[string]bool)
	var languages []string

	for _, video := range videos {
		if video.Language != "" && !seen[video.Language] {
			seen[video.Language] = true
			languages = append(languages, video.Language)
		}
	}

	return languages
}
