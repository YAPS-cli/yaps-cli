package models

import (
	"time"
)

var (
	_ Model = SortOperation{}
)

// SortOperation represents a playlist sort operation
type SortOperation struct {
	ID           int64      `gorm:"primaryKey;column:id"`
	PlaylistID   string     `gorm:"column:playlist_id;not null;index"`
	PlaylistName string     `gorm:"column:playlist_name"`
	Criterion    string     `gorm:"column:criterion;not null"`
	Ascending    bool       `gorm:"column:ascending;not null"`
	TotalVideos  int        `gorm:"column:total_videos;not null"`
	Status       string     `gorm:"column:status;not null;index"` // pending, in_progress, completed, failed
	StartedAt    time.Time  `gorm:"column:started_at;not null"`
	CompletedAt  *time.Time `gorm:"column:completed_at"`
	ErrorMessage string     `gorm:"column:error_message"`
	CreatedAt    time.Time  `gorm:"autoCreateTime"`
	UpdatedAt    time.Time  `gorm:"autoUpdateTime"`
}

func (SortOperation) Table() string {
	return "sort_operations"
}

func (s SortOperation) GetIntID() int64 {
	return s.ID
}

func (s SortOperation) GetStringID() string {
	return s.PlaylistID
}
