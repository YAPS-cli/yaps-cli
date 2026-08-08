package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"yaps-cli/internal/auth"
	"yaps-cli/internal/config"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
)

var (
	configSetKey   string
	configSetValue string
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Configure YAPS with your GCP credentials",
	Long: `Interactive configuration wizard to set up your Google Cloud Platform OAuth2 credentials.
This will guide you through:
- Entering your GCP Client ID and Secret
- Setting up the OAuth2 callback URL
- Optional password encryption for stored credentials
- Completing the OAuth2 flow to obtain access tokens
- Configuring video classifier settings

To set individual values, use: yaps config set <key> <value>
  Available keys: api-key, classifier-api-url, classifier-api-token, classifier-enabled`,
	RunE: runConfig,
}

func init() {
	GetRootCommand().AddCommand(configCmd)

	// Add 'set' subcommand
	configSetCmd := &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set a configuration value",
		Long:  "Set individual configuration values without running the full config wizard.",
		Args:  cobra.ExactArgs(2),
		RunE:  runConfigSet,
	}
	GetRootCommand().AddCommand(configSetCmd)
}

func runConfig(cmd *cobra.Command, args []string) error {
	// Check if config already exists
	exists, err := config.Exists()
	if err != nil {
		return fmt.Errorf("failed to check config existence: %w", err)
	}

	var (
		cfg              *config.Config
		password         string
		enableEncryption bool
	)

	if exists {
		overwrite := false
		prompt := &survey.Confirm{
			Message: "Config file already exists. Overwrite?",
			Default: false,
		}
		if err := survey.AskOne(prompt, &overwrite); err != nil {
			return err
		}

		if !overwrite {
			// Load existing config and continue with OAuth flow
			fmt.Println("Loading existing configuration...")
			cfg, err = config.Load()
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			// If encrypted, prompt for password
			if cfg.Encrypted {
				passwordPrompt := &survey.Password{
					Message: "Enter password to decrypt config:",
				}
				if err := survey.AskOne(passwordPrompt, &password, survey.WithValidator(survey.Required)); err != nil {
					return err
				}
				if err := cfg.Decrypt(password); err != nil {
					return fmt.Errorf("failed to decrypt config: %w", err)
				}
			}
			enableEncryption = cfg.Encrypted

			// Check if existing tokens are valid
			needsReauth := false
			if cfg.AccessToken != "" {
				fmt.Println("\nValidating existing tokens...")
				tokenMgr := auth.NewTokenManager(cfg)
				ctx := context.Background()

				if err := tokenMgr.ValidateTokens(ctx); err != nil {
					fmt.Printf("  Token validation failed: %v\n", err)
					fmt.Println("  Will proceed with OAuth2 flow...")
					needsReauth = true
				} else {
					fmt.Println("  Tokens are valid!")

					// Ask if user wants to reconfigure anyway
					reconfigure := false
					prompt := &survey.Confirm{
						Message: "Existing tokens are valid. Reconfigure anyway?",
						Default: false,
					}
					if err := survey.AskOne(prompt, &reconfigure); err != nil {
						return err
					}

					if !reconfigure {
						fmt.Println("\n✓ Configuration is already valid. No changes made.")
						return nil
					}
					needsReauth = true
				}
			} else {
				needsReauth = true
			}

			// Re-authenticate using existing GCP credentials
			if needsReauth {
				fmt.Println("\nRe-authenticating with existing GCP credentials...")
				fmt.Printf("  Client ID: %s...%s\n", cfg.GcpClientID[:8], cfg.GcpClientID[len(cfg.GcpClientID)-4:])

				authMgr := auth.NewManager(cfg)
				ctx := context.Background()

				token, err := authMgr.StartFlow(ctx)
				if err != nil {
					return fmt.Errorf("OAuth2 flow failed: %w", err)
				}

				// Update config with new tokens
				auth.UpdateConfigTokens(cfg, token)

				// Re-encrypt if needed
				if enableEncryption && password != "" {
					if err := cfg.Encrypt(password); err != nil {
						return fmt.Errorf("failed to encrypt config: %w", err)
					}
				}

				// Save config
				if err := cfg.Save(); err != nil {
					return fmt.Errorf("failed to save config: %w", err)
				}

				fmt.Println("\n✓ Configuration saved successfully!")
				fmt.Printf("  Config location: %s/.config/%s/%s\n",
					os.Getenv("HOME"),
					"yaps-cli",
					"config.json",
				)
				if cfg.APIKey != "" {
					fmt.Println("  API Key: Configured")
				}
				fmt.Println("\nYou can now use 'yaps sort' to sort your playlists!")
				return nil
			}
		} else {
			// Create new config
			cfg = config.New()
		}
	} else {
		// Create new config
		cfg = config.New()
	}

	// For new configs, ask for GCP credentials
	if cfg.GcpClientID == "" {
		// Ask for GCP credentials
		var qs []*survey.Question

		qs = append(qs, []*survey.Question{
			{
				Name: "clientId",
				Prompt: &survey.Input{
					Message: "GCP Client ID:",
					Help:    "Enter your Google Cloud Platform OAuth2 Client ID from https://console.cloud.google.com/apis/credentials",
				},
				Validate: survey.Required,
			},
			{
				Name: "clientSecret",
				Prompt: &survey.Password{
					Message: "GCP Client Secret:",
					Help:    "Enter your Google Cloud Platform OAuth2 Client Secret",
				},
				Validate: survey.Required,
			},
			{
				Name: "port",
				Prompt: &survey.Input{
					Message: "Callback port:",
					Default: "3000",
					Help:    "The local port for OAuth2 callback (ensure this matches your GCP OAuth2 client settings)",
				},
				Validate: survey.Required,
			},
		}...)

		answers := struct {
			ClientID     string
			ClientSecret string
			Port         string
		}{}

		if err := survey.Ask(qs, &answers); err != nil {
			return fmt.Errorf("survey failed: %w", err)
		}

		cfg.GcpClientID = strings.TrimSpace(answers.ClientID)
		cfg.GcpClientSecret = strings.TrimSpace(answers.ClientSecret)

		// Parse port
		port := 3000
		if answers.Port != "" {
			_, err := fmt.Sscanf(answers.Port, "%d", &port)
			if err != nil || port < 1024 || port > 65535 {
				return fmt.Errorf("invalid port number: must be between 1024 and 65535")
			}
		}
		cfg.Port = port

		// Ask about password encryption
		prompt := &survey.Confirm{
			Message: "Enable password encryption for stored credentials?",
			Default: false,
			Help:    "If enabled, all sensitive data will be encrypted with a password of your choice",
		}
		if err := survey.AskOne(prompt, &enableEncryption); err != nil {
			return err
		}

		if enableEncryption {
			passwordPrompt := []*survey.Question{
				{
					Name: "password",
					Prompt: &survey.Password{
						Message: "Enter password:",
					},
					Validate: survey.Required,
				},
				{
					Name: "confirmPassword",
					Prompt: &survey.Password{
						Message: "Confirm password:",
					},
					Validate: survey.Required,
				},
			}

			passwordAnswers := struct {
				Password        string
				ConfirmPassword string
			}{}

			if err := survey.Ask(passwordPrompt, &passwordAnswers); err != nil {
				return err
			}

			if passwordAnswers.Password != passwordAnswers.ConfirmPassword {
				return fmt.Errorf("passwords do not match")
			}

			password = passwordAnswers.Password
		}

		// Mark config as encrypted if password was provided
		cfg.Encrypted = enableEncryption

		// Ask for API key (optional)
		fmt.Println("\n" + strings.Repeat("-", 60))
		fmt.Println("API Key Setup (Optional)")
		fmt.Println(strings.Repeat("-", 60))
		fmt.Println("An API key is optional but recommended for fetching public data.")
		fmt.Println("It reduces quota usage and is faster than OAuth2 for read operations.")
		fmt.Println("You can add it later with: yaps config set api-key YOUR_KEY")
		fmt.Println()

		addAPIKey := false
		apiKeyPrompt := &survey.Confirm{
			Message: "Add an API key now?",
			Default: false,
		}
		if err := survey.AskOne(apiKeyPrompt, &addAPIKey); err != nil {
			return err
		}

		if addAPIKey {
			var apiKey string
			apiKeyQuestion := &survey.Input{
				Message: "API Key:",
				Help:    "Enter your YouTube Data API v3 key from https://console.cloud.google.com/apis/credentials",
			}
			if err := survey.AskOne(apiKeyQuestion, &apiKey, survey.WithValidator(survey.Required)); err != nil {
				return err
			}
			cfg.APIKey = strings.TrimSpace(apiKey)
			fmt.Println("  API key saved")
		} else {
			fmt.Println("  Skipping API key (you can add it later)")
		}

		// Start OAuth2 flow (uses in-memory config before encryption)
		fmt.Println("\nInitiating OAuth2 flow...")

		authMgr := auth.NewManager(cfg)
		ctx := context.Background()

		token, err := authMgr.StartFlow(ctx)
		if err != nil {
			return fmt.Errorf("OAuth2 flow failed: %w", err)
		}

		// Update config with tokens
		auth.UpdateConfigTokens(cfg, token)

		// Encrypt and save config (now includes credentials, API key, and tokens)
		if enableEncryption {
			fmt.Println("\nEncrypting configuration...")
			if err := cfg.Encrypt(password); err != nil {
				return fmt.Errorf("failed to encrypt config: %w", err)
			}
		}

		// Save config
		fmt.Println("Saving configuration...")
		if err := cfg.Save(); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}
		fmt.Printf("  Config created: %s/.config/%s/%s\n",
			os.Getenv("HOME"),
			"yaps-cli",
			"config.json",
		)
	}

	fmt.Println("\n✓ Configuration saved successfully!")
	fmt.Printf("  Config location: %s/.config/%s/%s\n",
		os.Getenv("HOME"),
		"yaps-cli",
		"config.json",
	)

	if enableEncryption {
		fmt.Println("  Note: You will be prompted for your password on each run.")
	}

	// Show API key status
	if cfg.APIKey != "" {
		fmt.Println("  API Key: Configured")
	} else {
		fmt.Println("  API Key: Not configured (add with: yaps config set api-key YOUR_KEY)")
	}

	fmt.Println("\nYou can now use 'yaps sort' to sort your playlists!")

	return nil
}

