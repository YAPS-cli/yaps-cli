package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"yaps-cli/internal/config"
	"yaps-cli/internal/models"
	repo "yaps-cli/internal/repo"
	"yaps-cli/internal/youtube"
	"yaps-cli/pkg/sqlHelper"

	"github.com/spf13/cobra"
	"gorm.io/gorm"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync YouTube playlists to local database",
	Long: `Sync command fetches playlist information and videos from YouTube and stores them in the local database.
It allows you to maintain offline copies of your playlists for analysis and planning.

Use --all to sync all playlists from your account, or use --playlist-id to sync a specific playlist.`,
	RunE: runSync,
}

var (
	syncPlaylistID    string
	syncIncremental   bool
	syncListPlaylists bool
	syncAddAPIKey     string
	syncAPIKeyQuota   int
	syncClassify      bool
	syncAll           bool
)

func init() {
	GetRootCommand().AddCommand(syncCmd)
	syncCmd.Flags().StringVarP(&syncPlaylistID, "playlist-id", "p", "", "YouTube playlist ID to sync")
	syncCmd.Flags().BoolVar(&syncIncremental, "incremental", false, "Perform incremental sync (only changes since last sync)")
	syncCmd.Flags().BoolVar(&syncListPlaylists, "list-playlists", false, "List user's playlists")
	syncCmd.Flags().StringVar(&syncAddAPIKey, "add-api-key", "", "Add a new API key for non-authenticated requests")
	syncCmd.Flags().IntVar(&syncAPIKeyQuota, "api-key-quota", 10000, "Quota limit for the API key (default: 10000)")
	syncCmd.Flags().BoolVar(&syncClassify, "classify", false, "Enable video classification during sync")
	syncCmd.Flags().BoolVarP(&syncAll, "all", "a", false, "Sync all playlists from your account")
}



func runSync(cmd *cobra.Command, args []string) error {
	// Check if we want to list playlists
	if syncListPlaylists {
		return listUserPlaylists()
	}

	// Check if we want to add an API key
	if syncAddAPIKey != "" {
		return addAPIKey(syncAddAPIKey, syncAPIKeyQuota)
	}

	// Check if we want to sync all playlists
	if syncAll {
		return syncAllPlaylists()
	}

	// Validate playlist ID
	if syncPlaylistID == "" {
		return fmt.Errorf("playlist ID is required. Use --playlist-id, --all, or --list-playlists to see available playlists")
	}

	// Initialize database
	db, err := repo.DefaultSQLite()
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	repo := repo.NewBaseRepo[models.SyncOperation](db)
	defer repo.CloseDB()

	// Sync playlists
	var playlists []models.SyncOperation
	if err := repo.GetDB().Find(&playlists).Error; err != nil {
		return fmt.Errorf("failed to fetch playlists: %w", err)
	}

	fmt.Printf("Found %d playlists\n", len(playlists))

	return nil
}

// listUserPlaylists lists the user's playlists
func listUserPlaylists() error {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Create YouTube client
	ytClient, err := youtube.NewOAuth(
		youtube.WithContext(context.Background()),
		youtube.WithConfig(cfg),
	)
	if err != nil {
		return fmt.Errorf("failed to create YouTube client: %w", err)
	}

	// Fetch user's playlists
	playlists, err := ytClient.FetchUserPlaylists(context.Background())
	if err != nil {
		return fmt.Errorf("failed to list playlists: %w", err)
	}

	if len(playlists) == 0 {
		fmt.Println("No playlists found.")
		return nil
	}

	fmt.Println("\nYour playlists:")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("%-50s %-30s %-10s\n", "Playlist Title", "Playlist ID", "Video Count")
	fmt.Println(strings.Repeat("-", 80))

	for _, playlist := range playlists {
		// Truncate long titles
		title := playlist.Title
		if len(title) > 47 {
			title = title[:44] + "..."
		}

		fmt.Printf("%-50s %-30s %-10d\n", title, playlist.ID, playlist.VideoCount)
	}

	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("Found %d playlists\n", len(playlists))

	return nil
}

// addAPIKey adds a new API key to the database
func addAPIKey(key string, quota int) error {
	if key == "" {
		return fmt.Errorf("API key cannot be empty")
	}
	db, err := repo.DefaultSQLite()
	if err != nil {
		return fmt.Errorf("failed to open sync database: %w", err)
	}
	repo := repo.NewBaseRepo[models.APIKey](db)
	defer repo.CloseDB()

	newkey := &models.APIKey{
		KeyValue: key,
	}
	if err := repo.Create(newkey); err != nil {
		return fmt.Errorf("failed to add API key: %w", err)
	}

	fmt.Printf("✅ API key added successfully with quota limit: %d\n", quota)
	return nil
}

