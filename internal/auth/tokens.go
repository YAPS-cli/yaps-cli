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
