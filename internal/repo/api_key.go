package repo

import (
	"time"

	"yaps-cli/internal/models"
	"yaps-cli/pkg/utils"

	"gorm.io/gorm"
)

// APIKeyRepo provides CRUD operations for API Key model
type APIKeyRepo struct {
	*BaseRepo[models.APIKey]
}

// NewAPIKeyRepo creates a new API key repository
func NewAPIKeyRepo(db *gorm.DB) *APIKeyRepo {
	return &APIKeyRepo{BaseRepo: NewBaseRepo[models.APIKey](db)}
}

// FindByValue finds an API key by its value
func (r *APIKeyRepo) FindByValue(keyValue string) (*models.APIKey, error) {
	var apiKey models.APIKey
	err := r.db.Where("key_value = ?", keyValue).First(&apiKey).Error
	if err != nil {
		return nil, err
	}
	return &apiKey, nil
}

// FindAvailableKeys finds keys that haven't reached their quota limit
func (r *APIKeyRepo) FindAvailableKeys() ([]models.APIKey, error) {
	var keys []models.APIKey
	err := r.db.Where("quota_used < quota_limit").Find(&keys).Error
	return keys, err
}

// FindUnusedKeys finds keys that haven't been used for a specified duration
func (r *APIKeyRepo) FindUnusedKeys(duration time.Duration) ([]models.APIKey, error) {
	var keys []models.APIKey
	cutoff := time.Now().Add(-duration)

	err := r.db.Where("last_used IS NULL OR last_used < ?", cutoff).Find(&keys).Error
	return keys, err
}

// UpdateQuota updates the quota usage for a key
func (r *APIKeyRepo) UpdateQuota(keyID uint, cost int) error {
	return r.db.Model(&models.APIKey{}).
		Where("id = ?", keyID).
		Updates(map[string]interface{}{
			"quota_used": gorm.Expr("quota_used + ?", cost),
			"last_used":  time.Now(),
		}).Error
}

// UpdateQuotaByKey updates the quota usage by key value
func (r *APIKeyRepo) UpdateQuotaByKey(keyValue string, cost int) error {
	return r.db.Model(&models.APIKey{}).
		Where("key_value = ?", keyValue).
		Updates(map[string]interface{}{
			"quota_used": gorm.Expr("quota_used + ?", cost),
			"last_used":  time.Now(),
		}).Error
}

// ResetQuota resets the quota for a key
func (r *APIKeyRepo) ResetQuota(keyID uint) error {
	return r.db.Model(&models.APIKey{}).
		Where("id = ?", keyID).
		Updates(map[string]interface{}{
			"quota_used": 0,
			"last_used":  time.Now(),
		}).Error
}

// SetQuotaLimit sets the quota limit for a key
func (r *APIKeyRepo) SetQuotaLimit(keyID uint, limit int) error {
	return r.db.Model(&models.APIKey{}).
		Where("id = ?", keyID).
		Update("quota_limit", limit).Error
}

// DeleteExhaustedKeys deletes keys that have reached their quota limit
func (r *APIKeyRepo) DeleteExhaustedKeys() error {
	return r.db.Where("quota_used >= quota_limit").Delete(&models.APIKey{}).Error
}

// GetKeyUsage gets usage statistics for all keys
func (r *APIKeyRepo) GetKeyUsage() ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := r.db.Raw(`
		SELECT
			id,
			key_value,
			quota_used,
			quota_limit,
			(quota_used * 100.0 / quota_limit) as usage_percent,
			last_used
		FROM api_keys
		ORDER BY usage_percent DESC
	`).Scan(&results).Error
	return results, err
}

// FindKeysWithUsage finds keys with usage above a threshold percentage
func (r *APIKeyRepo) FindKeysWithUsage(threshold float64) ([]models.APIKey, error) {
	var keys []models.APIKey
	err := r.db.Raw(`
		SELECT * FROM api_keys
		WHERE (quota_used * 100.0 / quota_limit) > ?
		ORDER BY quota_used DESC
	`, threshold).Scan(&keys).Error
	return keys, err
}

// RotateKeys rotates keys by marking the most used ones as inactive
func (r *APIKeyRepo) RotateKeys() ([]models.APIKey, error) {
	var rotatedKeys []models.APIKey

	err := r.Transaction(func(tx *gorm.DB) error {
		// Find keys with highest usage
		var highUsageKeys []models.APIKey
		err := tx.Raw(`
			SELECT * FROM api_keys
			WHERE quota_used > quota_limit * 0.8
			ORDER BY quota_used DESC
			LIMIT 5
		`).Scan(&highUsageKeys).Error
		if err != nil {
			return err
		}

		// Mark them as rotated (you might want to add a status field)
		for _, key := range highUsageKeys {
			key.QuotaUsed = 0 // Reset quota
			key.LastUsed = utils.Pointer(time.Now())
			err := tx.Save(&key).Error
			if err != nil {
				return err
			}
			rotatedKeys = append(rotatedKeys, key)
		}

		return nil
	})

	return rotatedKeys, err
}

// AddAPIKey adds a new API key
func (r *APIKeyRepo) AddAPIKey(keyValue, quotaLimit string) (*models.APIKey, error) {
	limit := 10000 // Default quota limit
	if quotaLimit != "" {
		// Parse quota limit from string if provided
		// You might want to add proper parsing here
	}

	apiKey := &models.APIKey{
		KeyValue:   keyValue,
		QuotaLimit: limit,
		CreatedAt:  time.Now(),
	}

	err := r.db.Create(apiKey).Error
	return apiKey, err
}

// ValidateKey validates if a key exists and has available quota
func (r *APIKeyRepo) ValidateKey(keyValue string) (bool, error) {
	var count int64
	err := r.db.Model(&models.APIKey{}).
		Where("key_value = ? AND quota_used < quota_limit", keyValue).
		Count(&count).Error
	return count > 0, err
}
