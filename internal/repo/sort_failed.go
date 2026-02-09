package repo

import (
	"time"

	"yaps-cli/internal/models"

	"yaps-cli/pkg/sqlHelper"

	"gorm.io/gorm"
)

// FailedVideoRepo provides CRUD operations for FailedVideo model
type FailedVideoRepo struct {
	*BaseRepo[models.FailedVideo]
}

// NewFailedVideoRepo creates a new failed video repository
func NewFailedVideoRepo(db *gorm.DB) *FailedVideoRepo {
	return &FailedVideoRepo{BaseRepo: NewBaseRepo[models.FailedVideo](db)}
}

// FindBySortOperationID finds all failed videos for a sort operation
func (r *FailedVideoRepo) FindBySortOperationID(sortOperationID int64) ([]models.FailedVideo, error) {
	var videos []models.FailedVideo
	err := r.db.Where("sort_operation_id = ?", sortOperationID).Find(&videos).Error
	return videos, err
}

// FindByVideoID finds failed videos by video ID
func (r *FailedVideoRepo) FindByVideoID(videoID string) ([]models.FailedVideo, error) {
	var videos []models.FailedVideo
	err := r.db.Where("video_id = ?", videoID).Find(&videos).Error
	return videos, err
}

// FindByFailureReason finds failed videos by failure reason
func (r *FailedVideoRepo) FindByFailureReason(reason string, limit int) ([]models.FailedVideo, error) {
	var videos []models.FailedVideo
	query := r.db.Where("failure_reason = ?", reason).
		Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&videos).Error
	return videos, err
}

// CreateFailedVideo creates a new failed video record
func (r *FailedVideoRepo) CreateFailedVideo(sortOperationID int64, videoID string, failureReason string) (*models.FailedVideo, error) {
	failed := &models.FailedVideo{
		SortOperationID: sortOperationID,
		VideoID:         videoID,
		FailureReason:   failureReason,
		Attempts:        1,
	}
	err := r.db.Create(failed).Error
	return failed, err
}

// IncrementAttempts increments the attempts count for a failed video
func (r *FailedVideoRepo) IncrementAttempts(sortOperationID int64, videoID string) error {
	return r.db.Model(&models.FailedVideo{}).
		Where("sort_operation_id = ? AND video_id = ?", sortOperationID, videoID).
		Update("attempts", gorm.Expr("attempts + 1")).Error
}

// FindRetryableVideos finds failed videos that can be retried
func (r *FailedVideoRepo) FindRetryableVideos(maxAttempts int) ([]models.FailedVideo, error) {
	var videos []models.FailedVideo
	err := r.db.Where("attempts < ?", maxAttempts).Find(&videos).Error
	return videos, err
}

// DeleteByOperation deletes all failed videos for a sort operation
func (r *FailedVideoRepo) DeleteByOperation(sortOperationID int64) error {
	return r.db.Where("sort_operation_id = ?", sortOperationID).Delete(&models.FailedVideo{}).Error
}

// DeleteByVideoID deletes failed videos by video ID
func (r *FailedVideoRepo) DeleteByVideoID(videoID string) error {
	return r.db.Where("video_id = ?", videoID).Delete(&models.FailedVideo{}).Error
}

// GetFailureStatistics gets failure statistics for a sort operation
func (r *FailedVideoRepo) GetFailureStatistics(sortOperationID int64) (*map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total failed videos
	var totalFailed int64
	r.db.Model(&models.FailedVideo{}).
		Where("sort_operation_id = ?", sortOperationID).
		Count(&totalFailed)
	stats["total_failed"] = totalFailed

	// Failure reasons distribution
	var reasons []struct {
		Reason string
		Count  int
	}

	err := r.db.Model(&models.FailedVideo{}).
		Select("failure_reason, COUNT(*) as count").
		Where("sort_operation_id = ?", sortOperationID).
		Group("failure_reason").
		Scan(&reasons).Error
	if err != nil {
		return nil, err
	}

	reasonMap := make(map[string]int)
	for _, reason := range reasons {
		reasonMap[reason.Reason] = reason.Count
	}
	stats["failure_reasons"] = reasonMap

	// Average attempts
	var avgAttempts float64
	r.db.Model(&models.FailedVideo{}).
		Select("AVG(attempts)").
		Where("sort_operation_id = ?", sortOperationID).
		Scan(&avgAttempts)
	stats["average_attempts"] = avgAttempts

	return &stats, nil
}

// FindRecentFailures finds recent failed videos
func (r *FailedVideoRepo) FindRecentFailures(limit int) ([]models.FailedVideo, error) {
	var videos []models.FailedVideo
	err := r.db.Order("created_at DESC").
		Limit(limit).
		Find(&videos).Error
	return videos, err
}

// FindFailuresByDateRange finds failed videos within a date range
func (r *FailedVideoRepo) FindFailuresByDateRange(startDate, endDate time.Time) ([]models.FailedVideo, error) {
	var videos []models.FailedVideo
	filter := sqlHelper.And().
		Gte("created_at", startDate).
		Lte("created_at", endDate)

	err := r.db.Model(&models.FailedVideo{}).
		Where(filter.Build()).
		Find(&videos).Error
	return videos, err
}

// ClearOldFailures deletes failed videos older than a specified duration
func (r *FailedVideoRepo) ClearOldFailures(olderThan time.Duration) error {
	cutoff := time.Now().Add(-olderThan)
	return r.db.Where("created_at < ?", cutoff).Delete(&models.FailedVideo{}).Error
}

// GetRetryCount gets the count of failed videos that can be retried
func (r *FailedVideoRepo) GetRetryCount(maxAttempts int) (int64, error) {
	var count int64
	err := r.db.Model(&models.FailedVideo{}).
		Where("attempts < ?", maxAttempts).
		Count(&count).Error
	return count, err
}
