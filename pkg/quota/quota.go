package quota

import (
	"fmt"
	"math/rand/v2"
	"sync/atomic"
	"time"

	"yaps-cli/internal/models"
	"yaps-cli/internal/repo"
	"yaps-cli/pkg/logger"
	"yaps-cli/pkg/sqlHelper"

	_ "github.com/mattn/go-sqlite3"
	"gorm.io/gorm"
)

const (
	// Default daily quota per key
	DefaultDailyQuota = 10000
)

// QuotaManager manages both atomic counters and database tracking
type QuotaManager struct {
	db         *gorm.DB
	repo       *repo.BaseRepo[models.APIKey]
	atomicKeys map[string]*atomicCounter
}

type QuotaManagerOptions func(*QuotaManager)

func WithRepo(repo *repo.BaseRepo[models.APIKey]) QuotaManagerOptions {
	return func(qm *QuotaManager) {
		qm.repo = repo
	}
}

// atomicCounter for runtime quota tracking using atomic operations
type atomicCounter struct {
	keyID     int64
	remaining atomic.Int64
	lastUsed  time.Time
}

// NewQuotaManager creates a new quota manager with optional configuration
func NewQuotaManager(options ...QuotaManagerOptions) (*QuotaManager, error) {
	// Set default options
	qm := &QuotaManager{
		atomicKeys: make(map[string]*atomicCounter),
	}

	// Apply all provided options
	for _, option := range options {
		option(qm)
	}

	if qm.repo == nil {
		return nil, fmt.Errorf("repository is required for quota manager")
	}

	qm.db = qm.repo.GetDB()

	// Load existing quota from database
	if err := qm.loadExistingQuotas(); err != nil {
		return nil, err
	}

	return qm, nil
}

// initializeTables creates necessary tables
func (qm *QuotaManager) initializeTables() error {
	// Enable foreign keys
	if tx := qm.db.Exec("PRAGMA foreign_keys = ON"); tx.Error != nil {
		return fmt.Errorf("failed to enable foreign keys: %w", tx.Error)
	}

	// Create daily_quota table if not exists
	tx := qm.db.Exec(CREATE_TABLE_DAILY_QUOTA)
	if tx.Error != nil {
		return fmt.Errorf("failed to create daily_quota table: %w", tx.Error)
	}

	// Cleanup old quota records (older than 7 days)
	tx = qm.db.Exec(RESET_DAILY_QUOTA)
	if tx.Error != nil {
		logger.L.Warnw("Failed to cleanup old quota records", "error", tx.Error)
	}

	return nil
}

// loadExistingQuotas loads quota from database into atomic counters
func (qm *QuotaManager) loadExistingQuotas() error {
	// Return error if no repo is provided
	if qm.repo == nil {
		return fmt.Errorf("repository is required to load existing quota")
	}

	// Get all keys from database
	keys, err := qm.repo.FindAll()
	if err != nil {
		return fmt.Errorf("failed to query keys: %w", err)
	}

	logger.L.Infow("Loading API keys from database", "total_keys", len(keys))

	for _, key := range keys {
		// Get today's used quota from daily_quota table
		usedToday := qm.getTodayUsedQuota(key.ID)

		counter := &atomicCounter{
			keyID:    key.ID,
			lastUsed: time.Now(),
		}
		remaining := int64(DefaultDailyQuota - usedToday)
		counter.remaining.Store(remaining)
		qm.atomicKeys[key.KeyValue] = counter

		keyPreview := key.KeyValue
		if len(keyPreview) > 20 {
			keyPreview = keyPreview[:20] + "..."
		}
		logger.L.Infow("Loaded API key", "key", keyPreview, "used_today", usedToday, "remaining_quota", remaining)
	}

	logger.L.Infow("API keys loaded successfully", "active_keys", len(qm.atomicKeys))

	return nil
}

// getTodayUsedQuota returns the used quota for a key on the current date
func (qm *QuotaManager) getTodayUsedQuota(keyID int64) int {
	if qm.db == nil {
		return 0
	}

	var used int
	err := qm.db.Exec(GET_DAILY_QUOTA_USED, keyID).Scan(&used)
	if err != nil {
		// No record for today means 0 used
		return 0
	}
	return used
}

// GetLeastUsedKey returns the key with the most remaining quota
func (qm *QuotaManager) GetLeastUsedKey() (*models.Key, error) {
	var bestKey *models.Key
	var bestRemaining int64 = -1

	// Iterate through keys without locking (read-only operation)
	for keyValue, counter := range qm.atomicKeys {
		currentRemaining := counter.remaining.Load()
		if currentRemaining > bestRemaining {
			bestRemaining = currentRemaining
			bestKey = &models.Key{
				ID:        counter.keyID,
				Value:     keyValue,
				QuotaUsed: int(bestRemaining),
			}
		}
	}

	if bestKey == nil {
		return nil, fmt.Errorf("no available keys")
	}

	return bestKey, nil
}

