package cli

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"yaps-cli/internal/events"
	"yaps-cli/internal/repo"
	"yaps-cli/internal/youtube"
	"yaps-cli/pkg/integrations/wmPubsub"
	"yaps-cli/pkg/memcache"
	"yaps-cli/pkg/quota"

	"github.com/spf13/cobra"
)

var (
	fetchDecryptPass string
)

var fetchCmd = &cobra.Command{
	Use:   "fetch",
	Short: "Fetch video data from all your playlists",
	Long: `Fetch video details (title, views, duration, etc.) from all your playlists.

This command:
- Lists all your playlists
- Fetches video details for each playlist (with progress tracking)
- Caches results locally (in ~/.config/yaps-cli/yaps-cli.db)
- Shows real-time progress and quota usage

Uses pubsub for event-driven progress updates and quota tracking.

Example:
  yaps fetch              # Fetch all playlists
  yaps fetch --filter    # Filter playlists by name`,
	RunE: runFetch,
}

func init() {
	GetRootCommand().AddCommand(fetchCmd)
	fetchCmd.Flags().StringVar(&fetchDecryptPass, "password", "", "Config password (if encrypted)")
}

// FetchProgress tracks fetch operation progress
type FetchProgress struct {
	totalVideos        atomic.Int64
	fetchedVideos      atomic.Int64
	cachedVideos       atomic.Int64
	errorVideos        atomic.Int64
	unavailableVideos  atomic.Int64
	totalPlaylists     int
	processedPlaylists atomic.Int64
	quotaUsed          atomic.Int64
	mu                 sync.Mutex
	playlistVideos     map[string]int64 // playlist ID -> video count
	errors             []string
	startTime          time.Time
}

// NewFetchProgress creates a new progress tracker
func NewFetchProgress(totalPlaylists int) *FetchProgress {
	return &FetchProgress{
		totalPlaylists: totalPlaylists,
		playlistVideos: make(map[string]int64),
		startTime:      time.Now(),
	}
}

// func InitializeQuotaManager() *quota.QuotaManager {
// 	return &quota.QuotaManager{}
// }

// func NewOAuth(ctx context.Context, cfg *Config, quotaManager *quota.QuotaManager) (*OAuthClient, error) {
// 	return NewOAuth(ctx, cfg, quotaManager)
// }

// func NewAPIKey(ctx context.Context, cfg *Config, quotaManager *quota.QuotaManager) (*APIKeyClient, error) {
// 	return NewAPIKey(ctx, cfg, quotaManager)
// }

