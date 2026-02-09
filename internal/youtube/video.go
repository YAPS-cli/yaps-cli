package youtube

import (
	"context"
	"fmt"
	"time"

	"yaps-cli/internal/events"
	"yaps-cli/pkg/types/pubsub"

	"google.golang.org/api/youtube/v3"
)

// Video represents a YouTube video with its metadata
type Video struct {
	ID           string
	Title        string
	Description  string
	PublishedAt  time.Time
	ViewCount    int64
	Duration     time.Duration
	Position     int64  // Position in the original playlist
	ChannelID    string // Channel that uploaded the video
	ChannelTitle string // Channel name
	Language     string // Default audio language (may be empty)
}

// FetchVideoDetails fetches detailed information for multiple videos
// Uses cache when available to reduce API calls
// Recommended to use API key client for this operation (no OAuth overhead)
func (c *Client) FetchVideoDetails(ctx context.Context, videoIDs []string) (map[string]*Video, error) {
	// Check quota before proceeding
	if c.quotaManager != nil {
		if err := c.quotaManager.UseQuota("FetchVideoDetails"); err != nil {
			return nil, fmt.Errorf("quota exceeded: %w", err)
		}
	}

	if len(videoIDs) == 0 {
		return nil, nil
	}

	result := make(map[string]*Video)
	var uncachedIDs []string

	// Try to get from cache first
	if c.cache != nil {
		cached, err := c.cache.GetVideoCacheBatch(videoIDs)
		if err == nil {
			// Build result from cache
			for videoID, info := range cached {
				result[videoID] = &Video{
					ID:          videoID,
					Title:       info.Title,
					ViewCount:   info.ViewCount,
					PublishedAt: time.Time{}, // Not cached
					Duration:    0,           // Not cached
				}
			}
			// Find uncached IDs
			for _, id := range videoIDs {
				if _, found := result[id]; !found {
					uncachedIDs = append(uncachedIDs, id)
				}
			}
		} else {
			// Cache error, fetch all from API
			uncachedIDs = videoIDs
		}
	} else {
		// No cache, fetch all from API
		uncachedIDs = videoIDs
	}

	// Fetch uncached videos from API
	if len(uncachedIDs) > 0 {
		// YouTube API allows up to 50 video IDs per request
		const batchSize = 50
		for i := 0; i < len(uncachedIDs); i += batchSize {
			end := i + batchSize
			if end > len(uncachedIDs) {
				end = len(uncachedIDs)
			}
			batch := uncachedIDs[i:end]

			videos, err := c.fetchBatch(ctx, batch)
			if err != nil {
				return nil, fmt.Errorf("failed to fetch batch %d-%d: %w", i, end, err)
			}

			for id, video := range videos {
				result[id] = video

				// Update cache with fetched data
				if c.cache != nil {
					// Cache update in background (don't block on errors)
					go c.cache.UpsertVideoCache(id, video.Title, video.ViewCount)
				}
			}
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

// VideoFetchResult holds the result of a video fetch batch
type VideoFetchResult struct {
	Videos  map[string]*Video // Successfully fetched videos
	Missing []string          // Video IDs that were not returned by the API
}

// fetchBatchWithTracking fetches a batch of videos and tracks which ones were not returned
// This is important because YouTube API does not return videos that are deleted, private,
// or otherwise unavailable - they are simply omitted from the response.
func (c *Client) fetchBatchWithTracking(ctx context.Context, videoIDs []string) (*VideoFetchResult, error) {
	// Create a set of requested IDs for O(1) lookup
	requestedSet := make(map[string]bool, len(videoIDs))
	for _, id := range videoIDs {
		requestedSet[id] = true
	}

	resp, err := c.service.Videos.List([]string{"snippet", "contentDetails", "statistics"}).
		Id(videoIDs...).
		Context(ctx).
		Do()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch videos: %w", err)
	}

	result := &VideoFetchResult{
		Videos:  make(map[string]*Video),
		Missing: make([]string, 0, len(videoIDs)),
	}

	for _, item := range resp.Items {
		video, err := parseVideo(item)
		if err != nil {
			return nil, fmt.Errorf("failed to parse video %s: %w", item.Id, err)
		}
		result.Videos[item.Id] = video
	}

	// Find videos that were requested but not returned
	for _, id := range videoIDs {
		if _, found := result.Videos[id]; !found {
			result.Missing = append(result.Missing, id)
		}
	}

	return result, nil
}

// parseVideo parses a YouTube API video response into our Video struct
func parseVideo(item *youtube.Video) (*Video, error) {
	v := &Video{
		ID:           item.Id,
		Title:        item.Snippet.Title,
		Description:  item.Snippet.Description,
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

// FetchVideoDetailsWithPubSub fetches detailed information for multiple videos with pubsub progress events
// Emits progress events to the publisher during fetching
// Uses cache when available to reduce API calls
func (c *Client) FetchVideoDetailsWithPubSub(ctx context.Context, videoIDs []string, publisher pubsub.Publisher) (map[string]*Video, error) {
	if len(videoIDs) == 0 {
		return nil, nil
	}

	// Emit start event
	_ = c.publishEvent(publisher, events.VideoFetchEvent{
		Type:      events.EventVideoFetchStart,
		BatchSize: len(videoIDs),
		Total:     (len(videoIDs) + 49) / 50, // Approximate batch count
		Timestamp: time.Now(),
	})

	result := make(map[string]*Video)
	var uncachedIDs []string

	// Try to get from cache first
	if c.cache != nil {
		cached, err := c.cache.GetVideoCacheBatch(videoIDs)
		if err == nil {
			// Build result from cache
			for videoID, info := range cached {
				result[videoID] = &Video{
					ID:          videoID,
					Title:       info.Title,
					ViewCount:   info.ViewCount,
					PublishedAt: time.Time{}, // Not cached
					Duration:    0,           // Not cached
				}
			}
			// Find uncached IDs
			for _, id := range videoIDs {
				if _, found := result[id]; !found {
					uncachedIDs = append(uncachedIDs, id)
				}
			}
		} else {
			// Cache error, fetch all from API
			uncachedIDs = videoIDs
		}
	} else {
		// No cache, fetch all from API
		uncachedIDs = videoIDs
	}

	// Fetch uncached videos from API
	if len(uncachedIDs) > 0 {
		// YouTube API allows up to 50 video IDs per request
		const batchSize = 50
		totalBatches := (len(uncachedIDs) + batchSize - 1) / batchSize

		for i := 0; i < len(uncachedIDs); i += batchSize {
			end := i + batchSize
			if end > len(uncachedIDs) {
				end = len(uncachedIDs)
			}
			batch := uncachedIDs[i:end]
			batchNum := i/batchSize + 1

			// Emit progress event
			_ = c.publishEvent(publisher, events.VideoFetchEvent{
				Type:      events.EventVideoFetchProgress,
				BatchSize: len(batch),
				Progress:  batchNum,
				Total:     totalBatches,
				Timestamp: time.Now(),
			})

			fetchResult, err := c.fetchBatchWithTracking(ctx, batch)
			if err != nil {
				// Emit error event
				_ = c.publishEvent(publisher, events.VideoFetchEvent{
					Type:      events.EventVideoFetchError,
					BatchSize: len(batch),
					Progress:  batchNum,
					Total:     totalBatches,
					Error:     err.Error(),
					Timestamp: time.Now(),
				})
				return nil, fmt.Errorf("failed to fetch batch %d-%d: %w", i, end, err)
			}

			for id, video := range fetchResult.Videos {
				result[id] = video

				// Update cache with fetched data
				if c.cache != nil {
					// Cache update in background (don't block on errors)
					go c.cache.UpsertVideoCache(id, video.Title, video.ViewCount)
				}
			}

			// Emit events for missing videos
			for _, missingID := range fetchResult.Missing {
				_ = c.publishEvent(publisher, events.VideoUnavailableEvent{
					Type:      events.EventVideoUnavailable,
					VideoID:   missingID,
					BatchNum:  batchNum,
					Timestamp: time.Now(),
				})
			}
		}
	}

	// Emit complete event
	_ = c.publishEvent(publisher, events.VideoFetchEvent{
		Type:      events.EventVideoFetchComplete,
		BatchSize: len(result),
		Total:     len(result),
		Timestamp: time.Now(),
	})

	return result, nil
}

// publishEvent helper to marshal and publish an event
func (c *Client) publishEvent(publisher pubsub.Publisher, event any) error {
	if publisher == nil {
		return nil
	}
	data, err := events.MarshalEvent(event)
	if err != nil {
		return err
	}
	return publisher.Publish(data)
}
