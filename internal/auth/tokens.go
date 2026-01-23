package auth

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/YAPS-cli/yaps-cli/internal/config"
	"golang.org/x/oauth2"
)

// TokenManager handles token refresh and authentication
type TokenManager struct {
	config     *config.Config
	authMgr    *Manager
	httpClient *http.Client
}

// NewTokenManager creates a new token manager
func NewTokenManager(cfg *config.Config) *TokenManager {
	return &TokenManager{
		config:  cfg,
		authMgr: NewManager(cfg),
	}
}

// EnsureAuthenticated ensures we have a valid access token, refreshing if necessary
func (tm *TokenManager) EnsureAuthenticated(ctx context.Context) error {
	// Check if we need to refresh
	if !tm.config.IsTokenExpired() {
		return nil
	}

	// Refresh the token
	token, err := tm.authMgr.RefreshToken(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh token: %w", err)
	}

	// Update config
	UpdateConfigTokens(tm.config, token)

	// Save config
	if err := tm.config.Save(); err != nil {
		return fmt.Errorf("failed to save updated config: %w", err)
	}

	return nil
}

// HTTPClient returns an HTTP client configured with OAuth2 token source
func (tm *TokenManager) HTTPClient(ctx context.Context) (*http.Client, error) {
	if tm.httpClient == nil {
		tokenSource, err := tm.authMgr.TokenSource(ctx)
		if err != nil {
			return nil, err
		}

		tm.httpClient = &http.Client{
			Timeout: 30 * time.Second,
			Transport: &oauth2.Transport{
				Source: tokenSource,
			},
		}
	}

	return tm.httpClient, nil
}

// TokenInfo returns information about the current token
type TokenInfo struct {
	AccessToken string
	Expiry      time.Time
	ExpiresIn   time.Duration
	IsExpired   bool
}

// GetTokenInfo returns information about the current access token
func (tm *TokenManager) GetTokenInfo() *TokenInfo {
	info := &TokenInfo{
		AccessToken: tm.config.AccessToken,
		Expiry:      tm.config.TokenExpiry,
		IsExpired:   tm.config.IsTokenExpired(),
	}

	if !tm.config.TokenExpiry.IsZero() {
		info.ExpiresIn = time.Until(tm.config.TokenExpiry)
		if info.ExpiresIn < 0 {
			info.ExpiresIn = 0
		}
	}

	return info
}

// ForceRefresh forces a token refresh regardless of expiry
func (tm *TokenManager) ForceRefresh(ctx context.Context) error {
	token, err := tm.authMgr.RefreshToken(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh token: %w", err)
	}

	UpdateConfigTokens(tm.config, token)

	return tm.config.Save()
}

// ValidateTokens checks if the current tokens are valid by making a test API call
func (tm *TokenManager) ValidateTokens(ctx context.Context) error {
	// No tokens to validate
	if tm.config.AccessToken == "" {
		return fmt.Errorf("no access token configured")
	}

	// If token is expired but we have a refresh token, try to refresh
	if tm.config.IsTokenExpired() && tm.config.RefreshToken != "" {
		if err := tm.ForceRefresh(ctx); err != nil {
			return fmt.Errorf("token expired and refresh failed: %w", err)
		}
		return nil
	}

	// Test the token with a simple API call to Google's userinfo endpoint
	client, err := tm.HTTPClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to create HTTP client: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to validate token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("token validation failed with status: %d", resp.StatusCode)
	}

	return nil
}
