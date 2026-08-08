package repo

import (
	"time"

	"yaps-cli/internal/models"

	"gorm.io/gorm"
)

// VideoDBRepo provides CRUD operations for VideoDB model
type VideoDBRepo struct {
	*BaseRepo[models.VideoDB]
}

// NewVideoDBRepo creates a new video DB repository
func NewVideoDBRepo(db *gorm.DB) *VideoDBRepo {
	return &VideoDBRepo{BaseRepo: NewBaseRepo[models.VideoDB](db)}
}

// FindByID finds a video by YouTube video ID
func (r *VideoDBRepo) FindByID(videoID string) (*models.VideoDB, error) {
	var video models.VideoDB
	err := r.db.Where("video_id = ?", videoID).First(&video).Error
	if err != nil {
		return nil, err
	}
	return &video, nil
}

// FindByPlaylistID finds all videos in a specific playlist
func (r *VideoDBRepo) FindByPlaylistID(playlistID int64) ([]models.VideoDB, error) {
	var videos []models.VideoDB
	err := r.db.Where("playlist_id = ?", playlistID).Find(&videos).Error
	return videos, err
}

// FindByChannelID finds videos by channel ID
func (r *VideoDBRepo) FindByChannelID(channelID string) ([]models.VideoDB, error) {
	var videos []models.VideoDB
	err := r.db.Where("channel_id = ?", channelID).Find(&videos).Error
	return videos, err
}

// FindByCategory finds videos by category
func (r *VideoDBRepo) FindByCategory(category string) ([]models.VideoDB, error) {
	var videos []models.VideoDB
	err := r.db.Where("category = ?", category).Find(&videos).Error
	return videos, err
}

// UpdateCategory updates the category for a video
func (r *VideoDBRepo) UpdateCategory(videoID string, category string) error {
	return r.db.Model(&models.VideoDB{}).Where("video_id = ?", videoID).
		Update("category", category).Error
}

// UpdateLastSync updates the last sync timestamp for a video
func (r *VideoDBRepo) UpdateLastSync(videoID string, syncTime time.Time) error {
	return r.db.Model(&models.VideoDB{}).Where("video_id = ?", videoID).
		Update("last_sync", syncTime).Error
}

// UpsertVideo inserts or updates a video record
func (r *VideoDBRepo) UpsertVideo(video models.VideoDB) error {
	video.LastSync = time.Now()
	return r.db.Where("video_id = ?", video.ID).
		Assign(video).
		FirstOrCreate(&video).Error
}

// DeleteOldVideos deletes videos older than specified time
func (r *VideoDBRepo) DeleteOldVideos(before time.Time) error {
	return r.db.Where("last_sync < ?", before).Delete(&models.VideoDB{}).Error
}

// CountVideosByPlaylist counts videos in each playlist
func (r *VideoDBRepo) CountVideosByPlaylist() ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := r.db.Raw(`
		SELECT playlist_id, COUNT(*) as video_count
		FROM videos
		GROUP BY playlist_id
		ORDER BY video_count DESC
	`).Scan(&results).Error
	return results, err
}