// runConfigSet sets a single configuration value
func runConfigSet(cmd *cobra.Command, args []string) error {
	key := args[0]
	value := args[1]

	// Load existing config
	cfg, err := config.Load()
	if err != nil {
		if err == config.ErrConfigNotFound {
			// Create new config if it doesn't exist
			cfg = config.New()
		} else {
			return fmt.Errorf("failed to load config: %w", err)
		}
	}

	// If encrypted, prompt for password
	var password string
	if cfg.Encrypted {
		passwordPrompt := &survey.Password{
			Message: "Enter password to decrypt config:",
		}
		if err := survey.AskOne(passwordPrompt, &password, survey.WithValidator(survey.Required)); err != nil {
			return err
		}
		if err := cfg.Decrypt(password); err != nil {
			return fmt.Errorf("failed to decrypt config: %w", err)
		}
	}

	// Initialize classifier config if nil
	if cfg.Classifier == nil {
		cfg.Classifier = &config.ClassifierConfig{}
	}

	// Set the value based on key
	switch strings.ToLower(key) {
	case "api-key", "apikey", "api_key":
		cfg.APIKey = strings.TrimSpace(value)
		fmt.Printf("Setting API key...\n")
	case "classifier-api-url", "classifier_api_url", "classifier-apiurl":
		cfg.Classifier.APIURL = strings.TrimSpace(value)
		fmt.Printf("Setting classifier API URL: %s\n", cfg.Classifier.APIURL)
	case "classifier-api-token", "classifier_api_token", "classifier-apitoken":
		cfg.Classifier.APIToken = strings.TrimSpace(value)
		fmt.Printf("Setting classifier API token...\n")
	case "classifier-enabled", "classifier_enabled":
		enabled, err := parseBool(value)
		if err != nil {
			return fmt.Errorf("invalid value for classifier-enabled: %v (must be true/false)", value)
		}
		cfg.Classifier.Enabled = enabled
		fmt.Printf("Setting classifier enabled: %v\n", cfg.Classifier.Enabled)
	default:
		return fmt.Errorf("unknown config key: %s\nAvailable keys: api-key, classifier-api-url, classifier-api-token, classifier-enabled", key)
	}

	// Re-encrypt if needed
	if cfg.Encrypted {
		if err := cfg.Encrypt(password); err != nil {
			return fmt.Errorf("failed to encrypt config: %w", err)
		}
	}

	// Save config
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Println("✓ Configuration updated successfully!")
	fmt.Printf("  Config location: %s/.config/%s/%s\n",
		os.Getenv("HOME"),
		"yaps-cli",
		"config.json",
	)

	return nil
}

// parseBool parses a string to boolean
func parseBool(s string) (bool, error) {
	switch strings.ToLower(s) {
	case "true", "1", "yes", "on":
		return true, nil
	case "false", "0", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("invalid boolean value: %s", s)
	}
}
