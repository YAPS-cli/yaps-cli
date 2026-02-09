package repo

import (
	"time"

	"yaps-cli/internal/models"
	"yaps-cli/pkg/sqlHelper"

	"gorm.io/gorm"
)

// CachedVideoInfoRepo provides CRUD operations for CachedVideoInfo model
type CachedVideoInfoRepo struct {
	*BaseRepo[models.CachedVideoInfo]
}

// NewCachedVideoInfoRepo creates a new cached video info repository
func NewCachedVideoInfoRepo(db *gorm.DB) *CachedVideoInfoRepo {
	return &CachedVideoInfoRepo{BaseRepo: NewBaseRepo[models.CachedVideoInfo](db)}
}

// FindByID finds cached video info by video ID
func (r *CachedVideoInfoRepo) FindByID(videoID string) (*models.CachedVideoInfo, error) {
	var video models.CachedVideoInfo
	err := r.db.Where("video_id = ?", videoID).First(&video).Error
	if err != nil {
		return nil, err
	}
	return &video, nil
}

// FindByViewCountRange finds cached videos within a view count range
func (r *CachedVideoInfoRepo) FindByViewCountRange(min, max int64) ([]models.CachedVideoInfo, error) {
	var videos []models.CachedVideoInfo
	filter := sqlHelper.And().
		Gte("view_count", min).
		Lte("view_count", max)

	err := r.db.Model(&models.CachedVideoInfo{}).Where(filter.Build()).Find(&videos).Error
	return videos, err
}

// FindByTitle finds cached videos by title (with LIKE)
func (r *CachedVideoInfoRepo) FindByTitle(title string, limit int) ([]models.CachedVideoInfo, error) {
	var videos []models.CachedVideoInfo
	query := r.db.Where("title LIKE ?", "%"+title+"%")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&videos).Error
	return videos, err
}

// FindUpdatedAfter finds cached videos updated after a specific time
func (r *CachedVideoInfoRepo) FindUpdatedAfter(after time.Time, limit int) ([]models.CachedVideoInfo, error) {
	var videos []models.CachedVideoInfo
	query := r.db.Where("updated_at > ?", after).
		Order("updated_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&videos).Error
	return videos, err
}

// FindStale finds cached videos that haven't been updated for a specified duration
func (r *CachedVideoInfoRepo) FindStale(maxAge time.Duration, limit int) ([]models.CachedVideoInfo, error) {
	var videos []models.CachedVideoInfo
	cutoff := time.Now().Add(-maxAge)

	query := r.db.Where("updated_at < ?", cutoff).
		Order("updated_at ASC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&videos).Error
	return videos, err
}

// UpdateViewCount updates the view count for a cached video
func (r *CachedVideoInfoRepo) UpdateViewCount(videoID string, viewCount int64) error {
	return r.db.Model(&models.CachedVideoInfo{}).
		Where("video_id = ?", videoID).
		Updates(map[string]interface{}{
			"view_count": viewCount,
			"updated_at": time.Now(),
		}).Error
}

// UpdateInfo updates cached video information
func (r *CachedVideoInfoRepo) UpdateInfo(videoID, title, description string, viewCount int64) error {
	return r.db.Model(&models.CachedVideoInfo{}).
		Where("video_id = ?", videoID).
		Updates(map[string]interface{}{
			"title":       title,
			"description": description,
			"view_count":  viewCount,
			"updated_at":  time.Now(),
		}).Error
}

// UpdateTitle updates the title of a cached video
func (r *CachedVideoInfoRepo) UpdateTitle(videoID string, title string) error {
	return r.db.Model(&models.CachedVideoInfo{}).
		Where("video_id = ?", videoID).
		Updates(map[string]interface{}{
			"title":      title,
			"updated_at": time.Now(),
		}).Error
}

// BulkUpdateViewCount updates view counts for multiple videos
func (r *CachedVideoInfoRepo) BulkUpdateViewCount(updates map[string]int64) error {
	if len(updates) == 0 {
		return nil
	}

	// Create a temporary table for the updates
	// This is a simplified approach - in production you might want to use CASE statements or multiple queries
	for videoID, viewCount := range updates {
		err := r.UpdateViewCount(videoID, viewCount)
		if err != nil {
			return err
		}
	}

	return nil
}

// DeleteOldRecords deletes cached video info older than a specified duration
func (r *CachedVideoInfoRepo) DeleteOldRecords(olderThan time.Duration) error {
	cutoff := time.Now().Add(-olderThan)
	return r.db.Where("updated_at < ?", cutoff).Delete(&models.CachedVideoInfo{}).Error
}

// GetStatistics gets statistics for cached videos
func (r *CachedVideoInfoRepo) GetStatistics() (*map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total cached videos
	var total int64
	r.db.Model(&models.CachedVideoInfo{}).Count(&total)
	stats["total_videos"] = total

	// Average view count
	var avgViews int64
	r.db.Model(&models.CachedVideoInfo{}).
		Select("AVG(view_count)").
		Scan(&avgViews)
	stats["average_views"] = avgViews

	// Max view count
	var maxViews int64
	r.db.Model(&models.CachedVideoInfo{}).
		Select("MAX(view_count)").
		Scan(&maxViews)
	stats["max_views"] = maxViews

	// Min view count
	var minViews int64
	r.db.Model(&models.CachedVideoInfo{}).
		Select("MIN(view_count)").
		Scan(&minViews)
	stats["min_views"] = minViews

	// Updated in last 24 hours
	var recentCount int64
	r.db.Model(&models.CachedVideoInfo{}).
		Where("updated_at > ?", time.Now().Add(-24*time.Hour)).
		Count(&recentCount)
	stats["updated_last_24h"] = recentCount

	return &stats, nil
}

// FindTopVideos finds videos with highest view count
func (r *CachedVideoInfoRepo) FindTopVideos(limit int) ([]models.CachedVideoInfo, error) {
	var videos []models.CachedVideoInfo
	err := r.db.Order("view_count DESC").
		Limit(limit).
		Find(&videos).Error
	return videos, err
}

// FindOldest finds the oldest cached video records
func (r *CachedVideoInfoRepo) FindOldest(limit int) ([]models.CachedVideoInfo, error) {
	var videos []models.CachedVideoInfo
	err := r.db.Order("updated_at ASC").
		Limit(limit).
		Find(&videos).Error
	return videos, err
}

// Upsert updates or inserts a cached video record
func (r *CachedVideoInfoRepo) Upsert(videoID, title, description string, viewCount int64) (*models.CachedVideoInfo, error) {
	now := time.Now()
	video := &models.CachedVideoInfo{
		VideoID:     videoID,
		Title:       title,
		Description: description,
		ViewCount:   viewCount,
		UpdatedAt:   now,
	}

	err := r.db.Where("video_id = ?", videoID).
		Assign(video).
		FirstOrCreate(video).Error

	return video, err
}
