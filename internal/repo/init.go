package repo

import (
	"fmt"
	"log"

	"yaps-cli/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDB initializes the database connection with the given path
func InitDB(dbPath string) error {
	var err error

	// Using modernc.org/sqlite driver via glebarez/sqlite
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Auto migrate all models
	err = db.AutoMigrate(
		&models.Playlist{},
		&models.Video{},
		&models.APIKey{},
		&models.SyncOperation{},
		&models.SortOperation{},
		&models.ProcessedVideo{},
		&models.FailedVideo{},
		&models.CachedVideoInfo{},
		&models.QuotaEntry{},
		&models.QuotaWindow{},
		&models.UnavailableVideo{},
		&models.Key{},
	)
	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database initialized successfully")
	return nil
}
