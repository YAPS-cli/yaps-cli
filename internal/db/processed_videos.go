package db

import (
	"fmt"
)

// CreateProcessedVideo creates a new processed video record
func (db *DB) CreateProcessedVideo(sortOperationID int64, videoID string, oldPosition, newPosition int64, status string, quotaCost int, errorMessage string) (*ProcessedVideo, error) {
	query := `
		INSERT INTO processed_videos (
			sort_operation_id, video_id, old_position, new_position,
			status, quota_cost, error_message
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	result, err := db.conn.Exec(
		query,
		sortOperationID, videoID, oldPosition, newPosition, status, quotaCost, errorMessage,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create processed video: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return db.GetProcessedVideo(id)
}

// GetProcessedVideo retrieves a processed video by ID
func (db *DB) GetProcessedVideo(id int64) (*ProcessedVideo, error) {
	query := `
		SELECT id, sort_operation_id, video_id, old_position, new_position,
		       status, quota_cost, error_message, created_at
		FROM processed_videos
		WHERE id = ?
	`

	var pv ProcessedVideo
	err := db.conn.QueryRow(query, id).Scan(
		&pv.ID, &pv.SortOperationID, &pv.VideoID, &pv.OldPosition, &pv.NewPosition,
		&pv.Status, &pv.QuotaCost, &pv.ErrorMessage, &pv.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get processed video: %w", err)
	}

	return &pv, nil
}

// GetProcessedVideosBySortOperation retrieves all processed videos for a sort operation
func (db *DB) GetProcessedVideosBySortOperation(sortOperationID int64) ([]*ProcessedVideo, error) {
	query := `
		SELECT id, sort_operation_id, video_id, old_position, new_position,
		       status, quota_cost, error_message, created_at
		FROM processed_videos
		WHERE sort_operation_id = ?
		ORDER BY created_at ASC
	`

	rows, err := db.conn.Query(query, sortOperationID)
	if err != nil {
		return nil, fmt.Errorf("failed to get processed videos: %w", err)
	}
	defer rows.Close()

	var videos []*ProcessedVideo
	for rows.Next() {
		var pv ProcessedVideo
		err := rows.Scan(
			&pv.ID, &pv.SortOperationID, &pv.VideoID, &pv.OldPosition, &pv.NewPosition,
			&pv.Status, &pv.QuotaCost, &pv.ErrorMessage, &pv.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan processed video: %w", err)
		}
		videos = append(videos, &pv)
	}

	return videos, nil
}

// GetFailedProcessedVideos retrieves all failed processed videos for a sort operation
func (db *DB) GetFailedProcessedVideos(sortOperationID int64) ([]*ProcessedVideo, error) {
	query := `
		SELECT id, sort_operation_id, video_id, old_position, new_position,
		       status, quota_cost, error_message, created_at
		FROM processed_videos
		WHERE sort_operation_id = ? AND status = 'failed'
		ORDER BY created_at ASC
	`

	rows, err := db.conn.Query(query, sortOperationID)
	if err != nil {
		return nil, fmt.Errorf("failed to get failed processed videos: %w", err)
	}
	defer rows.Close()

	var videos []*ProcessedVideo
	for rows.Next() {
		var pv ProcessedVideo
		err := rows.Scan(
			&pv.ID, &pv.SortOperationID, &pv.VideoID, &pv.OldPosition, &pv.NewPosition,
			&pv.Status, &pv.QuotaCost, &pv.ErrorMessage, &pv.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan processed video: %w", err)
		}
		videos = append(videos, &pv)
	}

	return videos, nil
}

// UpdateProcessedVideoStatus updates the status of a processed video
func (db *DB) UpdateProcessedVideoStatus(id int64, status string, quotaCost int, errorMessage string) error {
	query := `
		UPDATE processed_videos
		SET status = ?, quota_cost = ?, error_message = ?
		WHERE id = ?
	`
	_, err := db.conn.Exec(query, status, quotaCost, errorMessage, id)
	if err != nil {
		return fmt.Errorf("failed to update processed video status: %w", err)
	}
	return nil
}

// IsVideoProcessed checks if a video has already been processed in a sort operation
func (db *DB) IsVideoProcessed(sortOperationID int64, videoID string) (bool, error) {
	var count int
	err := db.conn.QueryRow(
		"SELECT COUNT(*) FROM processed_videos WHERE sort_operation_id = ? AND video_id = ?",
		sortOperationID, videoID,
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check if video is processed: %w", err)
	}
	return count > 0, nil
}

// GetProcessedVideoIDs returns a map of video IDs to their new positions for a sort operation
func (db *DB) GetProcessedVideoIDs(sortOperationID int64) (map[string]int64, error) {
	query := `
		SELECT video_id, new_position
		FROM processed_videos
		WHERE sort_operation_id = ? AND status = 'success'
	`

	rows, err := db.conn.Query(query, sortOperationID)
	if err != nil {
		return nil, fmt.Errorf("failed to get processed video IDs: %w", err)
	}
	defer rows.Close()

	result := make(map[string]int64)
	for rows.Next() {
		var videoID string
		var newPosition int64
		if err := rows.Scan(&videoID, &newPosition); err != nil {
			return nil, fmt.Errorf("failed to scan processed video ID: %w", err)
		}
		result[videoID] = newPosition
	}

	return result, nil
}
