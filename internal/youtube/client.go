package youtube

import (
	"context"
	"fmt"
	"net/http"

	"github.com/YAPS-cli/yaps-cli/internal/auth"
	"github.com/YAPS-cli/yaps-cli/internal/config"
	"google.golang.org/api/youtube/v3"
)

// Client wraps the YouTube API service with authentication
type Client struct {
	service     *youtube.Service
	tokenMgr    *auth.TokenManager
	config      *config.Config
	httpClient  *http.Client
}

// New creates a new YouTube API client
func New(ctx context.Context, cfg *config.Config) (*Client, error) {
	tokenMgr := auth.NewTokenManager(cfg)

	// Ensure we have a valid token
	if err := tokenMgr.EnsureAuthenticated(ctx); err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	// Create HTTP client with OAuth2 transport
	httpClient, err := tokenMgr.HTTPClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP client: %w", err)
	}

	// Create YouTube service
	service, err := youtube.New(httpClient)
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube service: %w", err)
	}

	return &Client{
		service:    service,
		tokenMgr:   tokenMgr,
		config:     cfg,
		httpClient: httpClient,
	}, nil
}

// Service returns the underlying YouTube service
func (c *Client) Service() *youtube.Service {
	return c.service
}

// EnsureAuthenticated ensures the client has a valid access token
func (c *Client) EnsureAuthenticated(ctx context.Context) error {
	return c.tokenMgr.EnsureAuthenticated(ctx)
}

// GetTokenInfo returns information about the current access token
func (c *Client) GetTokenInfo() *auth.TokenInfo {
	return c.tokenMgr.GetTokenInfo()
}
