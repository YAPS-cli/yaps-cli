package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	stdsort "sort"

	"github.com/AlecAivazis/survey/v2"
	"github.com/YAPS-cli/yaps-cli/internal/config"
	"github.com/YAPS-cli/yaps-cli/internal/sort"
	"github.com/YAPS-cli/yaps-cli/internal/youtube"
	"github.com/spf13/cobra"
)

var (
	sortPlaylistID   string
	sortBy           string
	sortAscending    bool
	sortDescending   bool
	sortDecryptPass  string
	sortFilterBy     string
	sortFilterValue  string
	sortFilterExclude bool
)

var sortCmd = &cobra.Command{
	Use:   "sort",
	Short: "Sort a YouTube playlist by various criteria",
	Long: `Sort a YouTube playlist by criteria such as views, date, duration, name, channel, or language.
Creates a new playlist with the sorted videos (original playlist remains unchanged).

When run without flags, an interactive mode guides you through:
- Selecting a playlist from your account
- Choosing sort criteria
- Optionally filtering by channel or language`,
	Example: `  # Interactive mode
  yaps sort

  # Direct mode with flags
  yaps sort --playlist-id PLabc123 --sort-by views --desc --output new
  yaps sort -p PLabc123 -s channel --asc -o new

  # Filter by channel or language
  yaps sort -p PLabc123 -s date --filter-by channel --filter-value "ChannelName"
  yaps sort -p PLabc123 -s views --filter-by language --filter-value "en"`,
	RunE: runSort,
}

func init() {
	GetRootCommand().AddCommand(sortCmd)

	sortCmd.Flags().StringVarP(&sortPlaylistID, "playlist-id", "p", "", "YouTube playlist ID (interactive if not provided)")
	sortCmd.Flags().StringVarP(&sortBy, "sort-by", "s", "", "Sort by: date, dateAdded, name, views, duration, channel, language")
	sortCmd.Flags().BoolVar(&sortAscending, "asc", false, "Sort in ascending order")
	sortCmd.Flags().BoolVar(&sortDescending, "desc", false, "Sort in descending order")
	sortCmd.Flags().StringVar(&sortFilterBy, "filter-by", "", "Filter by: channel, language")
	sortCmd.Flags().StringVar(&sortFilterValue, "filter-value", "", "Value to filter by")
	sortCmd.Flags().BoolVar(&sortFilterExclude, "filter-exclude", false, "Exclude matching videos instead of including")
}

