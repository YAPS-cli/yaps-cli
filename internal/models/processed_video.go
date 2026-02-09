package models

import (
	"time"
)

var (
	_ Model = ProcessedVideo{}
)

// ProcessedVideo represents a video that has been processed in a sort operation
type ProcessedVideo struct {
	ID              int64     `gorm:"primaryKey;column:id"`
	SortOperationID int64     `gorm:"column:sort_operation_id;not null;index"`
	VideoID         string    `gorm:"column:video_id;not null;index"`
	OldPosition     int64     `gorm:"column:old_position;not null"`
	NewPosition     int64     `gorm:"column:new_position;not null"`
	Status          string    `gorm:"column:status;not null;index"` // success, failed
	QuotaCost       int       `gorm:"column:quota_cost;not null"`
	ErrorMessage    string    `gorm:"column:error_message"`
	CreatedAt       time.Time `gorm:"autoCreateTime"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime"`
}

func (ProcessedVideo) Table() string {
	return "processed_videos"
}

func (p ProcessedVideo) GetIntID() int64 {
	return p.ID
}

func (p ProcessedVideo) GetStringID() string {
	return p.VideoID
}
