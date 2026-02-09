package models

import (
	"fmt"
	"time"
)

var (
	_ Model = QuotaEntry{}
	_ Model = QuotaWindow{}
	_ Model = QuotaStatus{}
	_ Model = UnavailableVideo{}
)

// QuotaEntry represents a single quota consumption entry
type QuotaEntry struct {
	ID           int64     `gorm:"primaryKey;column:id"`
	Operation    string    `gorm:"column:operation;not null"`     // insert, update, delete, fetch, etc.
	ResourceType string    `gorm:"column:resource_type;not null"` // video, playlist, etc.
	ResourceID   string    `gorm:"column:resource_id;not null"`   // video_id, playlist_id
	Cost         int       `gorm:"column:cost;not null"`          // Quota units consumed
	Timestamp    time.Time `gorm:"column:timestamp;not null"`
	WindowID     int64     `gorm:"column:window_id;not null;index"`
}

func (QuotaEntry) Table() string {
	return "quota_entries"
}

func (q QuotaEntry) GetIntID() int64 {
	return q.ID
}

func (q QuotaEntry) GetStringID() string {
	return fmt.Sprint(q.ID)
}

// QuotaWindow represents a 24-hour quota window
type QuotaWindow struct {
	ID          int64     `gorm:"primaryKey;column:id"`
	WindowStart time.Time `gorm:"column:window_start;not null"`
	TotalCost   int64     `gorm:"column:total_cost;default:0"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`
}

func (QuotaWindow) Table() string {
	return "quota_windows"
}

func (q QuotaWindow) GetIntID() int64 {
	return q.ID
}

func (q QuotaWindow) GetStringID() string {
	return fmt.Sprint(q.ID)
}

// QuotaStatus represents current quota status
type QuotaStatus struct {
	DailyLimit     int64     `json:"daily_limit"`
	DailyUsed      int64     `json:"daily_used"`
	DailyRemaining int64     `json:"daily_remaining"`
	WindowStart    time.Time `json:"window_start"` // When current 24h window started
	ResetTime      time.Time `json:"reset_time"`   // When quota resets (24h after window start)
	IsOverQuota    bool      `json:"is_over_quota"`
}

func (QuotaStatus) Table() string {
	return "quota_statuses"
}

func (q QuotaStatus) GetIntID() int64 //blank implementation to satisfy Model interface

func (q QuotaStatus) GetStringID() string //blank implementation to satisfy Model interface

// UnavailableVideo represents a video that couldn't be fetched
type UnavailableVideo struct {
	VideoID   string    `gorm:"primaryKey;column:video_id"`
	Reason    string    `gorm:"column:reason;not null"`
	FirstSeen time.Time `gorm:"column:first_seen;not null"`
	LastSeen  time.Time `gorm:"column:last_seen;not null"`
}

func (UnavailableVideo) Table() string {
	return "unavailable_videos"
}

func (u UnavailableVideo) GetIntID() int64 //blank implementation to satisfy Model interface

func (u UnavailableVideo) GetStringID() string {
	return u.VideoID
}