func runFetch(cmd *cobra.Command, args []string) error {
	// Initialize QuotaManager
	quotaManager := &quota.QuotaManager{}

	// Initialize video cache
	videoCache, err := memcache.New()
	if err != nil {
		return fmt.Errorf("failed to initialize video cache: %w", err)
	}

	// Load config
	cfg, err := loadConfigWithPassword()
	if err != nil {
		return err
	}

	// Create a shared context for the application
	appCtx := context.Background()

	// Initialize database
	db, err := repo.DefaultSQLite()
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	// Remove the incorrect `defer db.Close()` line at line 111
	// Ensure proper database closing with `sqlDB.Close()` is already implemented

	// Correct database closing logic
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get SQL DB: %w", err)
	}
	defer sqlDB.Close()

	// Create YouTube clients
	fmt.Println("Connecting to YouTube (OAuth)...")
	oauthClient, err := youtube.NewOAuth(
		youtube.WithConfig(cfg),
		youtube.WithContext(appCtx),
		youtube.WithQuotaManager(quotaManager),
		youtube.WithCache(videoCache),
	)
	if err != nil {
		return fmt.Errorf("failed to create OAuth client: %w", err)
	}

	// API key client for fetching (preferred)
	var apiKeyClient *youtube.Client
	if cfg.APIKey != "" {
		apiKeyClient, err = youtube.NewAPIKey(
			youtube.WithConfig(cfg),
			youtube.WithContext(appCtx),
			youtube.WithQuotaManager(quotaManager),
			youtube.WithCache(videoCache),
		)
		if err != nil {
			return fmt.Errorf("failed to create API key client: %w", err)
		}
		apiKeyClient.SetCache(videoCache)
		fmt.Println("Using API key for fetching (with cache)")
	} else {
		// Fall back to OAuth for fetching
		oauthClient.SetCache(videoCache)
		fmt.Println("Note: No API key configured. Using OAuth for fetching.")
		fmt.Println("      Add an API key with: yaps config set api-key YOUR_KEY")
	}

	// Choose client for fetching
	fetchClient := oauthClient
	if apiKeyClient != nil {
		fetchClient = apiKeyClient
	}

	// Fetch user playlists
	fmt.Println("\nFetching your playlists...")
	playlists, err := oauthClient.FetchUserPlaylists(appCtx)
	if err != nil {
		// Check for quota exceeded error
		if youtube.IsQuotaExceededError(err) {
			return fmt.Errorf("YouTube API quota exceeded. Please wait until your quota resets (daily limit).\n\n" +
				"You can check your quota usage at: https://console.cloud.google.com/apis/api/youtube.googleapis.com/quotas\n" +
				"Quota resets at midnight Pacific Time.")
		}
		return fmt.Errorf("failed to fetch playlists: %w", err)
	}

	if len(playlists) == 0 {
		return fmt.Errorf("no playlists found in your account")
	}

	fmt.Printf("Found %d playlists\n\n", len(playlists))

	// Create pubsub channel and logger
	ch := make(chan []byte, 100)
	logger := slog.Default()

	// Create fetch progress tracker
	progress := NewFetchProgress(len(playlists))

	// Create publisher
	publisher := wmPubsub.New(
		wmPubsub.WithChannel(ch),
		wmPubsub.WithContext(appCtx),
		wmPubsub.WithTopic("video-fetch"),
		wmPubsub.WithLogger(logger),
	)

	// Create subscriber for progress display
	progressSubscriber := wmPubsub.New(
		wmPubsub.WithChannel(ch),
		wmPubsub.WithContext(appCtx),
		wmPubsub.WithTopic("video-fetch"),
		wmPubsub.WithLogger(logger),
		wmPubsub.WithHandler(func(data []byte) error {
			return handleVideoFetchEvent(data, progress)
		}),
	)

	// Start subscriber
	if err := progressSubscriber.Subscribe(); err != nil {
		return fmt.Errorf("failed to start subscriber: %w", err)
	}

	// Process each playlist
	for _, playlist := range playlists {
		fmt.Printf("Fetching: %s (%d videos)\n", playlist.Title, playlist.VideoCount)

		// Track playlist video count
		progress.playlistVideos[playlist.ID] = playlist.VideoCount
		progress.totalVideos.Add(int64(playlist.VideoCount))

		// Fetch playlist items
		items, err := fetchClient.FetchPlaylistItems(appCtx, playlist.ID)
		if err != nil {
			// Check for quota exceeded error - stop the operation
			if youtube.IsQuotaExceededError(err) {
				return fmt.Errorf("YouTube API quota exceeded while fetching playlist items.\n\n"+
					"Processed %d/%d playlists before quota was exhausted.\n"+
					"Quota resets at midnight Pacific Time.\n"+
					"Check your quota at: https://console.cloud.google.com/apis/api/youtube.googleapis.com/quotas",
					progress.processedPlaylists.Load(), progress.totalPlaylists)
			}
			msg := fmt.Sprintf("Failed to fetch items for %s: %v", playlist.Title, err)
			fmt.Printf("  Error: %v\n", err)
			progress.mu.Lock()
			progress.errors = append(progress.errors, msg)
			progress.mu.Unlock()
			continue
		}

		// Extract video IDs
		videoIDs := make([]string, len(items))
		for i, item := range items {
			videoIDs[i] = item.VideoID
		}

		// Fetch video details with pubsub
		_, err = fetchClient.FetchVideoDetailsWithPubSub(appCtx, videoIDs, publisher)
		if err != nil {
			// Check for quota exceeded error - stop the operation
			if youtube.IsQuotaExceededError(err) {
				return fmt.Errorf("YouTube API quota exceeded while fetching video details.\n\n"+
					"Processed %d/%d playlists before quota was exhausted.\n"+
					"Quota resets at midnight Pacific Time.\n"+
					"Check your quota at: https://console.cloud.google.com/apis/api/youtube.googleapis.com/quotas",
					progress.processedPlaylists.Load(), progress.totalPlaylists)
			}
			msg := fmt.Sprintf("Failed to fetch videos for %s: %v", playlist.Title, err)
			fmt.Printf("  Error: %v\n", err)
			progress.mu.Lock()
			progress.errors = append(progress.errors, msg)
			progress.mu.Unlock()
			continue
		}

		progress.processedPlaylists.Add(1)
	}

	// Wait a bit for any remaining events to process
	time.Sleep(100 * time.Millisecond)

	// Show final summary
	showFetchSummary(progress)

	return nil
}

