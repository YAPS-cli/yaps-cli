package youtube

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"yaps-cli/internal/auth"
	"yaps-cli/internal/config"
	"yaps-cli/internal/models"
	"yaps-cli/pkg/quota"

	"google.golang.org/api/googleapi"
	"google.golang.org/api/youtube/v3"
)

// VideoCache defines the interface for caching video information
type VideoCache interface {
	GetVideoCache(videoID string) (*models.CachedVideoInfo, error)
	GetVideoCacheBatch(videoIDs []string) (map[string]*models.CachedVideoInfo, error)
	UpsertVideoCache(videoID, title string, viewCount int64) error
}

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
	service      *youtube.Service
	tokenMgr     *auth.TokenManager
	config       *config.Config
	httpClient   *http.Client
	clientType   ClientType
	cache        VideoCache          // Optional cache for video information
	quotaManager *quota.QuotaManager // Quota manager for tracking API usage
	ctx          context.Context
}

func (c *Client) IsValid() error {
	switch {
	case c.clientType == ClientTypeOAuth && c.tokenMgr == nil:
		return fmt.Errorf("OAuth client missing token manager")
	case c.cache == nil:
		return fmt.Errorf("video cache not set")
	case c.config == nil:
		return fmt.Errorf("config not set")
	case c.quotaManager == nil:
		return fmt.Errorf("quota manager not set")
	default:
		return nil
	}
}

// NewOAuth creates a new YouTube API client with OAuth2 authentication
// Use this for operations that require user authentication (manage playlists)
func NewOAuth(opts ...ClientOption) (*Client, error) {
	// Initialize client with default values
	client := &Client{
		httpClient: &http.Client{},
		clientType: ClientTypeOAuth,
	}

	// Apply options
	for _, opt := range opts {
		opt(client)
	}

	// Create token manager before validation (required for OAuth clients)
	if client.config != nil {
		tokenMgr := auth.NewTokenManager(client.config)
		if err := tokenMgr.EnsureAuthenticated(client.ctx); err != nil {
			return nil, fmt.Errorf("authentication failed: %w", err)
		}
		client.tokenMgr = tokenMgr
	}

	if err := client.IsValid(); err != nil {
		return nil, fmt.Errorf("invalid client configuration: %w", err)
	}

	// Create HTTP client with OAuth2 transport
	httpClient, err := client.tokenMgr.HTTPClient(client.ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP client: %w", err)
	}

	client.httpClient = httpClient

	// Create YouTube service
	service, err := youtube.New(httpClient)
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube service: %w", err)
	}

	client.service = service

	return client, nil
}

// NewAPIKey creates a new YouTube API client with API key authentication
// Use this for operations on public data (fetch video details, public playlists)
func NewAPIKey(opts ...ClientOption) (*Client, error) {
	client := &Client{
		clientType: ClientTypeAPIKey,
	}
	for _, opt := range opts {
		opt(client)
	}

	if err := client.IsValid(); err != nil {
		return nil, fmt.Errorf("invalid client configuration: %w", err)
	}
	// Create HTTP client with API key transport
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &apiKeyTransport{
			apiKey: client.config.APIKey,
			base:   http.DefaultTransport,
		},
	}

	// Create YouTube service
	service, err := youtube.New(httpClient)
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube service: %w", err)
	}

	return &Client{
		service:      service,
		config:       client.config,
		httpClient:   httpClient,
		clientType:   ClientTypeAPIKey,
		quotaManager: client.quotaManager,
	}, nil
}

type ClientOption func(*Client)

func WithQuotaManager(qm *quota.QuotaManager) ClientOption {
	return func(c *Client) {
		c.quotaManager = qm
	}
}

func WithCache(cache VideoCache) ClientOption {
	return func(c *Client) {
		c.cache = cache
	}
}

func WithConfig(cfg *config.Config) ClientOption {
	return func(c *Client) {
		c.config = cfg
	}
}

func WithContext(ctx context.Context) ClientOption {
	return func(c *Client) {
		c.ctx = ctx
	}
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

// SetCache sets the video cache for this client
func (c *Client) SetCache(cache VideoCache) {
	c.cache = cache
}

// GetCache returns the video cache for this client (if set)
func (c *Client) GetCache() VideoCache {
	return c.cache
}

// IsQuotaExceededError checks if an error is a YouTube API quota exceeded error
func IsQuotaExceededError(err error) bool {
	if err == nil {
		return false
	}
	// Check if it's a googleapi.Error with code 403
	if gErr, ok := err.(*googleapi.Error); ok && gErr.Code == 403 {
		// Check if any error item has reason "quotaExceeded"
		for _, e := range gErr.Errors {
			if e.Reason == "quotaExceeded" {
				return true
			}
		}
	}
	return false
}
