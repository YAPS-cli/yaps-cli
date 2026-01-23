package db

import (
	"database/sql"
	"fmt"
)

// CreateSortOperation creates a new sort operation
func (db *DB) CreateSortOperation(playlistID, playlistName, criterion string, ascending bool, totalVideos int) (*SortOperation, error) {
	query := `
		INSERT INTO sort_operations (
			playlist_id, playlist_name, criterion, ascending,
			total_videos, status, started_at
		) VALUES (?, ?, ?, ?, ?, 'pending', datetime('now'))
	`

	result, err := db.conn.Exec(query, playlistID, playlistName, criterion, ascending, totalVideos)
	if err != nil {
		return nil, fmt.Errorf("failed to create sort operation: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return db.GetSortOperation(id)
}

// GetSortOperation retrieves a sort operation by ID
func (db *DB) GetSortOperation(id int64) (*SortOperation, error) {
	query := `
		SELECT id, playlist_id, playlist_name, criterion, ascending,
		       total_videos, status, started_at, completed_at, error_message, created_at
		FROM sort_operations
		WHERE id = ?
	`

	var op SortOperation
	var completedAt sql.NullTime

	err := db.conn.QueryRow(query, id).Scan(
		&op.ID, &op.PlaylistID, &op.PlaylistName, &op.Criterion, &op.Ascending,
		&op.TotalVideos, &op.Status, &op.StartedAt, &completedAt, &op.ErrorMessage, &op.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get sort operation: %w", err)
	}

	if completedAt.Valid {
		op.CompletedAt = &completedAt.Time
	}

	return &op, nil
}

// GetSortOperationByPlaylist retrieves the most recent sort operation for a playlist
func (db *DB) GetSortOperationByPlaylist(playlistID string) (*SortOperation, error) {
	query := `
		SELECT id, playlist_id, playlist_name, criterion, ascending,
		       total_videos, status, started_at, completed_at, error_message, created_at
		FROM sort_operations
		WHERE playlist_id = ?
		ORDER BY created_at DESC
		LIMIT 1
	`

	var op SortOperation
	var completedAt sql.NullTime

	err := db.conn.QueryRow(query, playlistID).Scan(
		&op.ID, &op.PlaylistID, &op.PlaylistName, &op.Criterion, &op.Ascending,
		&op.TotalVideos, &op.Status, &op.StartedAt, &completedAt, &op.ErrorMessage, &op.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get sort operation by playlist: %w", err)
	}

	if completedAt.Valid {
		op.CompletedAt = &completedAt.Time
	}

	return &op, nil
}

// GetPendingSortOperation retrieves a pending or in-progress sort operation for a playlist
func (db *DB) GetPendingSortOperation(playlistID string) (*SortOperation, error) {
	query := `
		SELECT id, playlist_id, playlist_name, criterion, ascending,
		       total_videos, status, started_at, completed_at, error_message, created_at
		FROM sort_operations
		WHERE playlist_id = ? AND status IN ('pending', 'in_progress')
		ORDER BY created_at DESC
		LIMIT 1
	`

	var op SortOperation
	var completedAt sql.NullTime

	err := db.conn.QueryRow(query, playlistID).Scan(
		&op.ID, &op.PlaylistID, &op.PlaylistName, &op.Criterion, &op.Ascending,
		&op.TotalVideos, &op.Status, &op.StartedAt, &completedAt, &op.ErrorMessage, &op.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get pending sort operation: %w", err)
	}

	if completedAt.Valid {
		op.CompletedAt = &completedAt.Time
	}

	return &op, nil
}

// UpdateSortOperationStatus updates the status of a sort operation
func (db *DB) UpdateSortOperationStatus(id int64, status string) error {
	query := `UPDATE sort_operations SET status = ? WHERE id = ?`
	_, err := db.conn.Exec(query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update sort operation status: %w", err)
	}

	// If completed or failed, set completed_at
	if status == "completed" || status == "failed" {
		query = `UPDATE sort_operations SET completed_at = datetime('now') WHERE id = ?`
		_, err = db.conn.Exec(query, id)
		if err != nil {
			return fmt.Errorf("failed to update completed_at: %w", err)
		}
	}

	return nil
}

// UpdateSortOperationError sets an error message on a sort operation
func (db *DB) UpdateSortOperationError(id int64, errMsg string) error {
	query := `UPDATE sort_operations SET error_message = ?, status = 'failed', completed_at = datetime('now') WHERE id = ?`
	_, err := db.conn.Exec(query, errMsg, id)
	if err != nil {
		return fmt.Errorf("failed to update sort operation error: %w", err)
	}
	return nil
}

// GetProcessedVideosCount returns the count of processed videos for a sort operation
func (db *DB) GetProcessedVideosCount(sortOperationID int64) (int, error) {
	var count int
	err := db.conn.QueryRow(
		"SELECT COUNT(*) FROM processed_videos WHERE sort_operation_id = ?",
		sortOperationID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get processed videos count: %w", err)
	}
	return count, nil
}

// GetFailedVideosCount returns the count of failed videos for a sort operation
func (db *DB) GetFailedVideosCount(sortOperationID int64) (int, error) {
	var count int
	err := db.conn.QueryRow(
		"SELECT COUNT(*) FROM processed_videos WHERE sort_operation_id = ? AND status = 'failed'",
		sortOperationID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get failed videos count: %w", err)
	}
	return count, nil
}

// GetSortProgress retrieves the current progress of a sort operation
func (db *DB) GetSortProgress(sortOperationID int64) (*SortProgress, error) {
	op, err := db.GetSortOperation(sortOperationID)
	if err != nil {
		return nil, err
	}

	processed, err := db.GetProcessedVideosCount(sortOperationID)
	if err != nil {
		return nil, err
	}

	failed, err := db.GetFailedVideosCount(sortOperationID)
	if err != nil {
		return nil, err
	}

	// Calculate quota used
	var quotaUsed int
	err = db.conn.QueryRow(
		"SELECT COALESCE(SUM(quota_cost), 0) FROM processed_videos WHERE sort_operation_id = ?",
		sortOperationID,
	).Scan(&quotaUsed)
	if err != nil {
		return nil, fmt.Errorf("failed to get quota used: %w", err)
	}

	// Estimate remaining quota (50 per insert for remaining videos)
	remaining := op.TotalVideos - processed
	estimatedQuota := quotaUsed + (remaining * 50)

	return &SortProgress{
		Operation:      op,
		Processed:      processed,
		Failed:         failed,
		QuotaUsed:      quotaUsed,
		EstimatedQuota: estimatedQuota,
	}, nil
}

// ListRecentSortOperations retrieves recent sort operations
func (db *DB) ListRecentSortOperations(limit int) ([]*SortOperation, error) {
	query := `
		SELECT id, playlist_id, playlist_name, criterion, ascending,
		       total_videos, status, started_at, completed_at, error_message, created_at
		FROM sort_operations
		ORDER BY created_at DESC
		LIMIT ?
	`

	rows, err := db.conn.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list recent sort operations: %w", err)
	}
	defer rows.Close()

	var ops []*SortOperation
	for rows.Next() {
		var op SortOperation
		var completedAt sql.NullTime

		err := rows.Scan(
			&op.ID, &op.PlaylistID, &op.PlaylistName, &op.Criterion, &op.Ascending,
			&op.TotalVideos, &op.Status, &op.StartedAt, &completedAt, &op.ErrorMessage, &op.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan sort operation: %w", err)
		}

		if completedAt.Valid {
			op.CompletedAt = &completedAt.Time
		}

		ops = append(ops, &op)
	}

	return ops, nil
}
