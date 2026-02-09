package repo

import (
	"time"

	"yaps-cli/internal/models"
	"yaps-cli/pkg/sqlHelper"

	"gorm.io/gorm"
)

// QuotaRepo provides CRUD operations for quota-related models
type QuotaRepo struct {
	*BaseRepo[models.QuotaEntry]
}

// NewQuotaRepo creates a new quota repository
func NewQuotaRepo(db *gorm.DB) *QuotaRepo {
	return &QuotaRepo{BaseRepo: NewBaseRepo[models.QuotaEntry](db)}
}

// CreateQuotaEntry creates a new quota consumption entry
func (r *QuotaRepo) CreateQuotaEntry(operation, resourceType, resourceID string, cost int, windowID int64) (*models.QuotaEntry, error) {
	entry := &models.QuotaEntry{
		Operation:    operation,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Cost:         cost,
		Timestamp:    time.Now(),
		WindowID:     windowID,
	}
	err := r.db.Create(entry).Error
	return entry, err
}

// FindByWindowID finds quota entries for a specific window
func (r *QuotaRepo) FindByWindowID(windowID int64) ([]models.QuotaEntry, error) {
	var entries []models.QuotaEntry
	err := r.db.Where("window_id = ?", windowID).Find(&entries).Error
	return entries, err
}

// FindByOperationAndType finds quota entries by operation and resource type
func (r *QuotaRepo) FindByOperationAndType(operation, resourceType string) ([]models.QuotaEntry, error) {
	var entries []models.QuotaEntry
	err := r.db.Where("operation = ? AND resource_type = ?", operation, resourceType).Find(&entries).Error
	return entries, err
}

// FindByResourceID finds quota entries for a specific resource
func (r *QuotaRepo) FindByResourceID(resourceType, resourceID string) ([]models.QuotaEntry, error) {
	var entries []models.QuotaEntry
	err := r.db.Where("resource_type = ? AND resource_id = ?", resourceType, resourceID).Find(&entries).Error
	return entries, err
}

// FindByDateRange finds quota entries within a date range
func (r *QuotaRepo) FindByDateRange(startDate, endDate time.Time) ([]models.QuotaEntry, error) {
	var entries []models.QuotaEntry
	filter := sqlHelper.And().
		Gte("timestamp", startDate).
		Lte("timestamp", endDate)

	err := r.db.Model(&models.QuotaEntry{}).Where(filter.Build()).Find(&entries).Error
	return entries, err
}

// GetQuotaUsageByOperation gets quota usage grouped by operation type
func (r *QuotaRepo) GetQuotaUsageByOperation(windowID int64) ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := r.db.Raw(`
		SELECT
			operation,
			SUM(cost) as total_cost,
			COUNT(*) as call_count
		FROM quota_entries
		WHERE window_id = ?
		GROUP BY operation
		ORDER BY total_cost DESC
	`, windowID).Scan(&results).Error
	return results, err
}

// GetQuotaUsageByResource gets quota usage grouped by resource type
func (r *QuotaRepo) GetQuotaUsageByResource(windowID int64) ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := r.db.Raw(`
		SELECT
			resource_type,
			SUM(cost) as total_cost,
			COUNT(*) as call_count
		FROM quota_entries
		WHERE window_id = ?
		GROUP BY resource_type
		ORDER BY total_cost DESC
	`, windowID).Scan(&results).Error
	return results, err
}

// DeleteOldEntries deletes quota entries older than a specified duration
func (r *QuotaRepo) DeleteOldEntries(olderThan time.Duration) error {
	cutoff := time.Now().Add(-olderThan)
	return r.db.Where("timestamp < ?", cutoff).Delete(&models.QuotaEntry{}).Error
}

// QuotaWindowRepo provides CRUD operations for QuotaWindow model
type QuotaWindowRepo struct {
	*BaseRepo[models.QuotaWindow]
}

// NewQuotaWindowRepo creates a new quota window repository
func NewQuotaWindowRepo(db *gorm.DB) *QuotaWindowRepo {
	return &QuotaWindowRepo{BaseRepo: NewBaseRepo[models.QuotaWindow](db)}
}

// FindCurrentWindow finds the current quota window
func (r *QuotaWindowRepo) FindCurrentWindow() (*models.QuotaWindow, error) {
	var window models.QuotaWindow
	err := r.db.Order("window_start DESC").First(&window).Error
	return &window, err
}

// CreateWindow creates a new quota window
func (r *QuotaWindowRepo) CreateWindow(start time.Time) (*models.QuotaWindow, error) {
	window := &models.QuotaWindow{
		WindowStart: start,
	}
	err := r.db.Create(window).Error
	return window, err
}

