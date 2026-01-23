package youtube

import (
	"context"
	"fmt"

	"google.golang.org/api/youtube/v3"
)

// PlaylistItem represents a video in a playlist with its position
type PlaylistItem struct {
	VideoID   string
	Position  int64
	Title     string // Populated after fetching video details
}

// FetchPlaylistItems fetches all items from a playlist
func (c *Client) FetchPlaylistItems(ctx context.Context, playlistID string) ([]*PlaylistItem, error) {
	var items []*PlaylistItem
 nextPageToken := ""

 for {
		// Ensure authenticated before each request
		if err := c.EnsureAuthenticated(ctx); err != nil {
			return nil, err
		}

		call := c.service.PlaylistItems.List([]string{"snippet", "contentDetails"}).
			PlaylistId(playlistID).
			MaxResults(50)

		if nextPageToken != "" {
			call = call.PageToken(nextPageToken)
		}

		resp, err := call.Context(ctx).Do()
		if err != nil {
			return nil, fmt.Errorf("failed to fetch playlist items: %w", err)
		}

		// Parse response
		for _, item := range resp.Items {
			items = append(items, &PlaylistItem{
				VideoID:  item.ContentDetails.VideoId,
				Position: item.Snippet.Position,
				Title:    item.Snippet.Title,
			})
		}

		// Check for more pages
		nextPageToken = resp.NextPageToken
		if nextPageToken == "" {
			break
		}
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("playlist is empty or not found")
	}

	return items, nil
}

// GetPlaylistInfo retrieves basic information about a playlist
func (c *Client) GetPlaylistInfo(ctx context.Context, playlistID string) (*youtube.Playlist, error) {
	if err := c.EnsureAuthenticated(ctx); err != nil {
		return nil, err
	}

	resp, err := c.service.Playlists.List([]string{"snippet", "contentDetails"}).
		Id(playlistID).
		Context(ctx).
		Do()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch playlist info: %w", err)
	}

	if len(resp.Items) == 0 {
		return nil, fmt.Errorf("playlist not found")
	}

	return resp.Items[0], nil
}
