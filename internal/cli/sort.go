package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	stdsort "sort"

	"yaps-cli/internal/config"
	"yaps-cli/internal/models"
	repo "yaps-cli/internal/repo"
	"yaps-cli/internal/sort"
	"yaps-cli/internal/youtube"
	"yaps-cli/pkg/classifier"
	"yaps-cli/pkg/memcache"
	"yaps-cli/pkg/quota"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
)

var (
	sortPlaylistID    string
	sortBy            string
	sortAscending     bool
	sortDescending    bool
	sortDecryptPass   string
	sortFilterBy      string
	sortFilterValue   string
	sortFilterExclude bool
	sortCategoryBy    string
)

var sortCmd = &cobra.Command{
	Use:   "sort",
	Short: "Sort a YouTube playlist by various criteria",
	Long: `Sort a YouTube playlist by criteria such as views, date, duration, name, channel, or language.
Creates a new playlist with the sorted videos (original playlist remains unchanged).

When run without flags, an interactive mode guides you through:
- Selecting a playlist from your account
- Choosing sort criteria (can select multiple for multi-level sorting)
- Optionally filtering by channel or language`,
	Example: `  # Interactive mode
  yaps sort

  # Single criterion sort
  yaps sort -p PLabc123 -s views --desc

  # Multi-criteria sort (sort by time, then by channel)
  yaps sort -p PLabc123 -s date,channel

  # Multi-criteria with directions (views descending, then channel ascending)
  yaps sort -p PLabc123 -s views:desc,channel:asc

  # Filter by channel or language
  yaps sort -p PLabc123 -s date --filter-by channel --filter-value "ChannelName"
  yaps sort -p PLabc123 -s views --filter-by language --filter-value "en"`,
	RunE: runSort,
}

func init() {
	GetRootCommand().AddCommand(sortCmd)

	sortCmd.Flags().StringVarP(&sortPlaylistID, "playlist-id", "p", "", "YouTube playlist ID (interactive if not provided)")
	sortCmd.Flags().StringVarP(&sortBy, "sort-by", "s", "", "Sort by: date, dateAdded, name, views, duration, channel, language, viewsPerTime, category (comma-separated for multi-criteria, e.g., views:desc,channel:asc)")
	sortCmd.Flags().BoolVar(&sortAscending, "asc", false, "Sort in ascending order (used when direction not specified in --sort-by)")
	sortCmd.Flags().BoolVar(&sortDescending, "desc", false, "Sort in descending order (used when direction not specified in --sort-by)")
	sortCmd.Flags().StringVar(&sortFilterBy, "filter-by", "", "Filter by: channel, language")
	sortCmd.Flags().StringVar(&sortFilterValue, "filter-value", "", "Value to filter by")
	sortCmd.Flags().BoolVar(&sortFilterExclude, "filter-exclude", false, "Exclude matching videos instead of including")
	sortCmd.Flags().StringVar(&sortCategoryBy, "category-by", "", "Categorize videos by: educational, entertainment, news, music, sports, gaming, technology, lifestyle (requires PhishNet API)")
}

