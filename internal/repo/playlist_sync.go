package repo

import (
	"time"

	"yaps-cli/internal/models"
	"yaps-cli/pkg/sqlHelper"

	"gorm.io/gorm"
)

// PlaylistSyncRepo provides CRUD operations for playlist sync functionality
type PlaylistSyncRepo struct {
	*BaseRepo[models.SyncOperation]
}

// NewPlaylistSyncRepo creates a new playlist sync repository
func NewPlaylistSyncRepo(db *gorm.DB) *PlaylistSyncRepo {
	return &PlaylistSyncRepo{BaseRepo: NewBaseRepo[models.SyncOperation](db)}
}

// CreateOperation creates a new sync operation
func (r *PlaylistSyncRepo) CreateOperation(playlistID int64, operationType string) (*models.SyncOperation, error) {
	operation := &models.SyncOperation{
		PlaylistID:    playlistID,
		OperationType: operationType,
		Status:        "pending",
		StartedAt:     time.Now(),
	}
	err := r.db.Create(operation).Error
	return operation, err
}

// FindByPlaylistID finds sync operations for a specific playlist
func (r *PlaylistSyncRepo) FindByPlaylistID(playlistID int64, limit int) ([]models.SyncOperation, error) {
	var operations []models.SyncOperation
	query := r.db.Where("playlist_id = ?", playlistID).
		Order("started_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&operations).Error
	return operations, err
}

// FindByStatus finds sync operations by status
func (r *PlaylistSyncRepo) FindByStatus(status string, limit int) ([]models.SyncOperation, error) {
	var operations []models.SyncOperation
	query := r.db.Where("status = ?", status).
		Order("started_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&operations).Error
	return operations, err
}

// FindCompleted finds completed sync operations
func (r *PlaylistSyncRepo) FindCompleted(limit int) ([]models.SyncOperation, error) {
	return r.FindByStatus("completed", limit)
}

// FindInProgress finds sync operations in progress
func (r *PlaylistSyncRepo) FindInProgress() ([]models.SyncOperation, error) {
	var operations []models.SyncOperation
	err := r.db.Where("status = ?", "in_progress").Find(&operations).Error
	return operations, err
}

// UpdateOperation updates a sync operation
func (r *PlaylistSyncRepo) UpdateOperation(operationID int64, updates map[string]interface{}) error {
	return r.db.Model(&models.SyncOperation{}).
		Where("id = ?", operationID).
		Updates(updates).Error
}

// UpdateStatus updates the status of a sync operation
func (r *PlaylistSyncRepo) UpdateStatus(operationID int64, status string) error {
	now := time.Now()
	updates := map[string]interface{}{"status": status}

	if status == "completed" || status == "failed" {
		updates["completed_at"] = now
	}

	return r.UpdateOperation(operationID, updates)
}

// UpdateProgress updates the progress of a sync operation
func (r *PlaylistSyncRepo) UpdateProgress(operationID int64, processed, added, updated, quotaUsed int) error {
	updates := map[string]interface{}{
		"videos_processed": processed,
		"videos_added":     added,
		"videos_updated":   updated,
		"quota_used":       quotaUsed,
	}
	return r.UpdateOperation(operationID, updates)
}

// MarkCompleted marks a sync operation as completed
func (r *PlaylistSyncRepo) MarkCompleted(operationID int64, processed, added, updated, quotaUsed int) error {
	return r.UpdateOperation(operationID, map[string]interface{}{
		"videos_processed": processed,
		"videos_added":     added,
		"videos_updated":   updated,
		"quota_used":       quotaUsed,
		"completed_at":     time.Now(),
		"status":           "completed",
	})
}

// MarkFailed marks a sync operation as failed
func (r *PlaylistSyncRepo) MarkFailed(operationID int64, errorMessage string) error {
	return r.UpdateOperation(operationID, map[string]interface{}{
		"status":        "failed",
		"completed_at":  time.Now(),
		"error_message": errorMessage,
	})
}

// FindRecentOperations finds recent sync operations
func (r *PlaylistSyncRepo) FindRecentOperations(limit int) ([]models.SyncOperation, error) {
	var operations []models.SyncOperation
	err := r.db.Order("started_at DESC").
		Limit(limit).
		Find(&operations).Error
	return operations, err
}

// FindOperationsByDateRange finds sync operations within a date range
func (r *PlaylistSyncRepo) FindOperationsByDateRange(startDate, endDate time.Time) ([]models.SyncOperation, error) {
	var operations []models.SyncOperation
	filter := sqlHelper.And().
		Gte("started_at", startDate).
		Lte("started_at", endDate)

	err := r.db.Model(&models.SyncOperation{}).
		Where(filter.Build()).
		Find(&operations).Error
	return operations, err
}

// DeleteCompletedOperations deletes completed operations older than a specified time
func (r *PlaylistSyncRepo) DeleteCompletedOperations(olderThan time.Duration) error {
	cutoff := time.Now().Add(-olderThan)
	return r.db.Where("status = ? AND completed_at < ?", "completed", cutoff).
		Delete(&models.SyncOperation{}).Error
}

// GetStatistics gets statistics for sync operations
func (r *PlaylistSyncRepo) GetStatistics() (*map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total operations
	var totalOps int64
	r.db.Model(&models.SyncOperation{}).Count(&totalOps)
	stats["total_operations"] = totalOps

	// Completed operations
	var completedOps int64
	r.db.Model(&models.SyncOperation{}).Where("status = ?", "completed").Count(&completedOps)
	stats["completed_operations"] = completedOps

	// Failed operations
	var failedOps int64
	r.db.Model(&models.SyncOperation{}).Where("status = ?", "failed").Count(&failedOps)
	stats["failed_operations"] = failedOps

	// Operations in progress
	var inProgressOps int64
	r.db.Model(&models.SyncOperation{}).Where("status = ?", "in_progress").Count(&inProgressOps)
	stats["in_progress_operations"] = inProgressOps

	// Total quota used
	var totalQuota int64
	r.db.Model(&models.SyncOperation{}).Select("COALESCE(SUM(quota_used), 0)").Scan(&totalQuota)
	stats["total_quota_used"] = totalQuota

	return &stats, nil
}
