package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/YAPS-cli/yaps-cli/internal/config"
	"github.com/YAPS-cli/yaps-cli/internal/sort"
	"github.com/YAPS-cli/yaps-cli/internal/youtube"
)

var (
	sortPlaylistID  string
	sortBy          string
	sortAscending   bool
	sortOutput      string
	sortDecryptPass string
)

var sortCmd = &cobra.Command{
	Use:   "sort",
	Short: "Sort a YouTube playlist by various criteria",
	Long: `Sort a YouTube playlist by criteria such as views, date, duration, name, or date added.
The sorted playlist can be saved as a new playlist or update the existing one.`,
	Example: `  yaps sort --playlist-id PLabc123 --sort-by views --desc --output new
  yaps sort --playlist-id PLabc123 --sort-by name --asc --output existing`,
	RunE: runSort,
}

func init() {
	GetRootCommand().AddCommand(sortCmd)

	sortCmd.Flags().StringVarP(&sortPlaylistID, "playlist-id", "p", "", "YouTube playlist ID (required)")
	sortCmd.Flags().StringVarP(&sortBy, "sort-by", "s", "", "Sort by: date, dateAdded, name, views, duration (required)")
	sortCmd.Flags().BoolVar(&sortAscending, "asc", false, "Sort in ascending order")
	sortCmd.Flags().BoolVar(&sortDescending, "desc", true, "Sort in descending order (default)")
	sortCmd.Flags().StringVarP(&sortOutput, "output", "o", "new", "Output mode: 'new' (create new playlist) or 'existing' (update current)")

	sortCmd.MarkFlagRequired("playlist-id")
	sortCmd.MarkFlagRequired("sort-by")

	// Register flag validation
	sortCmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		if sortAscending && sortDescending {
			return fmt.Errorf("cannot specify both --asc and --desc")
		}
		// Set default to descending
		if !sortAscending && !sortDescending {
			sortDescending = true
		}
		return nil
	}
}

func runSort(cmd *cobra.Command, args []string) error {
	// Load config
	cfg, err := loadConfigWithPassword()
	if err != nil {
		return err
	}

	// Parse sort criterion
	criterion, err := sort.ParseSortCriterion(sortBy)
	if err != nil {
		return err
	}

	// Parse output mode
	var outputMode youtube.OutputMode
	switch strings.ToLower(sortOutput) {
	case "existing":
		outputMode = youtube.OutputExisting
	case "new":
		outputMode = youtube.OutputNew
	default:
		return fmt.Errorf("invalid output mode: %s (use 'new' or 'existing')", sortOutput)
	}

	// Determine sort direction (default is descending, so asc=false means descending)
	ascending := sortAscending

	fmt.Printf("Sorting playlist %s by %s (%s)...\n",
		sortPlaylistID,
		sort.GetSortLabel(criterion),
		sort.GetSortDirection(ascending),
	)

	// Create YouTube client
	ctx := context.Background()
	client, err := youtube.New(ctx, cfg)
	if err != nil {
		return fmt.Errorf("failed to create YouTube client: %w", err)
	}

	// Fetch playlist items
	fmt.Println("Fetching playlist items...")
	playlistItems, err := client.FetchPlaylistItems(ctx, sortPlaylistID)
	if err != nil {
		return fmt.Errorf("failed to fetch playlist items: %w", err)
	}
	fmt.Printf("Found %d videos in playlist\n", len(playlistItems))

	// Extract video IDs
	videoIDs := make([]string, len(playlistItems))
	for i, item := range playlistItems {
		videoIDs[i] = item.VideoID
	}

	// Fetch video details
	fmt.Println("Fetching video details...")
	videoDetails, err := client.FetchVideoDetails(ctx, videoIDs)
	if err != nil {
		return fmt.Errorf("failed to fetch video details: %w", err)
	}

	// Create video slice with position info
	videos := make([]*youtube.Video, 0, len(playlistItems))
	for _, item := range playlistItems {
		if video, ok := videoDetails[item.VideoID]; ok {
			video.Position = item.Position
			videos = append(videos, video)
		}
	}

	// Sort videos
	fmt.Println("Sorting videos...")
	opts := sort.SortOptions{
		Criterion: criterion,
		Ascending: ascending,
	}
	sortedVideos := sort.Sort(videos, opts)

	// Update or create playlist
	fmt.Printf("Applying sort (mode: %s)...\n", outputMode)
	newPlaylistID, err := client.UpdatePlaylistWithSortedVideos(ctx, sortPlaylistID, sortedVideos, outputMode)
	if err != nil {
		return fmt.Errorf("failed to update playlist: %w", err)
	}

	// Show results
	fmt.Println("\n✓ Sort completed successfully!")
	if outputMode == youtube.OutputNew {
		fmt.Printf("  New playlist ID: %s\n", newPlaylistID)
		fmt.Printf("  View at: https://www.youtube.com/playlist?list=%s\n", newPlaylistID)
	} else {
		fmt.Printf("  Playlist updated: %s\n", sortPlaylistID)
		fmt.Printf("  View at: https://www.youtube.com/playlist?list=%s\n", sortPlaylistID)
	}

	// Show some stats
	if len(sortedVideos) > 0 {
		fmt.Println("\nSorted videos preview:")
		count := 5
		if len(sortedVideos) < count {
			count = len(sortedVideos)
		}
		for i := 0; i < count; i++ {
			v := sortedVideos[i]
			fmt.Printf("  %d. %s\n", i+1, v.Title)
		}
		if len(sortedVideos) > count {
			fmt.Printf("  ... and %d more\n", len(sortedVideos)-count)
		}
	}

	return nil
}

// loadConfigWithPassword loads the config, prompting for password if encrypted
func loadConfigWithPassword() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w (run 'yaps config' to set up)", err)
	}

	// Decrypt if encrypted
	if cfg.Encrypted {
		var password string
		if sortDecryptPass != "" {
			password = sortDecryptPass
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

// sortDescending is a helper variable for the flag
var sortDescending bool
