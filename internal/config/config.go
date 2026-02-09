package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"yaps-cli/pkg/classifier"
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
	GcpClientID     string            `json:"gcpClientId"`
	GcpClientSecret string            `json:"gcpClientSecret"`
	Port            int               `json:"port"`
	AccessToken     string            `json:"accessToken"`
	RefreshToken    string            `json:"refreshToken"`
	TokenExpiry     time.Time         `json:"tokenExpiry"`
	Encrypted       bool              `json:"encrypted"`
	EncryptedData   []byte            `json:"encryptedData,omitempty"`
	APIKey          string            `json:"apiKey"` // API key for public data operations
	Classifier      *ClassifierConfig `json:"classifier,omitempty"`
}

// ClassifierConfig holds configuration for the text classifier
type ClassifierConfig struct {
	APIURL   string `json:"api_url" yaml:"api_url"`
	APIToken string `json:"api_token" yaml:"api_token"`
	Timeout  int    `json:"timeout" yaml:"timeout"` // in seconds
	Enabled  bool   `json:"enabled" yaml:"enabled"`
}

// loadFromEnvFile loads classifier configuration from .env file
func (cc *ClassifierConfig) loadFromEnvFile() error {
	// Create temporary classifier config to use LoadFromEnvFile
	tempCfg := classifier.Config{
		APIURL:   cc.APIURL,
		APIToken: cc.APIToken,
		Timeout:  cc.Timeout,
		Enabled:  cc.Enabled,
	}

	if err := tempCfg.LoadFromEnvFile(); err != nil {
		return err
	}

	// Update the config with values from .env
	cc.APIURL = tempCfg.APIURL
	cc.APIToken = tempCfg.APIToken
	cc.Timeout = tempCfg.Timeout
	cc.Enabled = tempCfg.Enabled

	return nil
}

// LoadFromEnv loads from existing environment variables (for backward compatibility)
func (cc *ClassifierConfig) LoadFromEnv() {
	if url := os.Getenv("PHISHNET_API_URL"); url != "" {
		cc.APIURL = url
	}
	if token := os.Getenv("PHISHNET_API_TOKEN"); token != "" {
		cc.APIToken = token
	}
	if timeout := os.Getenv("PHISHNET_TIMEOUT"); timeout != "" {
		if t, err := strconv.Atoi(timeout); err == nil {
			cc.Timeout = t
		}
	}
	if enabled := os.Getenv("PHISHNET_ENABLED"); enabled != "" {
		cc.Enabled = enabled == "true" || enabled == "1"
	}
}

// New creates a new Config with default values
func New() *Config {
	cfg := &Config{
		Port:      3000,
		Encrypted: false,
	}

	// Initialize classifier config
	cfg.Classifier = &ClassifierConfig{
		APIURL:   "http://localhost:8080",
		APIToken: "sk-partner-abc123xyz",
		Timeout:  30,
		Enabled:  false,
	}

	// Try to load classifier config from .env file
	if err := cfg.Classifier.loadFromEnvFile(); err != nil {
		// Log but don't fail - environment loading is optional
		fmt.Printf("Warning: failed to load classifier from .env: %v\n", err)
	}

	return cfg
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
	data := map[string]string{
		"gcpClientId":     c.GcpClientID,
		"gcpClientSecret": c.GcpClientSecret,
		"accessToken":     c.AccessToken,
		"refreshToken":    c.RefreshToken,
		"apiKey":          c.APIKey,
	}
	if c.Classifier != nil && c.Classifier.Enabled {
		data["classifier_api_token"] = c.Classifier.APIToken
	}
	return data
}

// SetSensitiveData sets the sensitive data from a map
func (c *Config) SetSensitiveData(data map[string]string) {
	c.GcpClientID = data["gcpClientId"]
	c.GcpClientSecret = data["gcpClientSecret"]
	c.AccessToken = data["accessToken"]
	c.RefreshToken = data["refreshToken"]
	c.APIKey = data["apiKey"]
	if c.Classifier != nil {
		c.Classifier.APIToken = data["classifier_api_token"]
	}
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
