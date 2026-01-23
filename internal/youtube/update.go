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
// Note: This is expensive in terms of API quota (50 units per video update)
// For large playlists, consider creating a new playlist instead
func (c *Client) UpdatePlaylistOrder(ctx context.Context, playlistID string, videoIDs []string) error {
	if len(videoIDs) == 0 {
		return fmt.Errorf("no videos to update")
	}

	// For each video, update its position
	for i, videoID := range videoIDs {
		if err := c.EnsureAuthenticated(ctx); err != nil {
			return err
		}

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
func (c *Client) CreatePlaylist(ctx context.Context, title string, description string) (string, error) {
	if err := c.EnsureAuthenticated(ctx); err != nil {
		return "", err
	}

	playlist := &youtube.Playlist{
		Snippet: &youtube.PlaylistSnippet{
			Title:       title,
			Description: description,
		},
		Status: &youtube.PlaylistStatus{
			PrivacyStatus: "public",
		},
	}

	resp, err := c.service.Playlists.Insert([]string{"snippet", "status"}, playlist).Context(ctx).Do()
	if err != nil {
		return "", fmt.Errorf("failed to create playlist: %w", err)
	}

	return resp.Id, nil
}

// AddVideosToPlaylist adds videos to a playlist in order
func (c *Client) AddVideosToPlaylist(ctx context.Context, playlistID string, videoIDs []string) error {
	if len(videoIDs) == 0 {
		return fmt.Errorf("no videos to add")
	}

	for _, videoID := range videoIDs {
		if err := c.EnsureAuthenticated(ctx); err != nil {
			return err
		}

		call := c.service.PlaylistItems.Insert([]string{"snippet"}, &youtube.PlaylistItem{
			Snippet: &youtube.PlaylistItemSnippet{
				PlaylistId: playlistID,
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
// This is needed for updating the position of a video
func (c *Client) GetPlaylistItemID(ctx context.Context, playlistID, videoID string) (string, error) {
	if err := c.EnsureAuthenticated(ctx); err != nil {
		return "", err
	}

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

// UpdatePlaylistWithSortedVideos updates or creates a playlist with sorted videos
func (c *Client) UpdatePlaylistWithSortedVideos(ctx context.Context, playlistID string, videos []*Video, mode OutputMode) (string, error) {
	if len(videos) == 0 {
		return "", fmt.Errorf("no videos to sort")
	}

	videoIDs := make([]string, len(videos))
	for i, v := range videos {
		videoIDs[i] = v.ID
	}

	switch mode {
	case OutputExisting:
		// For existing playlist, we need to fetch playlist item IDs
		// This is expensive, so we'll recommend creating a new playlist instead
		return "", fmt.Errorf("updating existing playlist is not recommended due to API quota limits. Use --output new instead")

	case OutputNew:
		// Get original playlist info to create a similar title
		info, err := c.GetPlaylistInfo(ctx, playlistID)
		if err != nil {
			return "", fmt.Errorf("failed to get playlist info: %w", err)
		}

		// Create new playlist
		newTitle := fmt.Sprintf("%s (Sorted)", info.Snippet.Title)
		newPlaylistID, err := c.CreatePlaylist(ctx, newTitle, info.Snippet.Description)
		if err != nil {
			return "", fmt.Errorf("failed to create new playlist: %w", err)
		}

		// Add videos in sorted order
		if err := c.AddVideosToPlaylist(ctx, newPlaylistID, videoIDs); err != nil {
			return "", fmt.Errorf("failed to add videos to new playlist: %w", err)
		}

		return newPlaylistID, nil

	default:
		return "", fmt.Errorf("invalid output mode: %s", mode)
	}
}
