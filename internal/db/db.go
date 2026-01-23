package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

var (
	// ErrNotFound is returned when a record is not found
	ErrNotFound = fmt.Errorf("record not found")
)

// DB represents the database connection
type DB struct {
	conn *sql.DB
	path string
}

// Config holds database configuration
type Config struct {
	ConfigDir string
}

// DefaultConfig returns default database configuration
func DefaultConfig() (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}
	configDir := filepath.Join(homeDir, ".config", "yaps-cli")
	return &Config{ConfigDir: configDir}, nil
}

// Open opens or creates the database at the configured path
func Open(cfg *Config) (*DB, error) {
	if cfg == nil {
		var err error
		cfg, err = DefaultConfig()
		if err != nil {
			return nil, err
		}
	}

	// Ensure config directory exists
	if err := os.MkdirAll(cfg.ConfigDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	dbPath := filepath.Join(cfg.ConfigDir, "yaps-cli.db")

	// Open database with SQLite driver
	// Parameters:
	// - _journal_mode=WAL: Enable Write-Ahead Logging for better concurrency
	// - _busy_timeout=5000: Wait up to 5 seconds if database is locked
	// - _foreign_keys=1: Enable foreign key constraints
	dsn := fmt.Sprintf("file:%s?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=1", dbPath)
	conn, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	db := &DB{
		conn: conn,
		path: dbPath,
	}

	// Initialize schema
	if err := db.init(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	return db, nil
}

// init initializes the database schema
func (db *DB) init() error {
	version, err := getSchemaVersion(db.conn)
	if err != nil {
		return fmt.Errorf("failed to get schema version: %w", err)
	}

	if version == 0 {
		// Create schema
		if err := createSchema(db.conn); err != nil {
			return fmt.Errorf("failed to create schema: %w", err)
		}
		if err := setSchemaVersion(db.conn, schemaVersion); err != nil {
			return fmt.Errorf("failed to set schema version: %w", err)
		}
	}

	return nil
}

// Close closes the database connection
func (db *DB) Close() error {
	if db.conn != nil {
		return db.conn.Close()
	}
	return nil
}

// Path returns the database file path
func (db *DB) Path() string {
	return db.path
}

// CleanupOldRecords removes records older than the specified duration
// Returns the number of records deleted
func (db *DB) CleanupOldRecords(olderThan time.Duration) (int64, error) {
	cutoff := time.Now().Add(-olderThan)

	var totalDeleted int64

	// Delete old processed videos (cascade will handle dependent records)
	res, err := db.conn.Exec(
		"DELETE FROM sort_operations WHERE created_at < ? AND status IN ('completed', 'failed')",
		cutoff.Format(time.RFC3339),
	)
	if err != nil {
		return 0, fmt.Errorf("failed to delete old sort operations: %w", err)
	}

	deleted, _ := res.RowsAffected()
	totalDeleted += deleted

	// Vacuum database to reclaim space
	if _, err := db.conn.Exec("VACUUM"); err != nil {
		// Don't fail on vacuum error, just log it
		fmt.Printf("Warning: failed to vacuum database: %v\n", err)
	}

	return totalDeleted, nil
}

// CleanupOldRecordsDefault removes records older than 1 week
func (db *DB) CleanupOldRecordsDefault() (int64, error) {
	return db.CleanupOldRecords(7 * 24 * time.Hour)
}

// BeginTx starts a new transaction
func (db *DB) BeginTx() (*sql.Tx, error) {
	return db.conn.Begin()
}

// Conn returns the underlying SQL connection (for advanced usage)
func (db *DB) Conn() *sql.DB {
	return db.conn
}
