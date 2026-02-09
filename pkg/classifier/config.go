package classifier

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds configuration for the classifier
type Config struct {
	APIURL    string `json:"api_url" yaml:"api_url"`
	APIToken  string `json:"api_token" yaml:"api_token"`
	Timeout   int    `json:"timeout" yaml:"timeout"` // in seconds
	Enabled   bool   `json:"enabled" yaml:"enabled"`
}

// DefaultConfig returns default configuration values
func DefaultConfig() Config {
	return Config{
		APIURL:    "http://localhost:8080",
		APIToken:  "sk-partner-abc123xyz", // Default token from PhishNet instructions
		Timeout:   30,
		Enabled:   false, // Disabled by default
	}
}

// LoadFromEnv loads configuration from environment variables
func (c *Config) LoadFromEnv() {
	if url := os.Getenv("PHISHNET_API_URL"); url != "" {
		c.APIURL = url
	}

	if token := os.Getenv("PHISHNET_API_TOKEN"); token != "" {
		c.APIToken = token
	}

	if timeout := os.Getenv("PHISHNET_TIMEOUT"); timeout != "" {
		if t, err := strconv.Atoi(timeout); err == nil {
			c.Timeout = t
		}
	}

	if enabled := os.Getenv("PHISHNET_ENABLED"); enabled != "" {
		c.Enabled = enabled == "true" || enabled == "1"
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Enabled {
		if c.APIURL == "" {
			return fmt.Errorf("API URL is required when classifier is enabled")
		}
		if c.APIToken == "" {
			return fmt.Errorf("API token is required when classifier is enabled")
		}
		if c.Timeout <= 0 {
			return fmt.Errorf("timeout must be positive")
		}
	}
	return nil
}

// LoadFromEnvFile loads configuration from .env file at workspace root
func (c *Config) LoadFromEnvFile() error {
	bpkg, err := getWorkspaceRoot()
	if err != nil {
		return fmt.Errorf("failed to find workspace root: %w", err)
	}

	envPath := filepath.Join(bpkg, ".env")
	return c.LoadFromFile(envPath)
}

// LoadFromFile loads configuration from a specific .env file
func (c *Config) LoadFromFile(envPath string) error {
	data, err := os.ReadFile(envPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // .env file is optional
		}
		return fmt.Errorf("failed to read .env file: %w", err)
	}

	envVars := parseEnvFile(string(data))
	for key, value := range envVars {
		os.Setenv(key, value)
	}

	c.LoadFromEnv()
	return nil
}

// parseEnvFile parses a .env file format into a map of environment variables
func parseEnvFile(content string) map[string]string {
	vars := make(map[string]string)
	lines := strings.Split(content, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			// Remove quotes if present
			if strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`) {
				value = value[1 : len(value)-1]
			} else if strings.HasPrefix(value, `'`) && strings.HasSuffix(value, `'`) {
				value = value[1 : len(value)-1]
			}
			vars[key] = value
		}
	}

	return vars
}

// getWorkspaceRoot finds the workspace root directory by looking for go.mod
func getWorkspaceRoot() (string, error) {
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found")
		}
		dir = parent
	}
}

// NewClassifierFromConfig creates a new classifier from configuration
func NewClassifierFromConfig(config Config) (*GenericClassifier, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	return NewGenericClassifier(config.APIURL, config.APIToken), nil
}