package repo

import (
	"time"

	"yaps-cli/pkg/sqlHelper"

	"yaps-cli/internal/models"

	"gorm.io/gorm"
)

// SortRepo provides CRUD operations for SortOperation model
type SortRepo struct {
	*BaseRepo[models.SortOperation]
}

// NewSortRepo creates a new sort repository
func NewSortRepo(db *gorm.DB) *SortRepo {
	return &SortRepo{BaseRepo: NewBaseRepo[models.SortOperation](db)}
}

// CreateSortOperation creates a new sort operation
func (r *SortRepo) CreateSortOperation(playlistID, playlistName, criterion string, ascending bool) (*models.SortOperation, error) {
	operation := &models.SortOperation{
		PlaylistID:   playlistID,
		PlaylistName: playlistName,
		Criterion:    criterion,
		Ascending:    ascending,
		Status:       "pending",
		StartedAt:    time.Now(),
	}
	err := r.db.Create(operation).Error
	return operation, err
}

// FindByPlaylistID finds sort operations for a specific playlist
func (r *SortRepo) FindByPlaylistID(playlistID string, limit int) ([]models.SortOperation, error) {
	var operations []models.SortOperation
	query := r.db.Where("playlist_id = ?", playlistID).
		Order("started_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&operations).Error
	return operations, err
}

// FindByStatus finds sort operations by status
func (r *SortRepo) FindByStatus(status string, limit int) ([]models.SortOperation, error) {
	var operations []models.SortOperation
	query := r.db.Where("status = ?", status).
		Order("started_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&operations).Error
	return operations, err
}

// FindByCriterion finds sort operations by criterion
func (r *SortRepo) FindByCriterion(criterion string) ([]models.SortOperation, error) {
	var operations []models.SortOperation
	err := r.db.Where("criterion = ?", criterion).Find(&operations).Error
	return operations, err
}

// FindRecentOperations finds recent sort operations
func (r *SortRepo) FindRecentOperations(limit int) ([]models.SortOperation, error) {
	var operations []models.SortOperation
	err := r.db.Order("started_at DESC").
		Limit(limit).
		Find(&operations).Error
	return operations, err
}

// UpdateStatus updates the status of a sort operation
func (r *SortRepo) UpdateStatus(operationID int64, status string) error {
	updates := map[string]interface{}{"status": status}
	if status == "completed" || status == "failed" {
		updates["completed_at"] = time.Now()
	}
	return r.db.Model(&models.SortOperation{}).
		Where("id = ?", operationID).
		Updates(updates).Error
}

// UpdateProgress updates the progress of a sort operation
func (r *SortRepo) UpdateProgress(operationID int64, totalVideos int) error {
	return r.db.Model(&models.SortOperation{}).
		Where("id = ?", operationID).
		Update("total_videos", totalVideos).Error
}

// MarkCompleted marks a sort operation as completed
func (r *SortRepo) MarkCompleted(operationID int64) error {
	return r.UpdateStatus(operationID, "completed")
}

// MarkFailed marks a sort operation as failed
func (r *SortRepo) MarkFailed(operationID int64, errorMessage string) error {
	return r.db.Model(&models.SortOperation{}).
		Where("id = ?", operationID).
		Updates(map[string]interface{}{
			"status":        "failed",
			"completed_at":  time.Now(),
			"error_message": errorMessage,
		}).Error
}

// FindOperationsByDateRange finds sort operations within a date range
func (r *SortRepo) FindOperationsByDateRange(startDate, endDate time.Time) ([]models.SortOperation, error) {
	var operations []models.SortOperation
	filter := sqlHelper.And().
		Gte("started_at", startDate).
		Lte("started_at", endDate)

	err := r.db.Model(&models.SortOperation{}).
		Where(filter.Build()).
		Find(&operations).Error
	return operations, err
}

// GetStatistics gets statistics for sort operations
func (r *SortRepo) GetStatistics() (*map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total operations
	var totalOps int64
	r.db.Model(&models.SortOperation{}).Count(&totalOps)
	stats["total_operations"] = totalOps

	// Completed operations
	var completedOps int64
	r.db.Model(&models.SortOperation{}).Where("status = ?", "completed").Count(&completedOps)
	stats["completed_operations"] = completedOps

	// Failed operations
	var failedOps int64
	r.db.Model(&models.SortOperation{}).Where("status = ?", "failed").Count(&failedOps)
	stats["failed_operations"] = failedOps

	// Operations in progress
	var inProgressOps int64
	r.db.Model(&models.SortOperation{}).Where("status = ?", "in_progress").Count(&inProgressOps)
	stats["in_progress_operations"] = inProgressOps

	// Average videos per operation
	var avgVideos float64
	r.db.Model(&models.SortOperation{}).
		Select("AVG(total_videos)").
		Scan(&avgVideos)
	stats["average_videos_per_operation"] = avgVideos

	// Success rate
	if totalOps > 0 {
		stats["success_rate"] = float64(completedOps) / float64(totalOps) * 100
	} else {
		stats["success_rate"] = 0
	}

	return &stats, nil
}

// DeleteCompletedOperations deletes completed operations older than a specified time
func (r *SortRepo) DeleteCompletedOperations(olderThan time.Duration) error {
	cutoff := time.Now().Add(-olderThan)
	return r.db.Where("status = ? AND completed_at < ?", "completed", cutoff).
		Delete(&models.SortOperation{}).Error
}

// FindOperationsByCriterion finds operations sorted by criterion
func (r *SortRepo) FindOperationsByCriterion(criterion string, limit int) ([]models.SortOperation, error) {
	var operations []models.SortOperation
	query := r.db.Where("criterion = ?", criterion).
		Order("started_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&operations).Error
	return operations, err
}
