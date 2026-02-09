package youtube

import (
	"context"
	"fmt"

	"google.golang.org/api/youtube/v3"
)

// ListPlaylistVideos returns video IDs for a playlist
func (c *Client) ListPlaylistVideos(playlistID string) ([]string, error) {
	// Check quota before proceeding
	if c.quotaManager != nil {
		if err := c.quotaManager.UseQuota("ListPlaylistVideos"); err != nil {
			return nil, fmt.Errorf("quota exceeded: %w", err)
		}
	}

	videoIDs := make([]string, 0)
	nextPageToken := ""

	for {
		call := c.service.PlaylistItems.List([]string{"snippet, contentDetails"}).
			PlaylistId(playlistID).
			MaxResults(50)

		if nextPageToken != "" {
			call = call.PageToken(nextPageToken)
		}

		resp, err := call.Context(context.Background()).Do()
		if err != nil {
			return nil, fmt.Errorf("failed to list playlist videos: %w", err)
		}

		for _, item := range resp.Items {
			if item.ContentDetails != nil && item.ContentDetails.VideoId != "" {
				videoIDs = append(videoIDs, item.ContentDetails.VideoId)
			}
		}

		nextPageToken = resp.NextPageToken
		if nextPageToken == "" {
			break
		}
	}

	return videoIDs, nil
}

// GetPlaylist returns a playlist by its ID
func (c *Client) GetPlaylist(playlistID string) (*youtube.Playlist, error) {
	call := c.service.Playlists.List([]string{"snippet, contentDetails, status"})
	call = call.Id(playlistID)

	resp, err := call.Context(context.Background()).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get playlist: %w", err)
	}

	if len(resp.Items) == 0 {
		return nil, fmt.Errorf("playlist not found")
	}

	return resp.Items[0], nil
}

// GetVideo returns a video by its ID
func (c *Client) GetVideo(videoID string) (*youtube.Video, error) {
	call := c.service.Videos.List([]string{"snippet, contentDetails, statistics"})
	call = call.Id(videoID)

	resp, err := call.Context(context.Background()).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get video: %w", err)
	}

	if len(resp.Items) == 0 {
		return nil, fmt.Errorf("video not found")
	}

	return resp.Items[0], nil
}
