package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/YAPS-cli/yaps-cli/internal/auth"
	"github.com/YAPS-cli/yaps-cli/internal/config"
)

var authDecryptPass string

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication",
	Long:  `Manage OAuth2 authentication tokens. View token status or refresh tokens.`,
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show authentication token status",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfigForAuth()
		if err != nil {
			return err
		}

		// Get token info using token manager
		tokenMgr := auth.NewTokenManager(cfg)
		info := tokenMgr.GetTokenInfo()

		fmt.Println("Authentication Status")
		fmt.Println("====================")

		if info.AccessToken == "" {
			fmt.Println("Status: Not authenticated")
			fmt.Println("\nRun 'yaps config' to set up authentication.")
			return nil
		}

		fmt.Println("Status: Authenticated")
		fmt.Printf("Token Type: Bearer\n")
		fmt.Printf("Access Token: %s...%s\n",
			truncate(info.AccessToken, 10),
			truncate(info.AccessToken, -10),
		)

		if !info.Expiry.IsZero() {
			fmt.Printf("Expires: %s\n", info.Expiry.Format(time.RFC3339))

			if info.IsExpired {
				fmt.Println("Status: EXPIRED - refresh needed")
			} else if info.ExpiresIn < time.Hour {
				fmt.Printf("Status: Expiring soon (%.0f minutes)\n", info.ExpiresIn.Minutes())
			} else {
				fmt.Printf("Status: Valid (%.1f hours remaining)\n", info.ExpiresIn.Hours())
			}
		}

		if cfg.RefreshToken != "" {
			fmt.Printf("Refresh Token: %s...%s\n",
				truncate(cfg.RefreshToken, 10),
				truncate(cfg.RefreshToken, -10),
			)
		}

		return nil
	},
}

var authRefreshCmd = &cobra.Command{
	Use:   "refresh",
	Short: "Force refresh the access token",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfigForAuth()
		if err != nil {
			return err
		}

		if cfg.RefreshToken == "" {
			return fmt.Errorf("no refresh token available. Run 'yaps config' to set up authentication")
		}

		fmt.Println("Refreshing access token...")

		tokenMgr := auth.NewTokenManager(cfg)
		ctx := context.Background()

		if err := tokenMgr.ForceRefresh(ctx); err != nil {
			return fmt.Errorf("failed to refresh token: %w", err)
		}

		// Save config
		if err := cfg.Save(); err != nil {
			return fmt.Errorf("failed to save updated config: %w", err)
		}

		fmt.Println("✓ Token refreshed successfully!")
		fmt.Printf("  New expiry: %s\n", cfg.TokenExpiry.Format(time.RFC3339))

		return nil
	},
}

func init() {
	GetRootCommand().AddCommand(authCmd)

	authCmd.AddCommand(authStatusCmd)
	authCmd.AddCommand(authRefreshCmd)

	authRefreshCmd.Flags().StringVar(&authDecryptPass, "password", "", "Config password (if encrypted)")
}

// loadConfigForAuth loads the config, prompting for password if encrypted
func loadConfigForAuth() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w (run 'yaps config' to set up)", err)
	}

	// Decrypt if encrypted
	if cfg.Encrypted {
		var password string
		if authDecryptPass != "" {
			password = authDecryptPass
		} else {
			prompt := &survey.Password{
				Message: "Enter config password:",
			}
			if err := survey.AskOne(prompt, &password); err != nil {
				return nil, fmt.Errorf("password prompt failed: %w", err)
			}
		}

		if err := cfg.Decrypt(password); err != nil {
			return nil, fmt.Errorf("failed to decrypt config: %w", err)
		}
	}

	return cfg, nil
}

// truncate truncates a string to the given length from the start or end
func truncate(s string, length int) string {
	if length == 0 {
		return s
	}
	if length > 0 {
		if len(s) <= length {
			return s
		}
		return s[:length]
	}
	// Negative length means from end
	length = -length
	if len(s) <= length {
		return s
	}
	return s[len(s)-length:]
}
