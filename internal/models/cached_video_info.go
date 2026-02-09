package models

import (
	"time"
)

var (
	_ Model = CachedVideoInfo{}
)

// CachedVideoInfo represents cached video information (title and view count)
type CachedVideoInfo struct {
	VideoID     string    `gorm:"primaryKey;column:video_id"`
	Title       string    `gorm:"column:title"`
	Description string    `gorm:"column:description"`
	ViewCount   int64     `gorm:"column:view_count;not null"`
	UpdatedAt   time.Time `gorm:"column:updated_at;not null;index"`
}

func (c CachedVideoInfo) Table() string {
	return "video_cache"
}

func (c CachedVideoInfo) GetIntID() int64 //blank implementation to satisfy Model interface

func (c CachedVideoInfo) GetStringID() string {
	return c.VideoID
}
