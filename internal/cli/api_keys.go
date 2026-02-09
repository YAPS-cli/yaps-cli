package cli

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"yaps-cli/internal/models"
	"yaps-cli/internal/repo"

	"github.com/spf13/cobra"
)

var apiKeyCmd = &cobra.Command{
	Use:   "api-keys",
	Short: "Manage API keys for non-authenticated requests",
	Long: `Manage API keys used for non-authenticated YouTube API requests.
These keys are used for fetching video details and public playlists without OAuth2 authentication.`,
}

var addAPIKeyCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new API key",
	Run:   runAddAPIKey,
}

var listAPIKeysCmd = &cobra.Command{
	Use:   "list",
	Short: "List all API keys",
	Run:   runListAPIKeys,
}

var removeAPIKeyCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove an API key",
	Run:   runRemoveAPIKey,
}

func init() {
	GetRootCommand().AddCommand(apiKeyCmd)
	apiKeyCmd.AddCommand(addAPIKeyCmd)
	apiKeyCmd.AddCommand(listAPIKeysCmd)
	apiKeyCmd.AddCommand(removeAPIKeyCmd)

	// Add flags for add command
	addAPIKeyCmd.Flags().IntP("quota", "q", 10000, "Quota limit for the API key (default: 10000)")
}

func runAddAPIKey(cmd *cobra.Command, args []string) {
	quota, _ := cmd.Flags().GetInt("quota")

	var apiKey string

	if len(args) > 0 {
		apiKey = args[0]
	} else {
		fmt.Print("Enter API key: ")
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		apiKey = strings.TrimSpace(input)
	}

	if apiKey == "" {
		fmt.Println("API key cannot be empty")
		return
	}

	// Initialize database
	db, err := repo.DefaultSQLite()
	if err != nil {
		fmt.Printf("Failed to open sync database: %v\n", err)
		return
	}
	keyRepo := repo.NewBaseRepo[models.APIKey](db)
	defer keyRepo.CloseDB()

	// Add API key
	newAPIKey := &models.APIKey{
		KeyValue:   apiKey,
		QuotaLimit: quota,
	}
	if err := keyRepo.GetDB().Create(newAPIKey).Error; err != nil {
		fmt.Printf("Failed to add API key: %v\n", err)
		return
	}

	fmt.Printf("✅ API key added successfully with quota limit: %d\n", quota)

	// Show updated list
	keys, err := keyRepo.FindAll()
	if err != nil {
		fmt.Printf("Failed to get API keys: %v\n", err)
		return
	}

	fmt.Printf("\nTotal API keys: %d\n", len(keys))
}

func runListAPIKeys(cmd *cobra.Command, args []string) {
	db, err := repo.DefaultSQLite()
	if err != nil {
		fmt.Printf("Failed to open sync database: %v\n", err)
		return
	}

	repo := repo.NewBaseRepo[models.APIKey](db)

	// Get all API keys
	keys, err := repo.FindAll()
	if err != nil {
		fmt.Printf("Failed to get API keys: %v\n", err)
		return
	}
	defer repo.CloseDB()

	if len(keys) == 0 {
		fmt.Println("No API keys found.")
		return
	}

	fmt.Println("\nAPI Keys:")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("%-10s %-20s %-10s %-10s %-15s %-20s\n", "ID", "Key", "Used", "Limit", "Remaining", "Last Used")
	fmt.Println(strings.Repeat("-", 80))

	for _, key := range keys {
		remaining := key.QuotaLimit - key.QuotaUsed
		lastUsed := "Never"
		if key.LastUsed != nil {
			lastUsed = key.LastUsed.Format("2006-01-02 15:04")
		}

		keyPreview := key.KeyValue
		if len(key.KeyValue) > 17 {
			keyPreview = key.KeyValue[:14] + "..."
		}

		fmt.Printf("%-10d %-20s %-10d %-10d %-15d %-20s\n",
			key.ID,
			keyPreview,
			key.QuotaUsed,
			key.QuotaLimit,
			remaining,
			lastUsed)
	}

	fmt.Println(strings.Repeat("-", 80))

	// Calculate total quota
	totalQuota := 0
	totalUsed := 0
	for _, key := range keys {
		totalQuota += key.QuotaLimit
		totalUsed += key.QuotaUsed
	}

	fmt.Printf("Total Quota: %d, Used: %d, Available: %d\n", totalQuota, totalUsed, totalQuota-totalUsed)
}

func runRemoveAPIKey(cmd *cobra.Command, args []string) {
	if len(args) == 0 {
		fmt.Println("Please specify API key ID to remove")
		return
	}

	keyID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		fmt.Printf("Invalid API key ID: %v\n", err)
		return
	}

	// For now, we'll just show confirmation
	// In a real implementation, you'd add a RemoveAPIKey method to the database
	fmt.Printf("Are you sure you want to remove API key with ID %d? (y/N): ", keyID)

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if strings.ToLower(input) == "y" || strings.ToLower(input) == "yes" {
		fmt.Printf("API key %d removed (implementation pending)\n", keyID)
	} else {
		fmt.Println("Removal cancelled")
	}
}
