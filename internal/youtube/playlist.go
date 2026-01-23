package youtube

import (
	"context"
	"fmt"

	"google.golang.org/api/youtube/v3"
)

// Playlist represents a YouTube playlist
type Playlist struct {
	ID          string
	Title       string
	Description string
	VideoCount  int64
	ChannelID   string
}

// PlaylistItem represents a video in a playlist with its position
type PlaylistItem struct {
	VideoID   string
	Position  int64
	Title     string // Populated after fetching video details
}

// FetchUserPlaylists fetches all playlists owned by the authenticated user
// Requires OAuth2 authentication (API key not supported)
func (c *Client) FetchUserPlaylists(ctx context.Context) ([]*Playlist, error) {
	if c.clientType == ClientTypeAPIKey {
		return nil, fmt.Errorf("fetching user playlists requires OAuth2 authentication, not API key")
	}

	var playlists []*Playlist
	nextPageToken := ""

	for {
		call := c.service.Playlists.List([]string{"snippet", "contentDetails"}).
			Mine(true).
			MaxResults(50)

		if nextPageToken != "" {
			call = call.PageToken(nextPageToken)
		}

		resp, err := call.Context(ctx).Do()
		if err != nil {
			return nil, fmt.Errorf("failed to fetch playlists: %w", err)
		}

		for _, item := range resp.Items {
			playlists = append(playlists, &Playlist{
				ID:          item.Id,
				Title:       item.Snippet.Title,
				Description: item.Snippet.Description,
				VideoCount:  item.ContentDetails.ItemCount,
				ChannelID:   item.Snippet.ChannelId,
			})
		}

		nextPageToken = resp.NextPageToken
		if nextPageToken == "" {
			break
		}
	}

	return playlists, nil
}

// FetchPlaylistItems fetches all items from a playlist
func (c *Client) FetchPlaylistItems(ctx context.Context, playlistID string) ([]*PlaylistItem, error) {
	var items []*PlaylistItem
 nextPageToken := ""

 for {
		// Note: EnsureAuthenticated is called in API key mode it returns nil (no-op)
		// This allows API key client to work for public playlists

		call := c.service.PlaylistItems.List([]string{"snippet", "contentDetails"}).
			PlaylistId(playlistID).
			MaxResults(50)

		if nextPageToken != "" {
			call = call.PageToken(nextPageToken)
		}

		resp, err := call.Context(ctx).Do()
		if err != nil {
			return nil, fmt.Errorf("failed to fetch playlist items (API error): %w", err)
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

	// Return empty slice instead of error for empty playlists
	return items, nil
}

// GetPlaylistInfo retrieves basic information about a playlist
// Works with both API key (public playlists) and OAuth (user's playlists)
func (c *Client) GetPlaylistInfo(ctx context.Context, playlistID string) (*youtube.Playlist, error) {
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