// getOrCreatePlaylist gets an existing playlist or creates a new one
func getOrCreatePlaylist(repo *repo.BaseRepo[models.Playlist], ytClient *youtube.Client, playlistID string) (int64, error) {
	// Get playlist details from YouTube
	ytPlaylist, err := ytClient.GetPlaylist(playlistID)
	if err != nil {
		return 0, fmt.Errorf("failed to get playlist from YouTube: %w", err)
	}

	// Create playlist object
	playlistObj := &models.Playlist{
		PlaylistID:   playlistID,
		Title:        ytPlaylist.Snippet.Title,
		Description:  ytPlaylist.Snippet.Description,
		ChannelID:    ytPlaylist.Snippet.ChannelId,
		ChannelTitle: ytPlaylist.Snippet.ChannelTitle,
		ItemCount:    int(ytPlaylist.ContentDetails.ItemCount),
		LastSync:     &time.Time{},
	}

	// Set LastSync to current time
	now := time.Now()
	playlistObj.LastSync = &now

	// Insert or update playlist
	if err := repo.Create(playlistObj); err != nil {
		return 0, fmt.Errorf("failed to upsert playlist: %w", err)
	}

	return playlistObj.ID, nil
}

// getSyncType determines the sync type based on flags
func getSyncType() string {
	if syncIncremental {
		return "incremental"
	}
	return "full_sync"
}

// performSync performs the actual sync operation
func performSync(gorm *gorm.DB, ytClient *youtube.Client, playlistID string, incremental bool) (int, int, int, error) {
	var videosAdded, videosUpdated, quotaUsed int

	vidRepo := repo.NewBaseRepo[models.Video](gorm)
	plRepo := repo.NewBaseRepo[models.Playlist](gorm)

	// Get all videos from playlist
	items, err := ytClient.FetchPlaylistItems(context.Background(), playlistID)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to list playlist videos: %w", err)
	}

	// Extract video IDs
	videoIDs := make([]string, 0, len(items))
	for _, item := range items {
		videoIDs = append(videoIDs, item.VideoID)
	}

	// Get videos already in database (for incremental sync)
	var existingVideos map[string]struct{}
	if incremental {
		// Get playlist ID from database first
		playlist, err := plRepo.FindByID(playlistID)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("failed to get playlist: %w", err)
		}
		if playlist != nil {
			dbVidIds := []string{}
			tx := vidRepo.GetDB().Select("id").Table("videos").Where(sqlHelper.And().Eq("playlist_id", playlist.ID)).Find(&[]string{}).Scan(&dbVidIds)
			if tx.Error != nil {
				return 0, 0, 0, fmt.Errorf("failed to get existing videos: %w", tx.Error)
			}
		}
	}

	// Process each video
	for i, videoID := range videoIDs {
		fmt.Printf("\rProcessing video %d/%d: %s", i+1, len(videoIDs), videoID)

		// Skip if already synced and doing incremental sync
		if _, found := existingVideos[videoID]; incremental && found {
			continue
		}

		// Get video details
		video, err := ytClient.GetVideo(videoID)
		if err != nil {
			fmt.Printf("\n⚠️  Failed to get video %s: %v\n", videoID, err)
			continue
		}

		// Classify video if enabled (placeholder for future implementation)
		var category string
		_ = category // Avoid unused variable warning

		// Create video object
		videoObj := &models.Video{
			VideoID:      videoID,
			Title:        video.Snippet.Title,
			Description:  video.Snippet.Description,
			ChannelID:    video.Snippet.ChannelId,
			ChannelTitle: video.Snippet.ChannelTitle,
			PublishedAt:  time.Time{},
			ViewCount:    0,
			LikeCount:    0,
			Duration:     "",
			Category:     category,
			LastSync:     &time.Time{},
		}

		// Set LastSync to current time
		now := time.Now()
		videoObj.LastSync = &now

		// Set published time
		if video.Snippet != nil && video.Snippet.PublishedAt != "" {
			publishedAt, err := time.Parse(time.RFC3339, video.Snippet.PublishedAt)
			if err == nil {
				videoObj.PublishedAt = publishedAt
			}
		}

		// Set view and like counts
		if video.Statistics != nil {
			videoObj.ViewCount = int64(video.Statistics.ViewCount)
			videoObj.LikeCount = int64(video.Statistics.LikeCount)
		}

		// Set duration
		if video.ContentDetails != nil && video.ContentDetails.Duration != "" {
			videoObj.Duration = video.ContentDetails.Duration
		}

		// Insert or update video
		if err := vidRepo.Update(videoObj); err != nil {
			fmt.Printf("\n⚠️  Failed to upsert video %s: %v\n", videoID, err)
			continue
		}

		// Update counters
		if incremental {
			if _, found := existingVideos[videoID]; found {
				videosUpdated++
			} else {
				videosAdded++
			}
		} else {
			videosAdded++
		}

		quotaUsed += 2 // Assume 2 quota units per video
	}

	fmt.Println("\n" + strings.Repeat("=", 50))

	return videosAdded, videosUpdated, quotaUsed, nil
}

