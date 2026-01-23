package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/YAPS-cli/yaps-cli/internal/auth"
	"github.com/YAPS-cli/yaps-cli/internal/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Configure YAPS with your GCP credentials",
	Long: `Interactive configuration wizard to set up your Google Cloud Platform OAuth2 credentials.
This will guide you through:
- Entering your GCP Client ID and Secret
- Setting up the OAuth2 callback URL
- Optional password encryption for stored credentials
- Completing the OAuth2 flow to obtain access tokens`,
	RunE: runConfig,
}

func init() {
	GetRootCommand().AddCommand(configCmd)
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

		// Save initial config with credentials
		fmt.Println("\nSaving credentials...")
		if err := cfg.Save(); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}
		fmt.Printf("  Config created: %s/.config/%s/%s\n",
			os.Getenv("HOME"),
			"yaps-cli",
			"config.json",
		)
	}

	// Start OAuth2 flow
	fmt.Println("\nInitiating OAuth2 flow...")

	authMgr := auth.NewManager(cfg)
	ctx := context.Background()

	token, err := authMgr.StartFlow(ctx)
	if err != nil {
		return fmt.Errorf("OAuth2 flow failed: %w", err)
	}

	// Load config again to get the saved state
	cfg, err = config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// If encrypted, decrypt before adding tokens
	if cfg.Encrypted {
		if err := cfg.Decrypt(password); err != nil {
			return fmt.Errorf("failed to decrypt config: %w", err)
		}
	}

	// Update config with tokens
	auth.UpdateConfigTokens(cfg, token)

	// Encrypt if requested (now includes tokens)
	if enableEncryption {
		fmt.Println("\nEncrypting configuration with tokens...")
		if err := cfg.Encrypt(password); err != nil {
			return fmt.Errorf("failed to encrypt config: %w", err)
		}
	}

	// Save config with tokens
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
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

	fmt.Println("\nYou can now use 'yaps sort' to sort your playlists!")

	return nil
}
