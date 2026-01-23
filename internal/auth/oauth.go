package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/YAPS-cli/yaps-cli/internal/config"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	// OAuthScopes defines the OAuth2 scopes required for the application
	OAuthScopes = "https://www.googleapis.com/auth/youtube https://www.googleapis.com/auth/userinfo.email"
)

// Token represents an OAuth2 token with expiry
type Token struct {
	AccessToken  string
	RefreshToken string
	Expiry       int64 // Unix timestamp
}

// Manager handles OAuth2 authentication
type Manager struct {
	config *config.Config
}

// NewManager creates a new OAuth2 manager
func NewManager(cfg *config.Config) *Manager {
	return &Manager{config: cfg}
}

// StartFlow initiates the OAuth2 flow and returns the authorization code
func (m *Manager) StartFlow(ctx context.Context) (*Token, error) {
	// Create OAuth2 config
	oauthCfg := m.createConfig()

	// Start callback server
	codeChan := make(chan string, 1)
	errChan := make(chan error, 1)
	serverAddr := fmt.Sprintf(":%d", m.config.Port)

	// Start server synchronously to check for immediate errors
	if err := StartCallbackServer(codeChan, errChan, serverAddr); err != nil {
		return nil, fmt.Errorf("callback server error: %w", err)
	}

	// Generate authorization URL
	authURL := oauthCfg.AuthCodeURL("state", oauth2.AccessTypeOffline)

	// Print URL for user to visit
	fmt.Printf("\nOpen this URL in your browser to authorize:\n\n%s\n\n", authURL)
	fmt.Println("Waiting for authorization...")

	// Wait for code or error
	select {
	case code := <-codeChan:
		// Stop callback server
		ShutdownCallbackServer()
		// Exchange code for tokens
		return m.ExchangeCode(ctx, code)
	case err := <-errChan:
		ShutdownCallbackServer()
		return nil, err
	case <-ctx.Done():
		ShutdownCallbackServer()
		return nil, ctx.Err()
	}
}

// ExchangeCode exchanges an authorization code for tokens
func (m *Manager) ExchangeCode(ctx context.Context, code string) (*Token, error) {
	oauthCfg := m.createConfig()

	// Debug: log what we're using (without exposing the full secret)
	secretSuffix := ""
	if len(m.config.GcpClientSecret) > 8 {
		secretSuffix = m.config.GcpClientSecret[len(m.config.GcpClientSecret)-8:]
	}
	fmt.Printf("  Client ID: %s\n", m.config.GcpClientID)
	fmt.Printf("  Client Secret length: %d (suffix: ...%s)\n", len(m.config.GcpClientSecret), secretSuffix)
	fmt.Printf("  Redirect URL: %s\n", m.config.CallbackURL())
	fmt.Printf("  Code length: %d\n", len(code))
	fmt.Printf("  Scopes: %v\n", oauthCfg.Scopes)

	token, err := oauthCfg.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}

	return &Token{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		Expiry:       token.Expiry.Unix(),
	}, nil
}

// RefreshToken refreshes the access token using the refresh token
func (m *Manager) RefreshToken(ctx context.Context) (*Token, error) {
	if m.config.RefreshToken == "" {
		return nil, fmt.Errorf("no refresh token available")
	}

	oauthCfg := m.createConfig()

	token := &oauth2.Token{
		RefreshToken: m.config.RefreshToken,
	}

	source := oauthCfg.TokenSource(ctx, token)
	newToken, err := source.Token()
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	return &Token{
		AccessToken:  newToken.AccessToken,
		RefreshToken: newToken.RefreshToken,
		Expiry:       newToken.Expiry.Unix(),
	}, nil
}

// createConfig creates an OAuth2 config from the application config
func (m *Manager) createConfig() *oauth2.Config {
	return &oauth2.Config{
		ClientID:     m.config.GcpClientID,
		ClientSecret: m.config.GcpClientSecret,
		RedirectURL:  m.config.CallbackURL(),
		Scopes: []string{
			"https://www.googleapis.com/auth/youtube",
			"https://www.googleapis.com/auth/userinfo.email",
		},
		Endpoint: google.Endpoint,
	}
}

// TokenSource returns an oauth2.TokenSource that automatically refreshes tokens
func (m *Manager) TokenSource(ctx context.Context) (oauth2.TokenSource, error) {
	oauthCfg := m.createConfig()

	token := &oauth2.Token{
		AccessToken:  m.config.AccessToken,
		RefreshToken: m.config.RefreshToken,
	}

	if !m.config.TokenExpiry.IsZero() {
		token.Expiry = m.config.TokenExpiry
	}

	return oauthCfg.TokenSource(ctx, token), nil
}

// UpdateConfigTokens updates the config with new tokens
func UpdateConfigTokens(cfg *config.Config, token *Token) {
	cfg.AccessToken = token.AccessToken
	cfg.RefreshToken = token.RefreshToken
	if token.Expiry > 0 {
		cfg.TokenExpiry = time.Unix(token.Expiry, 0)
	}
}