// UpdateTotalCost updates the total cost for a window
func (r *QuotaWindowRepo) UpdateTotalCost(windowID int64, additionalCost int64) error {
	return r.db.Model(&models.QuotaWindow{}).
		Where("id = ?", windowID).
		Update("total_cost", gorm.Expr("total_cost + ?", additionalCost)).Error
}

// FindWindowsByDateRange finds quota windows within a date range
func (r *QuotaWindowRepo) FindWindowsByDateRange(startDate, endDate time.Time) ([]models.QuotaWindow, error) {
	var windows []models.QuotaWindow
	filter := sqlHelper.And().
		Gte("window_start", startDate).
		Lte("window_start", endDate)

	err := r.db.Model(&models.QuotaWindow{}).Where(filter.Build()).Find(&windows).Error
	return windows, err
}

// DeleteOldWindows deletes old quota windows
func (r *QuotaWindowRepo) DeleteOldWindows(olderThan time.Duration) error {
	cutoff := time.Now().Add(-olderThan)
	return r.db.Where("window_start < ?", cutoff).Delete(&models.QuotaWindow{}).Error
}

// UnavailableVideoRepo provides CRUD operations for UnavailableVideo model
type UnavailableVideoRepo struct {
	*BaseRepo[models.UnavailableVideo]
}

// NewUnavailableVideoRepo creates a new unavailable video repository
func NewUnavailableVideoRepo(db *gorm.DB) *UnavailableVideoRepo {
	return &UnavailableVideoRepo{BaseRepo: NewBaseRepo[models.UnavailableVideo](db)}
}

// FindByVideoID finds unavailable video records
func (r *UnavailableVideoRepo) FindByVideoID(videoID string) ([]models.UnavailableVideo, error) {
	var videos []models.UnavailableVideo
	err := r.db.Where("video_id = ?", videoID).Find(&videos).Error
	return videos, err
}

// FindByReason finds unavailable videos by reason
func (r *UnavailableVideoRepo) FindByReason(reason string, limit int) ([]models.UnavailableVideo, error) {
	var videos []models.UnavailableVideo
	query := r.db.Where("reason = ?", reason).
		Order("first_seen DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&videos).Error
	return videos, err
}

// CreateOrUpdateUnavailableVideo creates or updates an unavailable video record
func (r *UnavailableVideoRepo) CreateOrUpdateUnavailableVideo(videoID, reason string) (*models.UnavailableVideo, error) {
	now := time.Now()
	video := &models.UnavailableVideo{
		VideoID:   videoID,
		Reason:    reason,
		FirstSeen: now,
		LastSeen:  now,
	}

	err := r.db.Where("video_id = ?", videoID).
		Assign(video).
		FirstOrCreate(video).Error

	// Update last_seen if record exists
	if err == nil {
		video.LastSeen = now
		r.db.Save(video)
	}

	return video, err
}

// UpdateLastSeen updates the last seen time for an unavailable video
func (r *UnavailableVideoRepo) UpdateLastSeen(videoID string) error {
	return r.db.Model(&models.UnavailableVideo{}).
		Where("video_id = ?", videoID).
		Update("last_seen", time.Now()).Error
}

// DeleteOldUnavailableVideos deletes unavailable video records older than a specified duration
func (r *UnavailableVideoRepo) DeleteOldUnavailableVideos(olderThan time.Duration) error {
	cutoff := time.Now().Add(-olderThan)
	return r.db.Where("last_seen < ?", cutoff).Delete(&models.UnavailableVideo{}).Error
}

// GetUnavailabilityStatistics gets statistics for unavailable videos
func (r *UnavailableVideoRepo) GetUnavailabilityStatistics() (*map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total unavailable videos
	var total int64
	r.db.Model(&models.UnavailableVideo{}).Count(&total)
	stats["total_unavailable"] = total

	// Reasons distribution
	var reasons []struct {
		Reason string
		Count  int
	}

	err := r.db.Model(&models.UnavailableVideo{}).
		Select("reason, COUNT(*) as count").
		Group("reason").
		Scan(&reasons).Error
	if err != nil {
		return nil, err
	}

	reasonMap := make(map[string]int)
	for _, reason := range reasons {
		reasonMap[reason.Reason] = reason.Count
	}
	stats["reasons"] = reasonMap

	// Still unavailable (last_seen < 24h ago)
	var stillUnavailable int64
	r.db.Model(&models.UnavailableVideo{}).
		Where("last_seen > ?", time.Now().Add(-24*time.Hour)).
		Count(&stillUnavailable)
	stats["still_unavailable"] = stillUnavailable

	return &stats, nil
}
