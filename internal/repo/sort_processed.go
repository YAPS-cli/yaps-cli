package repo

import (
	"yaps-cli/internal/models"

	"gorm.io/gorm"
)

// ProcessedVideoRepo provides CRUD operations for ProcessedVideo model
type ProcessedVideoRepo struct {
	*BaseRepo[models.ProcessedVideo]
}

// NewProcessedVideoRepo creates a new processed video repository
func NewProcessedVideoRepo(db *gorm.DB) *ProcessedVideoRepo {
	return &ProcessedVideoRepo{BaseRepo: NewBaseRepo[models.ProcessedVideo](db)}
}

// FindBySortOperationID finds all processed videos for a sort operation
func (r *ProcessedVideoRepo) FindBySortOperationID(sortOperationID int64, limit int) ([]models.ProcessedVideo, error) {
	var videos []models.ProcessedVideo
	query := r.db.Where("sort_operation_id = ?", sortOperationID).
		Order("id ASC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&videos).Error
	return videos, err
}

// FindByStatus finds processed videos by status
func (r *ProcessedVideoRepo) FindByStatus(status string, sortOperationID int64) ([]models.ProcessedVideo, error) {
	var videos []models.ProcessedVideo
	query := r.db.Model(&models.ProcessedVideo{})

	if sortOperationID > 0 {
		query = query.Where("sort_operation_id = ?", sortOperationID)
	}

	err := query.Where("status = ?", status).Find(&videos).Error
	return videos, err
}

// FindByVideoID finds processed videos by video ID
func (r *ProcessedVideoRepo) FindByVideoID(videoID string) ([]models.ProcessedVideo, error) {
	var videos []models.ProcessedVideo
	err := r.db.Where("video_id = ?", videoID).Find(&videos).Error
	return videos, err
}

// FindSuccessful finds all successful processed videos
func (r *ProcessedVideoRepo) FindSuccessful(sortOperationID int64) ([]models.ProcessedVideo, error) {
	return r.FindByStatus("success", sortOperationID)
}

// FindFailed finds all failed processed videos
func (r *ProcessedVideoRepo) FindFailed(sortOperationID int64) ([]models.ProcessedVideo, error) {
	return r.FindByStatus("failed", sortOperationID)
}

// CreateProcessedVideo creates a new processed video record
func (r *ProcessedVideoRepo) CreateProcessedVideo(sortOperationID int64, videoID string, oldPosition, newPosition int64, quotaCost int) (*models.ProcessedVideo, error) {
	processed := &models.ProcessedVideo{
		SortOperationID: sortOperationID,
		VideoID:         videoID,
		OldPosition:     oldPosition,
		NewPosition:     newPosition,
		Status:          "success",
		QuotaCost:       quotaCost,
	}
	err := r.db.Create(processed).Error
	return processed, err
}

// MarkAsFailed marks a video processing as failed
func (r *ProcessedVideoRepo) MarkAsFailed(sortOperationID int64, videoID string, errorMessage string) error {
	return r.db.Model(&models.ProcessedVideo{}).
		Where("sort_operation_id = ? AND video_id = ?", sortOperationID, videoID).
		Updates(map[string]interface{}{
			"status":        "failed",
			"error_message": errorMessage,
		}).Error
}

// UpdatePositions updates the positions of a processed video
func (r *ProcessedVideoRepo) UpdatePositions(sortOperationID int64, videoID string, oldPosition, newPosition int64) error {
	return r.db.Model(&models.ProcessedVideo{}).
		Where("sort_operation_id = ? AND video_id = ?", sortOperationID, videoID).
		Updates(map[string]interface{}{
			"old_position": oldPosition,
			"new_position": newPosition,
		}).Error
}

// GetQuotaUsageForOperation gets the total quota used for a sort operation
func (r *ProcessedVideoRepo) GetQuotaUsageForOperation(sortOperationID int64) (int, error) {
	var total int
	err := r.db.Model(&models.ProcessedVideo{}).
		Select("COALESCE(SUM(quota_cost), 0)").
		Where("sort_operation_id = ? AND status = ?", sortOperationID, "success").
		Scan(&total).Error
	return total, err
}

// GetVideoCountByStatus gets the count of videos by status for an operation
func (r *ProcessedVideoRepo) GetVideoCountByStatus(sortOperationID int64) (map[string]int, error) {
	var results []struct {
		Status string
		Count  int
	}

	err := r.db.Model(&models.ProcessedVideo{}).
		Select("status, COUNT(*) as count").
		Where("sort_operation_id = ?", sortOperationID).
		Group("status").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	countMap := make(map[string]int)
	for _, result := range results {
		countMap[result.Status] = result.Count
	}

	return countMap, nil
}

// FindVideosWithPositionChanges finds videos that changed position
func (r *ProcessedVideoRepo) FindVideosWithPositionChanges(sortOperationID int64) ([]models.ProcessedVideo, error) {
	var videos []models.ProcessedVideo
	err := r.db.Where("sort_operation_id = ? AND old_position != new_position", sortOperationID).
		Find(&videos).Error
	return videos, err
}

// GetAverageQuotaPerVideo gets the average quota cost per successful video
func (r *ProcessedVideoRepo) GetAverageQuotaPerVideo(sortOperationID int64) (float64, error) {
	var avg float64
	err := r.db.Model(&models.ProcessedVideo{}).
		Select("AVG(quota_cost)").
		Where("sort_operation_id = ? AND status = ?", sortOperationID, "success").
		Scan(&avg).Error
	return avg, err
}

// DeleteByOperation deletes all processed videos for a sort operation
func (r *ProcessedVideoRepo) DeleteByOperation(sortOperationID int64) error {
	return r.db.Where("sort_operation_id = ?", sortOperationID).Delete(&models.ProcessedVideo{}).Error
}

// GetOldestProcessedVideos finds the oldest processed videos
func (r *ProcessedVideoRepo) GetOldestProcessedVideos(limit int) ([]models.ProcessedVideo, error) {
	var videos []models.ProcessedVideo
	err := r.db.Order("created_at ASC").
		Limit(limit).
		Find(&videos).Error
	return videos, err
}
