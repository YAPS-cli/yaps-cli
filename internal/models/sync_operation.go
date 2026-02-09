package models

import (
	"time"
)

var (
	_ Model = SyncOperation{}
	_ Model = Playlist{}
	_ Model = Video{}
	_ Model = APIKey{}
	_ Model = Key{}
)

// SyncOperation represents a sync operation
type SyncOperation struct {
	ID              int64      `gorm:"primaryKey;column:id"`
	PlaylistID      int64      `gorm:"column:playlist_id;not null;index"`
	OperationType   string     `gorm:"column:operation_type;not null"` // 'full_sync', 'incremental'
	Status          string     `gorm:"column:status;not null;index"`   // 'pending', 'in_progress', 'completed', 'failed'
	VideosProcessed int        `gorm:"column:videos_processed;default:0"`
	VideosAdded     int        `gorm:"column:videos_added;default:0"`
	VideosUpdated   int        `gorm:"column:videos_updated;default:0"`
	QuotaUsed       int        `gorm:"column:quota_used;default:0"`
	StartedAt       time.Time  `gorm:"column:started_at;not null"`
	CompletedAt     *time.Time `gorm:"column:completed_at"`
}

func (SyncOperation) Table() string {
	return "sync_operations"
}

func (s SyncOperation) GetIntID() int64 {
	return s.ID
}

// Playlist represents a synced playlist
type Playlist struct {
	ID           int64      `gorm:"primaryKey;column:id"`
	PlaylistID   string     `gorm:"column:playlist_id;uniqueIndex;not null"`
	Title        string     `gorm:"column:title"`
	Description  string     `gorm:"column:description"`
	ChannelID    string     `gorm:"column:channel_id"`
	ChannelTitle string     `gorm:"column:channel_title"`
	ItemCount    int        `gorm:"column:item_count;default:0"`
	LastSync     *time.Time `gorm:"column:last_sync"`
	CreatedAt    time.Time  `gorm:"autoCreateTime"`
	UpdatedAt    time.Time  `gorm:"autoUpdateTime"`
}

func (Playlist) Table() string {
	return "playlists"
}

func (p Playlist) GetIntID() int64 {
	return p.ID
}

// Video represents a synced video
type Video struct {
	ID           int64      `gorm:"primaryKey;column:id"`
	VideoID      string     `gorm:"column:video_id;uniqueIndex;not null"`
	PlaylistID   int64      `gorm:"column:playlist_id;not null;index"`
	Title        string     `gorm:"column:title"`
	Description  string     `gorm:"column:description"`
	ChannelID    string     `gorm:"column:channel_id"`
	ChannelTitle string     `gorm:"column:channel_title"`
	PublishedAt  time.Time  `gorm:"column:published_at"`
	ViewCount    int64      `gorm:"column:view_count;default:0"`
	LikeCount    int64      `gorm:"column:like_count;default:0"`
	Duration     string     `gorm:"column:duration"` // ISO 8601
	Category     string     `gorm:"column:category"`
	Tags         string     `gorm:"column:tags"` // JSON array
	LastSync     *time.Time `gorm:"column:last_sync"`
	CreatedAt    time.Time  `gorm:"autoCreateTime"`
	UpdatedAt    time.Time  `gorm:"autoUpdateTime"`
}

func (Video) Table() string {
	return "videos"
}

func (v Video) GetIntID() int64 {
	return v.ID
}

// APIKey represents an API key for non-authed requests
type APIKey struct {
	ID         int64      `gorm:"primaryKey;column:id"`
	KeyValue   string     `gorm:"column:key_value;uniqueIndex;not null"`
	QuotaUsed  int        `gorm:"column:quota_used;default:0"`
	QuotaLimit int        `gorm:"column:quota_limit;default:10000"`
	CreatedAt  time.Time  `gorm:"autoCreateTime"`
	LastUsed   *time.Time `gorm:"column:last_used"`
}

func (APIKey) Table() string {
	return "api_keys"
}

func (a APIKey) GetIntID() int64 {
	return a.ID
}

// SyncOperationUpdate contains update data for sync operations
type SyncOperationUpdate struct {
	VideosProcessed int
	VideosAdded     int
	VideosUpdated   int
	QuotaUsed       int
	CompletedAt     *time.Time
}

func (Key) Table() string {
	return "keys"
}

func (k Key) GetIntID() int64 {
	return k.ID
}

// Key represents an API key in the database
type Key struct {
	ID         int64     `gorm:"primaryKey"`
	Value      string    `gorm:"column:key_value"`
	QuotaUsed  int       `gorm:"column:quota_used"`
	QuotaLimit int       `gorm:"column:quota_limit"`
	LastUsed   time.Time `gorm:"column:last_used"`
	CreatedAt  time.Time `gorm:"autoCreateTime"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime"`
}

func (v Video) ToCachedInfo() *CachedVideoInfo {
	return &CachedVideoInfo{
		VideoID:     v.VideoID,
		Title:       v.Title,
		Description: v.Description,
		ViewCount:   v.ViewCount,
		UpdatedAt:   time.Now(),
	}
}
