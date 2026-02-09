package repo

import (
	"time"

	"yaps-cli/internal/models"
	"yaps-cli/pkg/sqlHelper"

	"gorm.io/gorm"
)

// KeyRepo provides CRUD operations for Key model (legacy support)
type KeyRepo struct {
	*BaseRepo[models.Key]
}

// NewKeyRepo creates a new key repository (for legacy compatibility)
func NewKeyRepo(db *gorm.DB) *KeyRepo {
	return &KeyRepo{BaseRepo: NewBaseRepo[models.Key](db)}
}

func (r *KeyRepo) Find(filters *sqlHelper.Filter) ([]models.Key, error) {
	var keys []models.Key
	query := r.db.Model(&models.Key{})
	if filters != nil {
		query = query.Where(filters.Build())
	}
	if err := query.Find(&keys).Error; err != nil {
		return nil, err
	}
	return keys, nil
}

// FindByKeyID finds a key by its string ID (for legacy compatibility)
func (r *KeyRepo) FindByKeyID(keyID string) (*models.Key, error) {
	var key models.Key
	err := r.db.Where("id = ?", keyID).First(&key).Error
	if err != nil {
		return nil, err
	}
	return &key, nil
}

// FindByValue finds a key by its value (for legacy compatibility)
func (r *KeyRepo) FindByValue(value string) (*models.Key, error) {
	var key models.Key
	err := r.db.Where("key_value = ?", value).First(&key).Error
	if err != nil {
		return nil, err
	}
	return &key, nil
}

// UpdateLastUsed updates the last used time for a key (for legacy compatibility)
func (r *KeyRepo) UpdateLastUsed(keyID string) error {
	return r.db.Model(&models.Key{}).
		Where("id = ?", keyID).
		Update("last_used", time.Now()).Error
}

// UpdateQuota updates quota for a key (for legacy compatibility)
func (r *KeyRepo) UpdateQuota(keyID string, quotaUsed, quotaLimit int) error {
	updates := map[string]any{
		"quota_used":  quotaUsed,
		"quota_limit": quotaLimit,
		"last_used":   time.Now(),
	}
	return r.db.Model(&models.Key{}).
		Where("id = ?", keyID).
		Updates(updates).Error
}

// DeleteByID deletes a key by its string ID (for legacy compatibility)
func (r *KeyRepo) DeleteByID(keyID string) error {
	return r.db.Where("id = ?", keyID).Delete(&models.Key{}).Error
}

// MigrateFromAPIKey migrates keys from APIKey model to Key model (for legacy migration)
func (r *KeyRepo) MigrateFromAPIKey(apiKeyRepo *APIKeyRepo) error {
	var apiKeys []models.APIKey
	err := apiKeyRepo.db.Find(&apiKeys).Error
	if err != nil {
		return err
	}

	for _, apiKey := range apiKeys {
		key := &models.Key{
			ID:         apiKey.ID,
			Value:      apiKey.KeyValue,
			QuotaUsed:  apiKey.QuotaUsed,
			QuotaLimit: apiKey.QuotaLimit,
			LastUsed:   time.Now(),
			CreatedAt:  apiKey.CreatedAt,
			UpdatedAt:  time.Now(),
		}
		err := r.db.Create(key).Error
		if err != nil {
			return err
		}
	}

	return nil
}