func handleVideoFetchEvent(data []byte, progress *FetchProgress) error {
	eventType, event, err := events.UnmarshalEvent(data)
	if err != nil {
		return err
	}

	switch eventType {
	case events.EventVideoFetchStart:
		// Start of fetch for a playlist
		e, ok := event.(*events.VideoFetchEvent)
		if ok {
			progress.totalVideos.Add(int64(e.BatchSize))
		}

	case events.EventVideoFetchProgress:
		// Progress update
		e, ok := event.(*events.VideoFetchEvent)
		if ok {
			progress.fetchedVideos.Add(int64(e.BatchSize))
			// Log quota (1 per batch of 50 videos)
			fmt.Printf("Quota used: %d units\n", 50)
			progress.quotaUsed.Add(int64(50))
		}

	case events.EventVideoFetchComplete:
		// Fetch complete
		e, ok := event.(*events.VideoFetchEvent)
		if ok {
			progress.fetchedVideos.Add(int64(e.BatchSize))
		}

	case events.EventVideoFetchError:
		// Error during fetch
		progress.errorVideos.Add(1)

	case events.EventVideoUnavailable:
		// Video not returned by API (deleted, private, etc.)
		progress.unavailableVideos.Add(1)
		e, ok := event.(*events.VideoUnavailableEvent)
		if ok {
			fmt.Printf("Video unavailable: %s\n", e.VideoID)
		}
	}

	return nil
}

// showFetchSummary displays the final fetch summary
func showFetchSummary(progress *FetchProgress) {
	duration := time.Since(progress.startTime)
	fmt.Println("\n" + repeatStr("=", 60))
	fmt.Println("FETCH SUMMARY")
	fmt.Println(repeatStr("=", 60))

	fmt.Printf("Playlists processed: %d / %d\n", progress.processedPlaylists.Load(), progress.totalPlaylists)
	fmt.Printf("Videos fetched: %d\n", progress.fetchedVideos.Load())
	fmt.Printf("Videos from cache: %d\n", progress.cachedVideos.Load())
	fmt.Printf("Unavailable videos: %d (skipped)\n", progress.unavailableVideos.Load())
	fmt.Printf("Errors: %d\n", progress.errorVideos.Load())
	fmt.Printf("Quota used: %d units\n", progress.quotaUsed.Load())

	// Example: Log quota status manually
	fmt.Println("Quota status: Not implemented")

	fmt.Printf("Duration: %s\n", formatDuration(duration))

	if len(progress.errors) > 0 {
		fmt.Println("\nErrors:")
		for _, err := range progress.errors {
			fmt.Printf("  - %s\n", err)
		}
	}

	fmt.Println(repeatStr("=", 60))
	fmt.Println("\n✓ Video data cached in ~/.config/yaps-cli/yaps-cli.db")
	fmt.Println("  Subsequent fetches will be much faster!")
}

// Helper functions

func repeatStr(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%.0fs", d.Seconds())
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm %ds", int(d.Minutes()), int(d.Seconds())%60)
	}
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	return fmt.Sprintf("%dh %dm", hours, minutes)
}
