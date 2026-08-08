package models

import (
	"time"
)

var (
	_ Model = VideoDB{}
)

// VideoDB represents a video stored in the database from any playlist
type VideoDB struct {
	ID           string    `gorm:"primaryKey;column:video_id"`
	Title        string    `gorm:"column:title"`
	Description  string    `gorm:"column:description"`
	ViewCount    int64     `gorm:"column:view_count;not null"`
	PublishedAt  time.Time `gorm:"column:published_at;not null;index"`
	Duration     string    `gorm:"column:duration;not null"` // ISO 8601 format
	Category     string    `gorm:"column:category;default:'';not null"` // YAPS-only category, empty by default
	ChannelID    string    `gorm:"column:channel_id;not null"`
	ChannelTitle string    `gorm:"column:channel_title;not null"`
	PlaylistID   int64     `gorm:"column:playlist_id;not null;index"` // Reference to playlists table
	LastSync     time.Time `gorm:"column:last_sync;not null;index"`
	CreatedAt    time.Time `gorm:"autoCreateTime"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime"`
}

func (v VideoDB) Table() string {
	return "videos"
}

func (v VideoDB) GetIntID() int64 {
	return 0
}

func (v VideoDB) GetStringID() string {
	return v.ID
}