func runSort(cmd *cobra.Command, args []string) error {

	appCtx := context.Background()

	// Load config
	cfg, err := loadConfigWithPassword()
	if err != nil {
		return err
	}

	// Initialize database
	db, err := repo.DefaultSQLite()
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Initialize video cache
	videoCache, err := memcache.New()
	if err != nil {
		return fmt.Errorf("failed to initialize video cache: %w", err)
	}

	// Initialize QuotaManager
	quotaManager := &quota.QuotaManager{}

	// OAuth client for user operations (manage playlists)
	fmt.Println("Connecting to YouTube (OAuth)...")
	oauthClient, err := youtube.NewOAuth(
		youtube.WithContext(appCtx),
		youtube.WithConfig(cfg),
	)
	if err != nil {
		return fmt.Errorf("failed to create OAuth client: %w", err)
	}

	videoRepo := repo.NewBaseRepo[models.Video](db)

	// API key client for public data operations (fetch video details)
	var apiKeyClient *youtube.Client
	if cfg.APIKey != "" {
		// apiKeyClient, err = youtube.NewAPIKey(appCtx, cfg, quotaManager)
		apiKeyClient, err = youtube.NewAPIKey(
			youtube.WithContext(appCtx),
			youtube.WithConfig(cfg),
			youtube.WithQuotaManager(quotaManager),
		)
		if err != nil {
			return fmt.Errorf("failed to create API key client: %w", err)
		}
		// Initialize in-memory cache
		// Ensure videoCache is used as a VideoCache implementation
		videos, err := videoRepo.FindAll()
		if err != nil {
			return fmt.Errorf("failed to load videos into cache: %w", err)
		}

		videoCache.AddVideos(models.ToStringMap(videos))

		// Set up video cache on API key client
		apiKeyClient.SetCache(videoCache)
		fmt.Println("Using API key for public data requests (with cache)")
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
		selectedPlaylist, err := selectPlaylist(appCtx, oauthClient)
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
		playlistInfo, err := client.GetPlaylistInfo(appCtx, playlistID)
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
	playlistItems, err := client.FetchPlaylistItems(appCtx, playlistID)
	if err != nil {
		// Check for quota exceeded error
		if youtube.IsQuotaExceededError(err) {
			return fmt.Errorf("YouTube API quota exceeded. Please wait until your quota resets (daily limit).\n\n" +
				"You can check your quota usage at: https://console.cloud.google.com/apis/api/youtube.googleapis.com/quotas\n" +
				"Quota resets at midnight Pacific Time.")
		}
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
	videoDetails, err := client.FetchVideoDetails(appCtx, videoIDs)
	if err != nil {
		// Check for quota exceeded error
		if youtube.IsQuotaExceededError(err) {
			return fmt.Errorf("YouTube API quota exceeded. Please wait until your quota resets (daily limit).\n\n" +
				"You can check your quota usage at: https://console.cloud.google.com/apis/api/youtube.googleapis.com/quotas\n" +
				"Quota resets at midnight Pacific Time.")
		}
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
	var sortOpts sort.SortOptions
	if sortBy == "" {
		// Interactive mode - select single criterion for now
		// TODO: Support multi-criteria in interactive mode
		criterion, err := selectSortCriterion()
		if err != nil {
			return err
		}
		ascending, err := selectSortDirection()
		if err != nil {
			return err
		}
		sortOpts = sort.SingleOption(criterion, ascending)
	} else {
		// Parse sort options from flag
		defaultAscending := sortAscending
		if sortDescending {
			defaultAscending = false
		}
		sortOpts, err = parseSortOptions(sortBy, defaultAscending)
		if err != nil {
			return fmt.Errorf("invalid sort criteria: %w", err)
		}
	}

	// Handle categorization if enabled
	var categorizedVideos map[string][]*youtube.Video
	var sortCriterionLabel string

	if sortCategoryBy != "" {
		fmt.Println("Classifying videos for categorization...")
		categorizedVideos, err = categorizeVideos(videos)
		if err != nil {
			return fmt.Errorf("failed to categorize videos: %w", err)
		}

		// Show category distribution
		fmt.Println("\nCategory distribution:")
		for category, videos := range categorizedVideos {
			fmt.Printf("  %s: %d videos\n", category, len(videos))
		}

		// Ask user how to handle categorized videos
		action := selectCategorizationAction()

		switch action {
		case "separate":
			// Create separate playlists for each category
			return createCategorizedPlaylists(appCtx, oauthClient, playlistTitle, "Categorized", categorizedVideos, sortOpts)
		case "combined":
			// Combine all videos and continue with normal sorting
			var allVideos []*youtube.Video
			for _, videos := range categorizedVideos {
				allVideos = append(allVideos, videos...)
			}
			videos = allVideos
		case "select":
			// Let user select categories to include
			selectedCategories := selectCategories(categorizedVideos)
			var selectedVideos []*youtube.Video
			for _, category := range selectedCategories {
				selectedVideos = append(selectedVideos, categorizedVideos[category]...)
			}
			videos = selectedVideos
			fmt.Printf("Selected %d videos from %d categories\n", len(selectedVideos), len(selectedCategories))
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
	fmt.Printf("\nSorting by %s...\n", formatSortOptionsLabel(sortOpts))
	sortedVideos := sort.Sort(videos, sortOpts)

	// Generate sort criterion label for playlist naming
	sortCriterionLabel = formatSortOptionsLabel(sortOpts)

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
	newPlaylistID, err := oauthClient.UpdatePlaylistWithSortedVideos(appCtx, playlistID, sortedVideos, sortCriterionLabel)
	if err != nil {
		return fmt.Errorf("failed to update playlist: %w", err)
	}

	// Show results
	fmt.Println("\n✓ Sort completed successfully!")
	fmt.Printf("  New playlist ID: %s\n", newPlaylistID)
	fmt.Printf("  View at: https://www.youtube.com/playlist?list=%s\n", newPlaylistID)

	// Show instant link alternative (no quota, can be saved manually)
	if len(sortedVideos) <= 200 {
		instantURL := fmt.Sprintf("https://www.youtube.com/watch_videos?video_ids=%s",
			formatVideoIDsForInstantLink(sortedVideos))
		fmt.Printf("\n  Instant link (no quota, save manually):\n")
		fmt.Printf("    %s\n", instantURL)
	}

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
		// Check for quota exceeded error
		if youtube.IsQuotaExceededError(err) {
			return nil, fmt.Errorf("YouTube API quota exceeded. Please wait until your quota resets (daily limit).\n\n" +
				"You can check your quota usage at: https://console.cloud.google.com/apis/api/youtube.googleapis.com/quotas\n" +
				"Quota resets at midnight Pacific Time.")
		}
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

// formatVideoIDsForInstantLink formats video IDs for the instant playlist link
func formatVideoIDsForInstantLink(videos []*youtube.Video) string {
	ids := make([]string, len(videos))
	for i, v := range videos {
		ids[i] = v.ID
	}
	return strings.Join(ids, ",")
}

// parseSortOptions parses a comma-separated list of sort criteria
// Format: "criterion1:direction1,criterion2:direction2" e.g., "views:desc,channel:asc"
// If direction is not specified, uses the global --asc/--desc flag
func parseSortOptions(sortBy string, defaultAscending bool) (sort.SortOptions, error) {
	if sortBy == "" {
		return sort.SortOptions{}, nil
	}

	var options []sort.SortOption

	parts := strings.Split(sortBy, ",")
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Check if direction is specified with colon
		var criterion sort.SortCriterion
		var ascending bool

		if strings.Contains(part, ":") {
			criterionParts := strings.SplitN(part, ":", 2)
			criterionStr := strings.TrimSpace(criterionParts[0])
			directionStr := strings.TrimSpace(criterionParts[1])

			var err error
			criterion, err = sort.ParseSortCriterion(criterionStr)
			if err != nil {
				return sort.SortOptions{}, err
			}

			// Parse direction
			switch strings.ToLower(directionStr) {
			case "asc", "ascending":
				ascending = true
			case "desc", "descending":
				ascending = false
			default:
				return sort.SortOptions{}, fmt.Errorf("invalid direction '%s' for criterion %d (use asc/desc)", directionStr, i+1)
			}
		} else {
			// No direction specified, use default
			var err error
			criterion, err = sort.ParseSortCriterion(part)
			if err != nil {
				return sort.SortOptions{}, err
			}
			ascending = defaultAscending
		}

		options = append(options, sort.SortOption{
			Criterion: criterion,
			Ascending: ascending,
		})
	}

	if len(options) == 0 {
		return sort.SortOptions{}, fmt.Errorf("no valid sort criteria specified")
	}

	return sort.SortOptions{Criteria: options}, nil
}

// formatSortOptionsLabel formats multiple sort criteria for display
func formatSortOptionsLabel(opts sort.SortOptions) string {
	if len(opts.Criteria) == 0 {
		return "No criteria"
	}

	if len(opts.Criteria) == 1 {
		opt := opts.Criteria[0]
		label := sort.GetSortLabel(opt.Criterion)
		if opt.Ascending {
			label += " (Ascending)"
		} else {
			label += " (Descending)"
		}
		return label
	}

	// Multiple criteria
	var labels []string
	for _, opt := range opts.Criteria {
		label := sort.GetSortLabel(opt.Criterion)
		if opt.Ascending {
			label += " (Asc)"
		} else {
			label += " (Desc)"
		}
		labels = append(labels, label)
	}

	// Join with " then " for clarity
	return strings.Join(labels, " then ")
}

// categorizeVideos categorizes videos using the classifier
func categorizeVideos(videos []*youtube.Video) (map[string][]*youtube.Video, error) {
	// Check if classifier is enabled in config
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize classifier if enabled
	if cfg.Classifier == nil || !cfg.Classifier.Enabled {
		return nil, fmt.Errorf("categorization is not enabled in config. Please configure PhishNet API settings")
	}

	// Convert config.ClassifierConfig to classifier.Config
	classifierConfig := classifier.Config{
		APIURL:   cfg.Classifier.APIURL,
		APIToken: cfg.Classifier.APIToken,
		Timeout:  cfg.Classifier.Timeout,
		Enabled:  cfg.Classifier.Enabled,
	}

	classifierInstance, err := classifier.NewClassifierFromConfig(classifierConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create classifier: %w", err)
	}

	// Prepare videos for classification
	videoMaps := make([]map[string]string, len(videos))
	for i, v := range videos {
		videoMaps[i] = map[string]string{
			"title":       v.Title,
			"description": v.Description,
		}
	}

	// Classify videos
	results, err := classifierInstance.ClassifyVideosBatch(videoMaps)
	if err != nil {
		return nil, fmt.Errorf("classification failed: %w", err)
	}

	// Group videos by category
	categorized := make(map[string][]*youtube.Video)
	for i, result := range results {
		category := result.Category
		if category == "" {
			category = "other"
		}
		categorized[category] = append(categorized[category], videos[i])
	}

	return categorized, nil
}

// selectCategorizationAction lets user choose how to handle categorized videos
func selectCategorizationAction() string {
	options := []string{
		"Create separate playlists for each category",
		"Combine all categories and continue sorting",
		"Select specific categories to include",
	}

	var selectedIndex int
	prompt := &survey.Select{
		Message: "How would you like to handle categorized videos?",
		Options: options,
	}

	if err := survey.AskOne(prompt, &selectedIndex); err != nil {
		return options[0] // Default to first option
	}

	switch selectedIndex {
	case 0:
		return "separate"
	case 1:
		return "combined"
	case 2:
		return "select"
	default:
		return "separate"
	}
}

// selectCategories lets user select which categories to include
func selectCategories(categorizedVideos map[string][]*youtube.Video) []string {
	var options []string
	for category := range categorizedVideos {
		options = append(options, category)
	}

	var selectedIndices []int
	prompt := &survey.MultiSelect{
		Message: "Select categories to include:",
		Options: options,
	}

	if err := survey.AskOne(prompt, &selectedIndices); err != nil {
		return options // Default to all categories
	}

	var selectedCategories []string
	for _, idx := range selectedIndices {
		selectedCategories = append(selectedCategories, options[idx])
	}

	return selectedCategories
}

// createCategorizedPlaylists creates separate playlists for each category
func createCategorizedPlaylists(ctx context.Context, client *youtube.Client, originalTitle, baseTitle string, categorizedVideos map[string][]*youtube.Video, sortOpts sort.SortOptions) error {
	for category, videos := range categorizedVideos {
		if len(videos) == 0 {
			continue
		}

		// Create category-specific playlist name
		categoryTitle := fmt.Sprintf("%s (%s - %s)", originalTitle, baseTitle, category)

		fmt.Printf("\nCreating playlist for category '%s' (%d videos)...\n", category, len(videos))

		// Sort videos within the category if needed
		if sortOpts.Criteria != nil {
			sortedVideos := sort.Sort(videos, sortOpts)
			videos = sortedVideos
		}

		// Create the playlist
		_, err := client.UpdatePlaylistWithSortedVideos(ctx, "", videos, categoryTitle)
		if err != nil {
			return fmt.Errorf("failed to create playlist for category %s: %w", category, err)
		}

		fmt.Printf("✓ Created playlist for %s\n", category)
	}

	fmt.Println("\n✓ Created categorized playlists successfully!")
	return nil
}
