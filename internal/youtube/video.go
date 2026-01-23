package youtube

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/api/youtube/v3"
)

// Video represents a YouTube video with its metadata
type Video struct {
	ID           string
	Title        string
	PublishedAt  time.Time
	ViewCount    int64
	Duration     time.Duration
	Position     int64  // Position in the original playlist
	ChannelID    string // Channel that uploaded the video
	ChannelTitle string // Channel name
	Language     string // Default audio language (may be empty)
}

// FetchVideoDetails fetches detailed information for multiple videos
// Recommended to use API key client for this operation (no OAuth overhead)
func (c *Client) FetchVideoDetails(ctx context.Context, videoIDs []string) (map[string]*Video, error) {
	if len(videoIDs) == 0 {
		return nil, nil
	}

	result := make(map[string]*Video)

	// YouTube API allows up to 50 video IDs per request
	const batchSize = 50
	for i := 0; i < len(videoIDs); i += batchSize {
		end := i + batchSize
		if end > len(videoIDs) {
			end = len(videoIDs)
		}
		batch := videoIDs[i:end]

		videos, err := c.fetchBatch(ctx, batch)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch batch %d-%d: %w", i, end, err)
		}

		for id, video := range videos {
			result[id] = video
		}
	}

	return result, nil
}

// fetchBatch fetches a batch of videos
func (c *Client) fetchBatch(ctx context.Context, videoIDs []string) (map[string]*Video, error) {
	resp, err := c.service.Videos.List([]string{"snippet", "contentDetails", "statistics"}).
		Id(videoIDs...).
		Context(ctx).
		Do()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch videos: %w", err)
	}

	result := make(map[string]*Video)
	for _, item := range resp.Items {
		video, err := parseVideo(item)
		if err != nil {
			return nil, fmt.Errorf("failed to parse video %s: %w", item.Id, err)
		}
		result[item.Id] = video
	}

	return result, nil
}

// parseVideo parses a YouTube API video response into our Video struct
func parseVideo(item *youtube.Video) (*Video, error) {
	v := &Video{
		ID:           item.Id,
		Title:        item.Snippet.Title,
		ChannelID:    item.Snippet.ChannelId,
		ChannelTitle: item.Snippet.ChannelTitle,
		Language:     item.Snippet.DefaultAudioLanguage,
	}

	// Fallback to default language if audio language is not set
	if v.Language == "" {
		v.Language = item.Snippet.DefaultLanguage
	}

	// Parse published date
	if item.Snippet.PublishedAt != "" {
		publishedAt, err := time.Parse(time.RFC3339, item.Snippet.PublishedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to parse published date: %w", err)
		}
		v.PublishedAt = publishedAt
	}

	// Parse duration (ISO 8601 format: PT1H2M3S)
	if item.ContentDetails.Duration != "" {
		duration, err := parseDuration(item.ContentDetails.Duration)
		if err != nil {
			return nil, fmt.Errorf("failed to parse duration: %w", err)
		}
		v.Duration = duration
	}

	// Parse view count
	if item.Statistics.ViewCount > 0 {
		v.ViewCount = int64(item.Statistics.ViewCount)
	}

	return v, nil
}

// parseDuration parses an ISO 8601 duration string (e.g., "PT1H2M3S")
func parseDuration(isoDuration string) (time.Duration, error) {
	// Simple parser for ISO 8601 duration
	// Format: PT{H}H{M}M{S}S
	var hours, minutes, seconds int

	// Skip "PT" prefix
	s := isoDuration[2:]

	// Parse hours
	for i := 0; i < len(s); i++ {
		if s[i] == 'H' {
			fmt.Sscanf(s[:i], "%d", &hours)
			s = s[i+1:]
			break
		}
	}

	// Parse minutes
	for i := 0; i < len(s); i++ {
		if s[i] == 'M' {
			fmt.Sscanf(s[:i], "%d", &minutes)
			s = s[i+1:]
			break
		}
	}

	// Parse seconds
	for i := 0; i < len(s); i++ {
		if s[i] == 'S' {
			fmt.Sscanf(s[:i], "%d", &seconds)
			break
		}
	}

	return time.Duration(hours)*time.Hour +
		time.Duration(minutes)*time.Minute +
		time.Duration(seconds)*time.Second, nil
}