func runSort(cmd *cobra.Command, args []string) error {
	// Load config
	cfg, err := loadConfigWithPassword()
	if err != nil {
		return err
	}

	ctx := context.Background()

	// Create YouTube clients
	// We use two separate clients:
	// 1. OAuth client - for user operations (fetch user's playlists, create playlist, add videos)
	// 2. API key client - for public data (fetch video details, public playlist items)
	// This separation optimizes quota usage and speed.

	// OAuth client for user operations (manage playlists)
	fmt.Println("Connecting to YouTube (OAuth)...")
	oauthClient, err := youtube.NewOAuth(ctx, cfg)
	if err != nil {
		return fmt.Errorf("failed to create OAuth client: %w", err)
	}

	// API key client for public data operations (fetch video details)
	var apiKeyClient *youtube.Client
	if cfg.APIKey != "" {
		apiKeyClient, err = youtube.NewAPIKey(ctx, cfg)
		if err != nil {
			return fmt.Errorf("failed to create API key client: %w", err)
		}
		fmt.Println("Using API key for public data requests")
	} else {
		fmt.Println("Note: No API key configured. Using OAuth for all requests (slower, uses more quota).")
		fmt.Println("      Add an API key with: yaps config set api-key YOUR_KEY")
	}

	// Use API key client if available, otherwise fall back to OAuth
	client := oauthClient
	if apiKeyClient != nil {
		client = apiKeyClient
	}

	// Interactive playlist selection if not provided
	playlistID := sortPlaylistID
	var playlistTitle string
	if playlistID == "" {
		// selectPlaylist needs OAuth (user's playlists)
		selectedPlaylist, err := selectPlaylist(ctx, oauthClient)
		if err != nil {
			return err
		}
		playlistID = selectedPlaylist.ID
		playlistTitle = selectedPlaylist.Title
		fmt.Printf("\nSelected: %s (%d videos)\n", playlistTitle, selectedPlaylist.VideoCount)
	} else {
		// Extract playlist ID from URL if necessary
		playlistID = extractPlaylistID(playlistID)

		// Try to fetch and show playlist info (may fail for system playlists like Watch Later)
		// Use appropriate client based on whether playlist is user's or public
		playlistInfo, err := client.GetPlaylistInfo(ctx, playlistID)
		if err != nil {
			// System playlists (WL, LL, etc.) don't return metadata via Playlists.List
			// Show friendly name for known system playlists
			playlistTitle = getSystemPlaylistName(playlistID)
			fmt.Printf("\nPlaylist: %s\n", playlistTitle)
		} else {
			playlistTitle = playlistInfo.Snippet.Title
			fmt.Printf("\nPlaylist: %s (%d videos)\n", playlistTitle, playlistInfo.ContentDetails.ItemCount)
		}
	}

	// Fetch playlist items and video details early to show statistics
	fmt.Println("\nFetching playlist items...")
	playlistItems, err := client.FetchPlaylistItems(ctx, playlistID)
	if err != nil {
		return fmt.Errorf("failed to fetch playlist items: %w", err)
	}

	if len(playlistItems) == 0 {
		// Check if this is a known system playlist with API limitations
		switch playlistID {
		case "WL", "LL", "HL":
			return fmt.Errorf("the %s playlist is not accessible through the YouTube Data API\n\n"+
				"This is a known limitation of YouTube's API for system playlists.\n"+
				"Please use a regular playlist instead.", getSystemPlaylistName(playlistID))
		default:
			return fmt.Errorf("playlist is empty")
		}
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

	// Show playlist statistics BEFORE asking for sort/filter options
	showPlaylistStats(videos)

	// Interactive sort criterion selection if not provided
	var criterion sort.SortCriterion
	if sortBy == "" {
		criterion, err = selectSortCriterion()
		if err != nil {
			return err
		}
	} else {
		criterion, err = sort.ParseSortCriterion(sortBy)
		if err != nil {
			return err
		}
	}

	// Interactive sort direction if not provided
	ascending := sortAscending
	if !sortAscending && !sortDescending {
		ascending, err = selectSortDirection()
		if err != nil {
			return err
		}
	}

	// Handle filtering
	var filterOpts *sort.FilterOptions
	if sortFilterBy != "" && sortFilterValue != "" {
		filterOpts = &sort.FilterOptions{
			Value:   sortFilterValue,
			Exclude: sortFilterExclude,
		}
		switch sortFilterBy {
		case "channel":
			filterOpts.Criterion = sort.FilterByChannel
		case "language":
			filterOpts.Criterion = sort.FilterByLanguage
		default:
			return fmt.Errorf("invalid filter criterion: %s (use 'channel' or 'language')", sortFilterBy)
		}
	} else if sortFilterBy == "" && sortFilterValue == "" {
		// Interactive filter selection
		filterOpts, err = selectFilter(videos)
		if err != nil {
			return err
		}
	}

	// Apply filter if provided
	if filterOpts != nil {
		videos = sort.Filter(videos, *filterOpts)
		fmt.Printf("Filtered to %d videos\n", len(videos))
		if len(videos) == 0 {
			return fmt.Errorf("no videos match the filter criteria")
		}
	}

	// Sort videos
	fmt.Printf("\nSorting by %s (%s)...\n", sort.GetSortLabel(criterion), sort.GetSortDirection(ascending))
	opts := sort.SortOptions{
		Criterion: criterion,
		Ascending: ascending,
	}
	sortedVideos := sort.Sort(videos, opts)

	// Generate sort criterion label for playlist naming
	sortCriterionLabel := sort.GetSortLabel(criterion)
	if ascending {
		sortCriterionLabel += " (Ascending)"
	}

	// Show quota warning before creating playlist
	fmt.Printf("\n⚠️  Quota Information:\n")
	fmt.Printf("  Videos to add: %d\n", len(sortedVideos))
	fmt.Printf("  Quota cost: ~%d units (~%d%% of daily quota)\n", len(sortedVideos)*50, (len(sortedVideos)*50)/100)
	if len(sortedVideos) > 150 {
		fmt.Printf("  ⚠️  Warning: Large playlist! This will use most of your daily quota.\n")
	}
	fmt.Printf("  YouTube API daily quota: 10,000 units\n")
	fmt.Printf("  Video insertion cost: ~50 units per video\n")
	fmt.Printf("  Recommended max per day: ~200 videos\n")

	// Create new playlist (requires OAuth)
	fmt.Printf("\nCreating new sorted playlist: '%s (%s)'...\n",
		playlistTitle, sortCriterionLabel)
	newPlaylistID, err := oauthClient.UpdatePlaylistWithSortedVideos(ctx, playlistID, sortedVideos, sortCriterionLabel)
	if err != nil {
		return fmt.Errorf("failed to update playlist: %w", err)
	}

	// Show results
	fmt.Println("\n✓ Sort completed successfully!")
	fmt.Printf("  New playlist ID: %s\n", newPlaylistID)
	fmt.Printf("  View at: https://www.youtube.com/playlist?list=%s\n", newPlaylistID)

	// Show preview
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

// selectPlaylist shows an interactive playlist selector
func selectPlaylist(ctx context.Context, client *youtube.Client) (*youtube.Playlist, error) {
	fmt.Println("Fetching your playlists...")
	playlists, err := client.FetchUserPlaylists(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch playlists: %w", err)
	}

	if len(playlists) == 0 {
		return nil, fmt.Errorf("no playlists found in your account")
	}

	// Sort playlists by video count (descending)
	stdsort.Slice(playlists, func(i, j int) bool {
		return playlists[i].VideoCount > playlists[j].VideoCount
	})

	// Build options for the selector
	options := make([]string, len(playlists))
	for i, p := range playlists {
		options[i] = fmt.Sprintf("%s (%d videos)", p.Title, p.VideoCount)
	}

	var selectedIndex int
	prompt := &survey.Select{
		Message: "Select a playlist:",
		Options: options,
	}

	if err := survey.AskOne(prompt, &selectedIndex); err != nil {
		return nil, fmt.Errorf("playlist selection failed: %w", err)
	}

	return playlists[selectedIndex], nil
}

// selectSortCriterion shows an interactive sort criterion selector
func selectSortCriterion() (sort.SortCriterion, error) {
	criteria := sort.AllSortCriteria()
	options := make([]string, len(criteria))
	for i, c := range criteria {
		options[i] = sort.GetSortLabel(c)
	}

	var selectedIndex int
	prompt := &survey.Select{
		Message: "Sort by:",
		Options: options,
	}

	if err := survey.AskOne(prompt, &selectedIndex); err != nil {
		return "", fmt.Errorf("sort criterion selection failed: %w", err)
	}

	return criteria[selectedIndex], nil
}

// selectSortDirection shows an interactive sort direction selector
func selectSortDirection() (bool, error) {
	options := []string{"Descending (highest/newest first)", "Ascending (lowest/oldest first)"}

	var selectedIndex int
	prompt := &survey.Select{
		Message: "Sort direction:",
		Options: options,
	}

	if err := survey.AskOne(prompt, &selectedIndex); err != nil {
		return false, fmt.Errorf("sort direction selection failed: %w", err)
	}

	return selectedIndex == 1, nil // Ascending if second option selected
}

// selectFilter shows an interactive filter selector
func selectFilter(videos []*youtube.Video) (*sort.FilterOptions, error) {
	options := []string{"No filter (include all videos)", "Filter by channel", "Filter by language"}

	var selectedIndex int
	prompt := &survey.Select{
		Message: "Filter videos?",
		Options: options,
	}

	if err := survey.AskOne(prompt, &selectedIndex); err != nil {
		return nil, fmt.Errorf("filter selection failed: %w", err)
	}

	if selectedIndex == 0 {
		return nil, nil
	}

	filterOpts := &sort.FilterOptions{}

	if selectedIndex == 1 {
		// Filter by channel
		filterOpts.Criterion = sort.FilterByChannel
		channels := sort.ExtractUniqueChannels(videos)
		if len(channels) == 0 {
			return nil, fmt.Errorf("no channels found in videos")
		}

		var channelIndex int
		channelPrompt := &survey.Select{
			Message: "Select channel:",
			Options: channels,
		}
		if err := survey.AskOne(channelPrompt, &channelIndex); err != nil {
			return nil, fmt.Errorf("channel selection failed: %w", err)
		}
		filterOpts.Value = channels[channelIndex]
	} else {
		// Filter by language
		filterOpts.Criterion = sort.FilterByLanguage
		languages := sort.ExtractUniqueLanguages(videos)
		if len(languages) == 0 {
			return nil, fmt.Errorf("no language information available for videos")
		}

		var langIndex int
		langPrompt := &survey.Select{
			Message: "Select language:",
			Options: languages,
		}
		if err := survey.AskOne(langPrompt, &langIndex); err != nil {
			return nil, fmt.Errorf("language selection failed: %w", err)
		}
		filterOpts.Value = languages[langIndex]
	}

	// Ask about include/exclude
	excludeOptions := []string{"Include only matching videos", "Exclude matching videos"}
	var excludeIndex int
	excludePrompt := &survey.Select{
		Message: "Filter mode:",
		Options: excludeOptions,
	}
	if err := survey.AskOne(excludePrompt, &excludeIndex); err != nil {
		return nil, fmt.Errorf("filter mode selection failed: %w", err)
	}
	filterOpts.Exclude = excludeIndex == 1

	return filterOpts, nil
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

// showPlaylistStats displays statistics about the playlist
func showPlaylistStats(videos []*youtube.Video) {
	fmt.Println("\nPlaylist Statistics:")
	fmt.Printf("  Total videos: %d\n", len(videos))

	// Calculate total watch time
	var totalDuration time.Duration
	channels := make(map[string]bool)
	languages := make(map[string]bool)

	for _, v := range videos {
		totalDuration += v.Duration
		if v.ChannelTitle != "" {
			channels[v.ChannelTitle] = true
		}
		if v.Language != "" {
			languages[v.Language] = true
		}
	}

	// Format duration
	hours := int(totalDuration.Hours())
	minutes := int(totalDuration.Minutes()) % 60
	if hours > 0 {
		fmt.Printf("  Total watch time: %dh %dm\n", hours, minutes)
	} else {
		fmt.Printf("  Total watch time: %dm\n", minutes)
	}

	fmt.Printf("  Distinct channels: %d\n", len(channels))
	fmt.Printf("  Distinct languages: %d\n", len(languages))
}

// extractPlaylistID extracts the playlist ID from a URL or returns the ID as-is
func extractPlaylistID(input string) string {
	// If it looks like a playlist ID already (starts with PL), return as-is
	if strings.HasPrefix(input, "PL") || strings.HasPrefix(input, "OL") || strings.HasPrefix(input, "UU") {
		return input
	}

	// Parse as URL to extract the list parameter
	if strings.Contains(input, "list=") {
		parts := strings.Split(input, "list=")
		if len(parts) > 1 {
			// Get the list parameter and remove any additional URL parameters
			id := parts[1]
			if idx := strings.Index(id, "&"); idx != -1 {
				id = id[:idx]
			}
			return id
		}
	}

	// Return as-is if we can't parse it
	return input
}

// getSystemPlaylistName returns a friendly name for known system playlists
func getSystemPlaylistName(playlistID string) string {
	switch playlistID {
	case "WL":
		return "Watch Later"
	case "LL":
		return "Liked Videos"
	case "HL":
		return "Watch History"
	default:
		return playlistID
	}
}
