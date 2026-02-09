package repo

import (
	"encoding/json"
	"time"

	"yaps-cli/internal/models"
	"yaps-cli/pkg/sqlHelper"

	"gorm.io/gorm"
)

// VideoRepo provides CRUD operations for Video model
type VideoRepo struct {
	*BaseRepo[models.Video]
}

// NewVideoRepo creates a new video repository
func NewVideoRepo(db *gorm.DB) *VideoRepo {
	return &VideoRepo{BaseRepo: NewBaseRepo[models.Video](db)}
}

// FindByID finds a video by YouTube video ID
func (r *VideoRepo) FindByID(videoID string) (*models.Video, error) {
	var video models.Video
	err := r.db.Where("video_id = ?", videoID).First(&video).Error
	if err != nil {
		return nil, err
	}
	return &video, nil
}

// FindByPlaylistID finds all videos in a specific playlist
func (r *VideoRepo) FindByPlaylistID(playlistID int64, orderField string, ascending bool) ([]models.Video, error) {
	var videos []models.Video
	query := r.db.Where("playlist_id = ?", playlistID).
		Order(orderField + " " + getSortDirection(ascending))
	err := query.Find(&videos).Error
	return videos, err
}

// FindByPlaylistIDString finds all videos in a specific playlist by YouTube playlist ID
func (r *VideoRepo) FindByPlaylistIDString(playlistID string) ([]models.Video, error) {
	var videos []models.Video
	err := r.db.Joins("JOIN playlists ON videos.playlist_id = playlists.id").
		Where("playlists.playlist_id = ?", playlistID).
		Find(&videos).Error
	return videos, err
}

// FindByCategory finds videos by category
func (r *VideoRepo) FindByCategory(category string) ([]models.Video, error) {
	var videos []models.Video
	filter := sqlHelper.And().
		Eq("category", category)
	err := r.db.Model(&models.Video{}).Where(filter.Build()).Find(&videos).Error
	return videos, err
}

// FindByChannelID finds videos by channel ID
func (r *VideoRepo) FindByChannelID(channelID string) ([]models.Video, error) {
	var videos []models.Video
	err := r.db.Where("channel_id = ?", channelID).Find(&videos).Error
	return videos, err
}

// FindByViewCountRange finds videos within a specific view count range
func (r *VideoRepo) FindByViewCountRange(min, max int64) ([]models.Video, error) {
	var videos []models.Video
	filter := sqlHelper.And().
		Gte("view_count", min).
		Lte("view_count", max)

	err := r.db.Model(&models.Video{}).Where(filter.Build()).Find(&videos).Error
	return videos, err
}

// FindPublishedAfter finds videos published after a specific time
func (r *VideoRepo) FindPublishedAfter(after time.Time) ([]models.Video, error) {
	var videos []models.Video
	filter := sqlHelper.And().Gt("published_at", after)
	err := r.db.Model(&models.Video{}).Where(filter.Build()).Find(&videos).Error
	return videos, err
}

// UpdateViewCount updates the view count for a video
func (r *VideoRepo) UpdateViewCount(videoID string, viewCount int64) error {
	return r.db.Model(&models.Video{}).Where("video_id = ?", videoID).
		Update("view_count", viewCount).Error
}

// UpdateMetadata updates video metadata (title, description, etc.)
func (r *VideoRepo) UpdateMetadata(videoID string, title, description, category string, tags []string) error {
	tagsJSON, _ := json.Marshal(tags)
	return r.db.Model(&models.Video{}).Where("video_id = ?", videoID).
		Updates(map[string]interface{}{
			"title":       title,
			"description": description,
			"category":    category,
			"tags":        string(tagsJSON),
			"last_sync":   time.Now(),
		}).Error
}

// UpdateLastSync updates the last sync timestamp for a video
func (r *VideoRepo) UpdateLastSync(videoID string, syncTime time.Time) error {
	return r.db.Model(&models.Video{}).Where("video_id = ?", videoID).
		Update("last_sync", syncTime).Error
}

// DeleteByPlaylistID deletes all videos in a specific playlist
func (r *VideoRepo) DeleteByPlaylistID(playlistID int64) error {
	return r.db.Where("playlist_id = ?", playlistID).Delete(&models.Video{}).Error
}

// DeleteByPlaylistIDString deletes all videos in a specific playlist by YouTube playlist ID
func (r *VideoRepo) DeleteByPlaylistIDString(playlistID string) error {
	return r.db.Joins("JOIN playlists ON videos.playlist_id = playlists.id").
		Where("playlists.playlist_id = ?", playlistID).
		Delete(&models.Video{}).Error
}

// FindDuplicates finds duplicate videos (same video ID in multiple playlists)
func (r *VideoRepo) FindDuplicates() ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := r.db.Raw(`
		SELECT video_id, COUNT(*) as duplicate_count
		FROM videos
		GROUP BY video_id
		HAVING COUNT(*) > 1
	`).Scan(&results).Error
	return results, err
}

// GetPlaylistVideoCount gets the count of videos in a specific playlist
func (r *VideoRepo) GetPlaylistVideoCount(playlistID int64) (int64, error) {
	var count int64
	err := r.db.Model(&models.Video{}).Where("playlist_id = ?", playlistID).Count(&count).Error
	return count, err
}

// FindAllWithPagination finds videos with pagination
func (r *VideoRepo) FindAllWithPagination(page, pageSize int, filter *sqlHelper.Filter) ([]models.Video, int64, error) {
	var videos []models.Video
	query := r.db.Model(&models.Video{})

	if filter != nil {
		query = filter.Apply(query)
	}

	var total int64
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Find(&videos).Error

	return videos, total, err
}

// helper function to get sort direction
func getSortDirection(ascending bool) string {
	if ascending {
		return "ASC"
	}
	return "DESC"
}
