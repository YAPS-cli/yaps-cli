package youtube

import (
	"context"
	"fmt"

	"google.golang.org/api/youtube/v3"
)

// OutputMode determines whether to update an existing playlist or create a new one
type OutputMode string

const (
	// OutputExisting updates the existing playlist in place
	OutputExisting OutputMode = "existing"
	// OutputNew creates a new playlist with the sorted videos
	OutputNew OutputMode = "new"
)

// UpdatePlaylistOrder updates the order of videos in an existing playlist
// Requires OAuth2 authentication
// Note: This is expensive in terms of API quota (50 units per video update)
// For large playlists, consider creating a new playlist instead
func (c *Client) UpdatePlaylistOrder(ctx context.Context, playlistID string, videoIDs []string) error {
	// Check quota before proceeding
	if c.quotaManager != nil {
		if err := c.quotaManager.UseQuota("UpdatePlaylistOrder"); err != nil {
			return fmt.Errorf("quota exceeded: %w", err)
		}
	}

	if len(videoIDs) == 0 {
		return fmt.Errorf("no videos to update")
	}

	if c.clientType == ClientTypeAPIKey {
		return fmt.Errorf("updating playlist order requires OAuth2 authentication, not API key")
	}

	// For each video, update its position
	for i, videoID := range videoIDs {

		call := c.service.PlaylistItems.Update([]string{"snippet"}, &youtube.PlaylistItem{
			Id: videoID, // Note: This is the playlistItem ID, not video ID
			Snippet: &youtube.PlaylistItemSnippet{
				PlaylistId: playlistID,
				Position:   int64(i),
			},
		})

		_, err := call.Context(ctx).Do()
		if err != nil {
			return fmt.Errorf("failed to update position %d for video %s: %w", i, videoID, err)
		}
	}

	return nil
}

// CreatePlaylist creates a new playlist with the given title
// Requires OAuth2 authentication
func (c *Client) CreatePlaylist(ctx context.Context, title string, description string) (string, error) {
	return c.CreatePlaylistWithPrivacy(ctx, title, description, "public")
}

// CreatePlaylistWithPrivacy creates a new playlist with the given title, description, and privacy status
// Requires OAuth2 authentication
// Privacy status can be: "private", "public", or "unlisted"
func (c *Client) CreatePlaylistWithPrivacy(ctx context.Context, title string, description string, privacyStatus string) (string, error) {
	if c.clientType == ClientTypeAPIKey {
		return "", fmt.Errorf("creating a playlist requires OAuth2 authentication, not API key")
	}

	// Validate privacy status
	if privacyStatus != "private" && privacyStatus != "public" && privacyStatus != "unlisted" {
		return "", fmt.Errorf("invalid privacy status: %s (must be private, public, or unlisted)", privacyStatus)
	}

	playlist := &youtube.Playlist{
		Snippet: &youtube.PlaylistSnippet{
			Title:       title,
			Description: description,
		},
		Status: &youtube.PlaylistStatus{
			PrivacyStatus: privacyStatus,
		},
	}

	resp, err := c.service.Playlists.Insert([]string{"snippet", "status"}, playlist).Context(ctx).Do()
	if err != nil {
		return "", fmt.Errorf("failed to create playlist: %w", err)
	}

	return resp.Id, nil
}

// AddVideosToPlaylist adds videos to a playlist in order
// Requires OAuth2 authentication
func (c *Client) AddVideosToPlaylist(ctx context.Context, playlistID string, videoIDs []string) error {
	if len(videoIDs) == 0 {
		return fmt.Errorf("no videos to add")
	}

	if c.clientType == ClientTypeAPIKey {
		return fmt.Errorf("adding videos to a playlist requires OAuth2 authentication, not API key")
	}

	for i, videoID := range videoIDs {

		// Set position to maintain order when adding (0 = append to end, but we set explicit position)
		// Note: Position in insert specifies where to place the video item
		call := c.service.PlaylistItems.Insert([]string{"snippet"}, &youtube.PlaylistItem{
			Snippet: &youtube.PlaylistItemSnippet{
				PlaylistId: playlistID,
				Position:   int64(i), // Set explicit position to maintain order
				ResourceId: &youtube.ResourceId{
					Kind:    "youtube#video",
					VideoId: videoID,
				},
			},
		})

		_, err := call.Context(ctx).Do()
		if err != nil {
			return fmt.Errorf("failed to add video %s to playlist: %w", videoID, err)
		}
	}

	return nil
}

// GetPlaylistItemID retrieves the playlist item ID for a video in a playlist
// Works with both API key (public playlists) and OAuth (user's playlists)
// This is needed for updating the position of a video
func (c *Client) GetPlaylistItemID(ctx context.Context, playlistID, videoID string) (string, error) {
	// Search for the playlist item
	resp, err := c.service.PlaylistItems.List([]string{"id"}).
		PlaylistId(playlistID).
		VideoId(videoID).
		Context(ctx).
		Do()
	if err != nil {
		return "", fmt.Errorf("failed to fetch playlist item: %w", err)
	}

	if len(resp.Items) == 0 {
		return "", fmt.Errorf("playlist item not found")
	}

	return resp.Items[0].Id, nil
}

// UpdatePlaylistWithSortedVideos creates a new playlist with sorted videos
// Requires OAuth2 authentication
// Note: Due to API quota limits (~50 units per video), we always create a new playlist
// rather than updating the existing one in place.
func (c *Client) UpdatePlaylistWithSortedVideos(ctx context.Context, playlistID string, videos []*Video, sortCriterionLabel string) (string, error) {
	if len(videos) == 0 {
		return "", fmt.Errorf("no videos to sort")
	}

	if c.clientType == ClientTypeAPIKey {
		return "", fmt.Errorf("creating/updating playlists requires OAuth2 authentication, not API key")
	}

	videoIDs := make([]string, len(videos))
	for i, v := range videos {
		videoIDs[i] = v.ID
	}

	// Get original playlist info to create a better title
	info, err := c.GetPlaylistInfo(ctx, playlistID)
	if err != nil {
		return "", fmt.Errorf("failed to get playlist info: %w", err)
	}

	// Create new playlist with better naming
	var newTitle string
	if sortCriterionLabel != "" {
		newTitle = fmt.Sprintf("%s (%s)", info.Snippet.Title, sortCriterionLabel)
	} else {
		newTitle = fmt.Sprintf("%s (Sorted)", info.Snippet.Title)
	}

	newPlaylistID, err := c.CreatePlaylist(ctx, newTitle, info.Snippet.Description)
	if err != nil {
		return "", fmt.Errorf("failed to create new playlist: %w", err)
	}

	// Add videos in sorted order
	if err := c.AddVideosToPlaylist(ctx, newPlaylistID, videoIDs); err != nil {
		return "", fmt.Errorf("failed to add videos to new playlist: %w", err)
	}

	return newPlaylistID, nil
}
