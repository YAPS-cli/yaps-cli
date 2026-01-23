package db

import (
	"database/sql"
	"time"
)

// SortOperation represents a playlist sort operation
type SortOperation struct {
	ID           int64     `db:"id"`
	PlaylistID   string    `db:"playlist_id"`
	PlaylistName string    `db:"playlist_name"`
	Criterion    string    `db:"criterion"`
	Ascending    bool      `db:"ascending"`
	TotalVideos  int       `db:"total_videos"`
	Status       string    `db:"status"` // pending, in_progress, completed, failed
	StartedAt    time.Time `db:"started_at"`
	CompletedAt  *time.Time `db:"completed_at"`
	ErrorMessage string    `db:"error_message"`
	CreatedAt    time.Time `db:"created_at"`
}

// ProcessedVideo represents a video that has been processed in a sort operation
type ProcessedVideo struct {
	ID              int64     `db:"id"`
	SortOperationID int64     `db:"sort_operation_id"`
	VideoID         string    `db:"video_id"`
	OldPosition     int64     `db:"old_position"`
	NewPosition     int64     `db:"new_position"`
	Status          string    `db:"status"` // success, failed
	QuotaCost       int       `db:"quota_cost"`
	ErrorMessage    string    `db:"error_message"`
	CreatedAt       time.Time `db:"created_at"`
}

// FailedVideo represents a video that failed during processing
type FailedVideo struct {
	ID              int64     `db:"id"`
	SortOperationID int64     `db:"sort_operation_id"`
	VideoID         string    `db:"video_id"`
	FailureReason   string    `db:"failure_reason"`
	Attempts        int       `db:"attempts"`
	CreatedAt       time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}

// SortProgress represents the current progress of a sort operation
type SortProgress struct {
	Operation     *SortOperation
	Processed     int
	Failed        int
	QuotaUsed     int
	EstimatedQuota int
}

// schemaVersion tracks the database schema version
const schemaVersion = 1

// createSchema creates all database tables
func createSchema(db *sql.DB) error {
	schema := `
	-- Sort operations table
	CREATE TABLE IF NOT EXISTS sort_operations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		playlist_id TEXT NOT NULL,
		playlist_name TEXT NOT NULL,
		criterion TEXT NOT NULL,
		ascending INTEGER NOT NULL DEFAULT 0,
		total_videos INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'pending',
		started_at TEXT NOT NULL DEFAULT (datetime('now')),
		completed_at TEXT,
		error_message TEXT,
		created_at TEXT NOT NULL DEFAULT (datetime('now'))
	);

	-- Processed videos table
	CREATE TABLE IF NOT EXISTS processed_videos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sort_operation_id INTEGER NOT NULL,
		video_id TEXT NOT NULL,
		old_position INTEGER NOT NULL,
		new_position INTEGER NOT NULL,
		status TEXT NOT NULL DEFAULT 'success',
		quota_cost INTEGER NOT NULL DEFAULT 0,
		error_message TEXT,
		created_at TEXT NOT NULL DEFAULT (datetime('now')),
		FOREIGN KEY (sort_operation_id) REFERENCES sort_operations(id) ON DELETE CASCADE
	);

	-- Failed videos table (for retry purposes)
	CREATE TABLE IF NOT EXISTS failed_videos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sort_operation_id INTEGER NOT NULL,
		video_id TEXT NOT NULL,
		failure_reason TEXT NOT NULL,
		attempts INTEGER NOT NULL DEFAULT 1,
		created_at TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at TEXT NOT NULL DEFAULT (datetime('now')),
		FOREIGN KEY (sort_operation_id) REFERENCES sort_operations(id) ON DELETE CASCADE
	);

	-- Schema version table
	CREATE TABLE IF NOT EXISTS schema_version (
		version INTEGER NOT NULL DEFAULT 1,
		applied_at TEXT NOT NULL DEFAULT (datetime('now'))
	);

	-- Indexes for better query performance
	CREATE INDEX IF NOT EXISTS idx_sort_operations_playlist_id ON sort_operations(playlist_id);
	CREATE INDEX IF NOT EXISTS idx_sort_operations_status ON sort_operations(status);
	CREATE INDEX IF NOT EXISTS idx_sort_operations_created_at ON sort_operations(created_at);
	CREATE INDEX IF NOT EXISTS idx_processed_videos_sort_operation_id ON processed_videos(sort_operation_id);
	CREATE INDEX IF NOT EXISTS idx_processed_videos_video_id ON processed_videos(video_id);
	CREATE INDEX IF NOT EXISTS idx_failed_videos_sort_operation_id ON failed_videos(sort_operation_id);
	CREATE INDEX IF NOT EXISTS idx_failed_videos_video_id ON failed_videos(video_id);
	`

	_, err := db.Exec(schema)
	return err
}

// getSchemaVersion returns the current schema version from the database
func getSchemaVersion(db *sql.DB) (int, error) {
	var version int
	err := db.QueryRow("SELECT version FROM schema_version ORDER BY applied_at DESC LIMIT 1").Scan(&version)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return version, err
}

// setSchemaVersion updates the schema version in the database
func setSchemaVersion(db *sql.DB, version int) error {
	_, err := db.Exec("INSERT INTO schema_version (version, applied_at) VALUES (?, datetime('now'))", version)
	return err
}
