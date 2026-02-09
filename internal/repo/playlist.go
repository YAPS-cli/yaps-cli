package repo

import (
	"time"

	"yaps-cli/internal/models"
	"yaps-cli/pkg/sqlHelper"

	"gorm.io/gorm"
)

// PlaylistRepo provides CRUD operations for Playlist model
type PlaylistRepo struct {
	*BaseRepo[models.Playlist]
}

// NewPlaylistRepo creates a new playlist repository
func NewPlaylistRepo(db *gorm.DB) *PlaylistRepo {
	return &PlaylistRepo{BaseRepo: NewBaseRepo[models.Playlist](db)}
}

// FindByID finds a playlist by YouTube playlist ID
func (r *PlaylistRepo) FindByID(playlistID string) (*models.Playlist, error) {
	var playlist models.Playlist
	err := r.db.Where("playlist_id = ?", playlistID).First(&playlist).Error
	if err != nil {
		return nil, err
	}
	return &playlist, nil
}

// FindByTitle finds playlists by title
func (r *PlaylistRepo) FindByTitle(title string) ([]models.Playlist, error) {
	var playlists []models.Playlist
	filter := sqlHelper.And().
		Like("title", title)
	err := r.db.Model(&models.Playlist{}).Where(filter.Build()).Find(&playlists).Error
	return playlists, err
}

// FindByChannelID finds playlists by channel ID
func (r *PlaylistRepo) FindByChannelID(channelID string) ([]models.Playlist, error) {
	var playlists []models.Playlist
	err := r.db.Where("channel_id = ?", channelID).Find(&playlists).Error
	return playlists, err
}

// FindLastSyncedByTime finds playlists sorted by last sync time
func (r *PlaylistRepo) FindLastSyncedByTime(limit int, ascending bool) ([]models.Playlist, error) {
	var playlists []models.Playlist
	query := r.db.Order("last_sync " + getSortDirection(ascending))
	if limit > 0 {
		query = query.Limit(limit)
	}
	err := query.Find(&playlists).Error
	return playlists, err
}

// UpdateLastSync updates the last sync timestamp for a playlist
func (r *PlaylistRepo) UpdateLastSync(playlistID string, syncTime time.Time) error {
	return r.db.Model(&models.Playlist{}).Where("playlist_id = ?", playlistID).
		Update("last_sync", syncTime).Error
}

// UpdateItemCount updates the item count for a playlist
func (r *PlaylistRepo) UpdateItemCount(playlistID string, itemCount int) error {
	return r.db.Model(&models.Playlist{}).Where("playlist_id = ?", playlistID).
		Update("item_count", itemCount).Error
}

// FindNeedsSync finds playlists that haven't been synced or need updating
func (r *PlaylistRepo) FindNeedsSync(maxAge time.Duration) ([]models.Playlist, error) {
	var playlists []models.Playlist

	filter := sqlHelper.And().
		Where("last_sync IS NULL", nil).
		Where("last_sync <= ?", time.Now().Add(-maxAge))

	err := r.db.Model(&models.Playlist{}).Where(filter.Build()).Find(&playlists).Error
	return playlists, err
}

// FindByItemCountRange finds playlists within a specific item count range
func (r *PlaylistRepo) FindByItemCountRange(min, max int) ([]models.Playlist, error) {
	var playlists []models.Playlist
	filter := sqlHelper.And().
		Gte("item_count", min).
		Lte("item_count", max)

	err := r.db.Model(&models.Playlist{}).Where(filter.Build()).Find(&playlists).Error
	return playlists, err
}

// DeleteByID deletes a playlist by YouTube playlist ID
func (r *PlaylistRepo) DeleteByID(playlistID string) error {
	return r.db.Where("playlist_id = ?", playlistID).Delete(&models.Playlist{}).Error
}
