package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	// ConfigDir is the directory where the config file is stored
	ConfigDir = ".config/yaps-cli"
	// ConfigFile is the name of the config file
	ConfigFile = "config.json"
)

var (
	// ErrConfigNotFound is returned when the config file doesn't exist
	ErrConfigNotFound = errors.New("config file not found")
	// ErrConfigInvalid is returned when the config file is invalid
	ErrConfigInvalid = errors.New("config file is invalid")
)

// Config holds the application configuration
type Config struct {
	GcpClientID     string    `json:"gcpClientId"`
	GcpClientSecret string    `json:"gcpClientSecret"`
	Port            int       `json:"port"`
	AccessToken     string    `json:"accessToken"`
	RefreshToken    string    `json:"refreshToken"`
	TokenExpiry     time.Time `json:"tokenExpiry"`
	Encrypted       bool      `json:"encrypted"`
	EncryptedData   []byte    `json:"encryptedData,omitempty"`
	APIKey          string    `json:"apiKey"` // API key for public data operations
}

// New creates a new Config with default values
func New() *Config {
	return &Config{
		Port:      3000,
		Encrypted: false,
	}
}

// CallbackURL returns the full callback URL based on the configured port
func (c *Config) CallbackURL() string {
	return fmt.Sprintf("http://localhost:%d/callback", c.Port)
}

// configPath returns the full path to the config file
func configPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(homeDir, ConfigDir, ConfigFile), nil
}

// Load loads the configuration from the config file
func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrConfigNotFound
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrConfigInvalid, err)
	}

	return &cfg, nil
}

// Save saves the configuration to the config file
func (c *Config) Save() error {
	path, err := configPath()
	if err != nil {
		return err
	}

	// Ensure config directory exists
	if err := EnsureDir(); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// EnsureDir ensures the config directory exists
func EnsureDir() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	configDir := filepath.Join(homeDir, ConfigDir)
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	return nil
}

// Exists returns true if the config file exists
func Exists() (bool, error) {
	path, err := configPath()
	if err != nil {
		return false, err
	}

	_, err = os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

// IsTokenExpired checks if the access token is expired or will expire soon
func (c *Config) IsTokenExpired() bool {
	if c.TokenExpiry.IsZero() {
		return true
	}
	// Add 5 minute buffer to refresh before actual expiry
	return time.Now().Add(5 * time.Minute).After(c.TokenExpiry)
}

// GetSensitiveData returns a map of sensitive data that should be encrypted
func (c *Config) GetSensitiveData() map[string]string {
	return map[string]string{
		"gcpClientId":     c.GcpClientID,
		"gcpClientSecret": c.GcpClientSecret,
		"accessToken":     c.AccessToken,
		"refreshToken":    c.RefreshToken,
		"apiKey":          c.APIKey,
	}
}

// SetSensitiveData sets the sensitive data from a map
func (c *Config) SetSensitiveData(data map[string]string) {
	c.GcpClientID = data["gcpClientId"]
	c.GcpClientSecret = data["gcpClientSecret"]
	c.AccessToken = data["accessToken"]
	c.RefreshToken = data["refreshToken"]
	c.APIKey = data["apiKey"]
}

// ClearSensitive clears all sensitive data from the config
func (c *Config) ClearSensitive() {
	c.GcpClientID = ""
	c.GcpClientSecret = ""
	c.AccessToken = ""
	c.RefreshToken = ""
	c.APIKey = ""
	c.EncryptedData = nil
}
