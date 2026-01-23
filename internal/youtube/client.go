package youtube

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/YAPS-cli/yaps-cli/internal/auth"
	"github.com/YAPS-cli/yaps-cli/internal/config"
	"google.golang.org/api/youtube/v3"
)

// ClientType defines the type of YouTube client
type ClientType int

const (
	// ClientTypeAPIKey uses an API key for authentication (for public data)
	ClientTypeAPIKey ClientType = iota
	// ClientTypeOAuth uses OAuth2 for authentication (for user data)
	ClientTypeOAuth
)

// apiKeyTransport is an HTTP transport that adds the API key to all requests
type apiKeyTransport struct {
	apiKey string
	base   http.RoundTripper
}

func (t *apiKeyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Add API key to query parameters
	q := req.URL.Query()
	q.Set("key", t.apiKey)
	req.URL.RawQuery = q.Encode()
	return t.base.RoundTrip(req)
}

// Client wraps the YouTube API service with authentication
type Client struct {
	service    *youtube.Service
	tokenMgr   *auth.TokenManager
	config     *config.Config
	httpClient *http.Client
	clientType ClientType
}

// NewOAuth creates a new YouTube API client with OAuth2 authentication
// Use this for operations that require user authentication (manage playlists)
func NewOAuth(ctx context.Context, cfg *config.Config) (*Client, error) {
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
		clientType: ClientTypeOAuth,
	}, nil
}

// NewAPIKey creates a new YouTube API client with API key authentication
// Use this for operations on public data (fetch video details, public playlists)
func NewAPIKey(ctx context.Context, cfg *config.Config) (*Client, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("API key not configured. Run 'yaps config set api-key YOUR_KEY' first")
	}

	// Create HTTP client with API key transport
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &apiKeyTransport{
			apiKey: cfg.APIKey,
			base:   http.DefaultTransport,
		},
	}

	// Create YouTube service
	service, err := youtube.New(httpClient)
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube service: %w", err)
	}

	return &Client{
		service:    service,
		config:     cfg,
		httpClient: httpClient,
		clientType: ClientTypeAPIKey,
	}, nil
}

// New creates a new YouTube API client (legacy, defaults to OAuth2)
// Deprecated: Use NewOAuth or NewAPIKey for explicit client type selection
func New(ctx context.Context, cfg *config.Config) (*Client, error) {
	return NewOAuth(ctx, cfg)
}

// Service returns the underlying YouTube service
func (c *Client) Service() *youtube.Service {
	return c.service
}

// Type returns the client type
func (c *Client) Type() ClientType {
	return c.clientType
}

// EnsureAuthenticated ensures the client has a valid access token (OAuth2 only)
func (c *Client) EnsureAuthenticated(ctx context.Context) error {
	if c.clientType == ClientTypeAPIKey {
		return nil // API key doesn't need authentication
	}
	if c.tokenMgr == nil {
		return fmt.Errorf("token manager not initialized")
	}
	return c.tokenMgr.EnsureAuthenticated(ctx)
}

// GetTokenInfo returns information about the current access token (OAuth2 only)
func (c *Client) GetTokenInfo() *auth.TokenInfo {
	if c.clientType == ClientTypeAPIKey || c.tokenMgr == nil {
		return nil
	}
	return c.tokenMgr.GetTokenInfo()
}