// UseQuota decrements quota for a key
func (qm *QuotaManager) UseQuota(keyValue string, amountUsed ...int) error {
	if len(amountUsed) > 1 {
		return fmt.Errorf("only one amount can be used at a time")
	}
	// Get atomic counter
	counter, exists := qm.atomicKeys[keyValue]
	if !exists {
		return fmt.Errorf("key not found: %s", keyValue)
	}

	// Decrement atomic counter using atomic operation
	newRemaining := counter.remaining.Add(-1)
	counter.lastUsed = time.Now()

	// Increment daily usage in database asynchronously
	if qm.db != nil {
		go qm.incrementDailyQuota(counter.keyID)
	}

	// Log quota usage (debug level - very frequent)
	keyPreview := keyValue
	if len(keyPreview) > 20 {
		keyPreview = keyPreview[:20] + "..."
	}
	logger.L.Debugw("Quota used", "key", keyPreview, "remaining", newRemaining)

	return nil
}

// incrementDailyQuota increments the used quota for a key in the daily_quota table
func (qm *QuotaManager) incrementDailyQuota(keyID int64) {
	tx := qm.db.Exec(INCREMENT_DAILY_QUOTA, keyID)
	if tx.Error != nil {
		logger.L.Errorw("Failed to increment daily quota", "key_id", keyID, "error", tx.Error)
	}
}

// ResetDailyQuota resets quota for all keys at the start of new day
func (qm *QuotaManager) ResetDailyQuota() error {
	// Skip if no repo is provided
	if qm.repo == nil {
		logger.L.Infow("No repository provided, skipping daily quota reset")
		return nil
	}

	// Get all keys
	keys, err := qm.repo.FindAll()
	if err != nil {
		return fmt.Errorf("failed to query keys: %w", err)
	}

	// Reset atomic counters
	for _, key := range keys {
		if key.LastUsed.After(time.Now().Add(-24 * time.Hour)) {
			counter := &atomicCounter{
				keyID:    key.ID,
				lastUsed: time.Now(),
			}
			counter.remaining.Store(int64(DefaultDailyQuota))
			qm.atomicKeys[key.KeyValue] = counter

			// Reset database quota if repo is available
			if qm.repo != nil {
				if err := qm.repo.UpdateSetWhere(models.APIKey{},
					sqlHelper.And().Eq("id", key.ID),
					map[string]any{"quota": 0}); err != nil {
					logger.L.Errorw("Failed to reset quota in database", "key", key.KeyValue, "error", err)
				}
			}

			logger.L.Infow("Reset daily quota", "key", key.KeyValue)
		}
	}

	return nil
}

// GetAvailableQuota returns remaining quota for a key
func (qm *QuotaManager) GetAvailableQuota(keyValue string) (int64, error) {
	counter, exists := qm.atomicKeys[keyValue]
	if !exists {
		return 0, fmt.Errorf("key not found: %s", keyValue)
	}

	return counter.remaining.Load(), nil
}

// AddKeyForTest adds a key for testing purposes
func (qm *QuotaManager) AddKeyForTest(keyValue string, remaining int64) error {
	// Initialize map if it's nil
	if qm.atomicKeys == nil {
		qm.atomicKeys = make(map[string]*atomicCounter)
	}

	// Generate a dummy UUID for testing
	testID := rand.IntN(int(time.Now().UnixNano()))

	counter := &atomicCounter{
		keyID:    int64(testID),
		lastUsed: time.Now(),
	}
	counter.remaining.Store(remaining)
	qm.atomicKeys[keyValue] = counter

	return nil
}

// GetQuotaStats returns statistics for all keys
func (qm *QuotaManager) GetQuotaStats() map[string]any {
	stats := make(map[string]any)

	for value, counter := range qm.atomicKeys {
		currentRemaining := counter.remaining.Load()
		stats[value] = map[string]any{
			"remaining": currentRemaining,
			"total":     DefaultDailyQuota,
			"used":      DefaultDailyQuota - currentRemaining,
			"last_used": counter.lastUsed.Format(time.RFC3339),
		}
	}

	return stats
}

// Close closes the database connection
func (qm *QuotaManager) Close() error {
	if qm.db != nil {
		return qm.repo.CloseDB()
	}
	return nil
}

// IsQuotaExceeded checks if any key has available quota
func (qm *QuotaManager) IsQuotaExceeded() (bool, error) {
	for _, counter := range qm.atomicKeys {
		if counter.remaining.Load() > 0 {
			return false, nil
		}
	}

	return true, nil
}
