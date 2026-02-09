package quota

import (
	"log"
	"testing"

	"yaps-cli/internal/models"
	"yaps-cli/internal/repo"
	"yaps-cli/pkg/sqlHelper"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

var (
	testGorm *gorm.DB
)

func init() {
	var err error
	testGorm, err = repo.CustomSQLite(":memory:")
	if err != nil {
		log.Fatalf("Failed to initialize test database: %v", err)
	}
}

func TestQuotaManagerInitialization(t *testing.T) {
	repo := repo.NewBaseRepo[models.APIKey](testGorm)
	qm, err := NewQuotaManager(WithRepo(repo))
	require.NoError(t, err)
	defer qm.Close()
}

func TestGetLeastUsedKey(t *testing.T) {
	repo := repo.NewBaseRepo[models.APIKey](testGorm)

	qm, err := NewQuotaManager(WithRepo(repo))
	require.NoError(t, err)
	defer qm.Close()

	k1 := models.APIKey{KeyValue: "test-key-1", QuotaUsed: 500, QuotaLimit: 10000}
	k2 := models.APIKey{KeyValue: "test-key-2", QuotaUsed: 300, QuotaLimit: 10000}
	err = repo.CreateBatch(k1, k2)
	assert.NoError(t, err)

	// Update quota
	repo.UpdateSetWhere(models.APIKey{}, sqlHelper.And().In("key_value", []string{"test-key-1"}), map[string]interface{}{"quota": 500})
	repo.UpdateSetWhere(models.APIKey{}, sqlHelper.And().In("key_value", []string{"test-key-2"}), map[string]interface{}{"quota": 300})

	// Load quota
	err = qm.loadExistingQuotas()
	assert.NoError(t, err)

	// Get least used key should return the one with most remaining quota
	key, err := qm.GetLeastUsedKey()
	assert.NoError(t, err)
	assert.Equal(t, "test-key-2", key.Value) // 7000 remaining vs 6500
}

func TestUseQuota(t *testing.T) {
	repo := repo.NewBaseRepo[models.APIKey](testGorm)
	qm, err := NewQuotaManager(WithRepo(repo))
	require.NoError(t, err)
	defer qm.Close()

	// Create test key
	k1 := &models.APIKey{KeyValue: "test-key", QuotaUsed: 0, QuotaLimit: 10000}
	err = repo.Create(k1)
	assert.NoError(t, err)

	// Load quota
	err = qm.loadExistingQuotas()
	assert.NoError(t, err)

	// Use quota
	err = qm.UseQuota("test-key")
	assert.NoError(t, err)

	// Check quota was updated
	stats := qm.GetQuotaStats()
	assert.Equal(t, int64(9999), stats["test-key"].(map[string]interface{})["remaining"])
}

func TestGetAvailableQuota(t *testing.T) {
	repo := repo.NewBaseRepo[models.APIKey](testGorm)
	qm, err := NewQuotaManager(WithRepo(repo))
	require.NoError(t, err)
	defer qm.Close()

	// Create test key
	err = repo.Create(&models.APIKey{KeyValue: "test-key", QuotaUsed: 0, QuotaLimit: 10000})
	assert.NoError(t, err)

	// Set some quota
	repo.UpdateSetWhere(models.APIKey{}, sqlHelper.And().Eq("value", "test-key"), map[string]interface{}{"quota": 200})

	// Load quota
	err = qm.loadExistingQuotas()
	assert.NoError(t, err)

	// Get available quota
	quota, err := qm.GetAvailableQuota("test-key")
	assert.NoError(t, err)
	assert.Equal(t, int64(9800), quota) // 10000 - 200
}

func TestResetDailyQuota(t *testing.T) {
	repo := repo.NewBaseRepo[models.APIKey](testGorm)
	qm, err := NewQuotaManager(WithRepo(repo))
	require.NoError(t, err)
	defer qm.Close()

	k1 := models.APIKey{KeyValue: "test-key-1", QuotaUsed: 5000, QuotaLimit: 10000}
	k2 := models.APIKey{KeyValue: "test-key-2", QuotaUsed: 5000, QuotaLimit: 10000}

	// Create test keys
	err = repo.CreateBatch(k1, k2)
	assert.NoError(t, err)

	// Set some quota
	repo.UpdateSetWhere(models.APIKey{}, sqlHelper.And().In("value", []string{"test-key-1", "test-key-2"}), map[string]interface{}{"quota": 5000})

	// Load quota
	err = qm.loadExistingQuotas()
	assert.NoError(t, err)

	// Use some quota
	qm.UseQuota("test-key-1")
	qm.UseQuota("test-key-1")

	// Reset daily quota
	err = qm.ResetDailyQuota()
	assert.NoError(t, err)

	// Check quota were reset
	stats := qm.GetQuotaStats()
	assert.Equal(t, int64(10000), stats["test-key-1"].(map[string]interface{})["remaining"])
	assert.Equal(t, int64(10000), stats["test-key-2"].(map[string]interface{})["remaining"])
}

func TestIsQuotaExceeded(t *testing.T) {
	repo := repo.NewBaseRepo[models.APIKey](testGorm)
	qm, err := NewQuotaManager(WithRepo(repo))
	require.NoError(t, err)
	defer qm.Close()

	// Create test key
	err = repo.Create(&models.APIKey{KeyValue: "test-key", QuotaUsed: 0, QuotaLimit: 10000})
	assert.NoError(t, err)

	// Load quota
	err = qm.loadExistingQuotas()
	assert.NoError(t, err)

	// Initially quota should not be exceeded
	exceeded, err := qm.IsQuotaExceeded()
	assert.NoError(t, err)
	assert.False(t, exceeded)

	// Use all quota
	for i := 0; i < 10000; i++ {
		qm.UseQuota("test-key")
	}

	// Now quota should be exceeded
	exceeded, err = qm.IsQuotaExceeded()
	assert.NoError(t, err)
	assert.True(t, exceeded)
}

func TestConcurrentQuotaUse(t *testing.T) {
	repo := repo.NewBaseRepo[models.APIKey](testGorm)
	qm, err := NewQuotaManager(WithRepo(repo))
	require.NoError(t, err)
	defer qm.Close()

	// Create test key
	err = repo.Create(&models.APIKey{KeyValue: "test-key", QuotaUsed: 0, QuotaLimit: 10000})
	assert.NoError(t, err)

	// Load quota
	err = qm.loadExistingQuotas()
	assert.NoError(t, err)

	// Use quota concurrently
	done := make(chan bool, 100)
	for range 100 {
		go func() {
			qm.UseQuota("test-key")
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for range 100 {
		<-done
	}

	// Check quota was decremented correctly
	quota, err := qm.GetAvailableQuota("test-key")
	assert.NoError(t, err)
	assert.Equal(t, int64(9900), quota) // 10000 - 100
}