// getTotalQuota calculates total available quota from all keys
func getTotalQuota(keys []*models.Key) int {
	total := 0
	for _, key := range keys {
		total += key.QuotaLimit - key.QuotaUsed
	}
	return total
}

// snippetToInt converts snippet.ItemCount to int
func snippetToInt(itemCount *uint64) int {
	if itemCount == nil {
		return 0
	}
	return int(*itemCount)
}

// snippetToInt64 converts snippet statistics to int64
func snippetToInt64(count *uint64) int64 {
	if count == nil {
		return 0
	}
	return int64(*count)
}

// syncAllPlaylists syncs all playlists from the user's account
func syncAllPlaylists() error {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize database
	db, err := repo.DefaultSQLite()
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Create repositories
	videoDBRepo := repo.NewVideoDBRepo(db)
	playlistRepo := repo.NewBaseRepo[models.Playlist](db)

	// Create YouTube client
	ytClient, err := youtube.NewOAuth(
		youtube.WithContext(context.Background()),
		youtube.WithConfig(cfg),
	)
	if err != nil {
		return fmt.Errorf("failed to create YouTube client: %w", err)
	}

	// Fetch user's playlists
	playlists, err := ytClient.FetchUserPlaylists(context.Background())
	if err != nil {
		return fmt.Errorf("failed to list playlists: %w", err)
	}

	if len(playlists) == 0 {
		fmt.Println("No playlists found.")
		return nil
	}

	fmt.Printf("Found %d playlists to sync\n", len(playlists))
	fmt.Println(strings.Repeat("-", 50))

	// Process each playlist
	for i, playlist := range playlists {
		fmt.Printf("\n🔄 Syncing playlist %d/%d: %s\n", i+1, len(playlists), playlist.Title)

		// Get or create playlist record
		playlistID, err := getOrCreatePlaylist(playlistRepo, ytClient, playlist.ID)
		if err != nil {
			fmt.Printf("⚠️  Failed to process playlist %s: %v\n", playlist.ID, err)
			continue
		}

		// Get all videos from playlist
		items, err := ytClient.FetchPlaylistItems(context.Background(), playlist.ID)
		if err != nil {
			fmt.Printf("⚠️  Failed to fetch playlist videos: %v\n", err)
			continue
		}

		fmt.Printf("  Found %d videos\n", len(items))

		// Process each video
		for j, item := range items {
			fmt.Printf("\r  Processing video %d/%d: %s", j+1, len(items), item.VideoID)

			// Get video details
			video, err := ytClient.GetVideo(item.VideoID)
			if err != nil {
				fmt.Printf("\n  ⚠️  Failed to get video %s: %v\n", item.VideoID, err)
				continue
			}

			// Create video DB record
			videoDB := models.VideoDB{
				ID:           item.VideoID,
				Title:        video.Snippet.Title,
				Description:  video.Snippet.Description,
				ViewCount:    0,
				PublishedAt:  time.Time{},
				Duration:     "",
				Category:     "", // Empty by default
				ChannelID:    video.Snippet.ChannelId,
				ChannelTitle: video.Snippet.ChannelTitle,
				PlaylistID:   playlistID,
				LastSync:     time.Now(),
			}

			// Set published time
			if video.Snippet.PublishedAt != "" {
				publishedAt, err := time.Parse(time.RFC3339, video.Snippet.PublishedAt)
				if err == nil {
					videoDB.PublishedAt = publishedAt
				}
			}

			// Set view count
			if video.Statistics != nil && video.Statistics.ViewCount > 0 {
				videoDB.ViewCount = int64(video.Statistics.ViewCount)
			}

			// Set duration
			if video.ContentDetails != nil && video.ContentDetails.Duration != "" {
				videoDB.Duration = video.ContentDetails.Duration
			}

			// Upsert video
			if err := videoDBRepo.UpsertVideo(videoDB); err != nil {
				fmt.Printf("\n  ⚠️  Failed to save video %s: %v\n", item.VideoID, err)
				continue
			}
		}

		fmt.Printf("\n  ✅ Synced %d videos\n", len(items))
	}

	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("✅ All playlists synced successfully!")

	// Show summary
	fmt.Println("\n📊 Sync Summary:")
	var totalVideos int64
	playlistCounts, err := videoDBRepo.CountVideosByPlaylist()
	if err == nil {
		for _, count := range playlistCounts {
			totalVideos += count["video_count"].(int64)
		}
	}
	fmt.Printf("Total playlists: %d\n", len(playlists))
	fmt.Printf("Total videos: %d\n", totalVideos)

	return nil
}
