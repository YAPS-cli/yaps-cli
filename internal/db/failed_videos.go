package db

import (
	"fmt"
)

// CreateFailedVideo creates a new failed video record
func (db *DB) CreateFailedVideo(sortOperationID int64, videoID, failureReason string) (*FailedVideo, error) {
	query := `
		INSERT INTO failed_videos (
			sort_operation_id, video_id, failure_reason, attempts
		) VALUES (?, ?, ?, 1)
	`

	result, err := db.conn.Exec(query, sortOperationID, videoID, failureReason)
	if err != nil {
		return nil, fmt.Errorf("failed to create failed video: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return db.GetFailedVideo(id)
}

// GetFailedVideo retrieves a failed video by ID
func (db *DB) GetFailedVideo(id int64) (*FailedVideo, error) {
	query := `
		SELECT id, sort_operation_id, video_id, failure_reason, attempts, created_at, updated_at
		FROM failed_videos
		WHERE id = ?
	`

	var fv FailedVideo
	err := db.conn.QueryRow(query, id).Scan(
		&fv.ID, &fv.SortOperationID, &fv.VideoID, &fv.FailureReason, &fv.Attempts,
		&fv.CreatedAt, &fv.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get failed video: %w", err)
	}

	return &fv, nil
}

// GetFailedVideosBySortOperation retrieves all failed videos for a sort operation
func (db *DB) GetFailedVideosBySortOperation(sortOperationID int64) ([]*FailedVideo, error) {
	query := `
		SELECT id, sort_operation_id, video_id, failure_reason, attempts, created_at, updated_at
		FROM failed_videos
		WHERE sort_operation_id = ?
		ORDER BY created_at ASC
	`

	rows, err := db.conn.Query(query, sortOperationID)
	if err != nil {
		return nil, fmt.Errorf("failed to get failed videos: %w", err)
	}
	defer rows.Close()

	var videos []*FailedVideo
	for rows.Next() {
		var fv FailedVideo
		err := rows.Scan(
			&fv.ID, &fv.SortOperationID, &fv.VideoID, &fv.FailureReason, &fv.Attempts,
			&fv.CreatedAt, &fv.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan failed video: %w", err)
		}
		videos = append(videos, &fv)
	}

	return videos, nil
}

// IncrementFailedVideoAttempts increments the attempt count for a failed video
func (db *DB) IncrementFailedVideoAttempts(id int64) error {
	query := `
		UPDATE failed_videos
		SET attempts = attempts + 1, updated_at = datetime('now')
		WHERE id = ?
	`
	_, err := db.conn.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to increment failed video attempts: %w", err)
	}
	return nil
}

// DeleteFailedVideo removes a failed video record
func (db *DB) DeleteFailedVideo(id int64) error {
	query := `DELETE FROM failed_videos WHERE id = ?`
	_, err := db.conn.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete failed video: %w", err)
	}
	return nil
}

// GetRetryableFailedVideos retrieves failed videos that can be retried (attempts < 3)
func (db *DB) GetRetryableFailedVideos(sortOperationID int64, maxAttempts int) ([]*FailedVideo, error) {
	query := `
		SELECT id, sort_operation_id, video_id, failure_reason, attempts, created_at, updated_at
		FROM failed_videos
		WHERE sort_operation_id = ? AND attempts < ?
		ORDER BY attempts ASC, created_at ASC
	`

	rows, err := db.conn.Query(query, sortOperationID, maxAttempts)
	if err != nil {
		return nil, fmt.Errorf("failed to get retryable failed videos: %w", err)
	}
	defer rows.Close()

	var videos []*FailedVideo
	for rows.Next() {
		var fv FailedVideo
		err := rows.Scan(
			&fv.ID, &fv.SortOperationID, &fv.VideoID, &fv.FailureReason, &fv.Attempts,
			&fv.CreatedAt, &fv.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan failed video: %w", err)
		}
		videos = append(videos, &fv)
	}

	return videos, nil
}
