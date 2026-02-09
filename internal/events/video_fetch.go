package events

import (
	"encoding/json"
	"time"
)

// EventType defines the type of event
type EventType string

const (
	// Video fetch events
	EventVideoFetchStart      EventType = "video_fetch_start"
	EventVideoFetchProgress   EventType = "video_fetch_progress"
	EventVideoFetchComplete   EventType = "video_fetch_complete"
	EventVideoFetchError     EventType = "video_fetch_error"
	EventVideoUnavailable   EventType = "video_unavailable"

	// Playlist operation events
	EventPlaylistInsertStart  EventType = "playlist_insert_start"
	EventPlaylistInsertComplete EventType = "playlist_insert_complete"
	EventPlaylistDeleteComplete EventType = "playlist_delete_complete"

	// Quota events
	EventQuotaConsume EventType = "quota_consume"
	EventQuotaCheck   EventType = "quota_check"
)

// VideoFetchEvent represents a video fetch progress event
type VideoFetchEvent struct {
	Type      EventType  `json:"type"`
	VideoID   string     `json:"video_id,omitempty"`
	BatchSize int        `json:"batch_size"`
	Progress  int        `json:"progress"`  // Current batch number
	Total     int        `json:"total"`     // Total batches
	Error     string     `json:"error,omitempty"`
	Timestamp time.Time  `json:"timestamp"`
}

// VideoUnavailableEvent represents a video that was not returned by the API
type VideoUnavailableEvent struct {
	Type      EventType `json:"type"`
	VideoID   string    `json:"video_id"`
	BatchNum  int       `json:"batch_num"`
	Timestamp time.Time `json:"timestamp"`
}

// PlaylistOperationEvent represents a playlist operation event
type PlaylistOperationEvent struct {
	Type       EventType `json:"type"`
	PlaylistID string    `json:"playlist_id"`
	VideoID    string    `json:"video_id,omitempty"`
	Position   int64     `json:"position,omitempty"`
	QuotaCost  int       `json:"quota_cost"`
	Error      string    `json:"error,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
}

// QuotaEvent represents a quota tracking event
type QuotaEvent struct {
	Type         EventType `json:"type"`
	Operation    string    `json:"operation"`    // insert, update, delete, fetch
	ResourceType string    `json:"resource_type"` // video, playlist
	ResourceID   string    `json:"resource_id,omitempty"`
	Cost         int       `json:"cost"`          // Quota units consumed
	Remaining    int64     `json:"remaining"`     // Quota remaining after operation
	Timestamp    time.Time `json:"timestamp"`
}

// Marshal converts an event to JSON bytes for pubsub publishing
func MarshalEvent(event interface{}) ([]byte, error) {
	return json.Marshal(event)
}

// UnmarshalEvent parses JSON bytes into an event and determines its type
func UnmarshalEvent(data []byte) (EventType, interface{}, error) {
	var base struct {
		Type EventType `json:"type"`
	}
	if err := json.Unmarshal(data, &base); err != nil {
		return "", nil, err
	}

	switch base.Type {
	case EventVideoFetchStart, EventVideoFetchProgress, EventVideoFetchComplete, EventVideoFetchError:
		var event VideoFetchEvent
		if err := json.Unmarshal(data, &event); err != nil {
			return "", nil, err
		}
		return base.Type, &event, nil

	case EventVideoUnavailable:
		var event VideoUnavailableEvent
		if err := json.Unmarshal(data, &event); err != nil {
			return "", nil, err
		}
		return base.Type, &event, nil

	case EventPlaylistInsertStart, EventPlaylistInsertComplete, EventPlaylistDeleteComplete:
		var event PlaylistOperationEvent
		if err := json.Unmarshal(data, &event); err != nil {
			return "", nil, err
		}
		return base.Type, &event, nil

	case EventQuotaConsume, EventQuotaCheck:
		var event QuotaEvent
		if err := json.Unmarshal(data, &event); err != nil {
			return "", nil, err
		}
		return base.Type, &event, nil

	default:
		return base.Type, nil, nil
	}
}
