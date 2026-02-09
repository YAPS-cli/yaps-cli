package models

import (
	"time"
)

var (
	_ Model = FailedVideo{}
)

// FailedVideo represents a video that failed during processing
type FailedVideo struct {
	ID              int64     `gorm:"primaryKey;column:id"`
	SortOperationID int64     `gorm:"column:sort_operation_id;not null;index"`
	VideoID         string    `gorm:"column:video_id;not null;index"`
	FailureReason   string    `gorm:"column:failure_reason;not null"`
	Attempts        int       `gorm:"column:attempts;not null"`
	CreatedAt       time.Time `gorm:"autoCreateTime"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime"`
}

func (FailedVideo) Table() string {
	return "failed_videos"
}

func (f FailedVideo) GetIntID() int64 {
	return f.ID
}

func (f FailedVideo) GetStringID() string {
	return f.VideoID
}
