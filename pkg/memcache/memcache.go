package memcache

import (
	"fmt"
	"sync"

	"yaps-cli/internal/models"
)

// Cache is an in-memory cache for video information.
type Cache struct {
	mu     sync.RWMutex
	videos map[string]*models.CachedVideoInfo
}

// New creates a new in-memory cache.
func New() (*Cache, error) {
	return &Cache{
		videos: make(map[string]*models.CachedVideoInfo),
	}, nil
}

// AddVideo adds or updates a video in the cache.
func (c *Cache) AddVideo(videoID string, info *models.CachedVideoInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.videos[videoID] = info
}

// GetVideo retrieves a video from the cache by its ID.
func (c *Cache) GetVideo(videoID string) (*models.CachedVideoInfo, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	info, exists := c.videos[videoID]
	return info, exists
}

// AddVideos initializes the cache with a batch of videos.
func (c *Cache) AddVideos(videos map[string]*models.Video) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, info := range videos {
		c.videos[id] = info.ToCachedInfo()
	}
}

// LoadVideos initializes the cache with a batch of videos.
func (c *Cache) LoadVideos(videos map[string]*models.CachedVideoInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, info := range videos {
		c.videos[id] = info
	}
}

// GetAllVideos retrieves all videos from the cache.
func (c *Cache) GetAllVideos() map[string]*models.CachedVideoInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	copy := make(map[string]*models.CachedVideoInfo, len(c.videos))
	for id, info := range c.videos {
		copy[id] = info
	}
	return copy
}

// GetVideoCache retrieves a single video from the cache by its ID.
func (c *Cache) GetVideoCache(videoID string) (*models.CachedVideoInfo, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if video, exists := c.videos[videoID]; exists {
		return video, nil
	}
	return nil, fmt.Errorf("video not found in cache: %s", videoID)
}

// GetVideoCacheBatch retrieves multiple videos from the cache by their IDs.
func (c *Cache) GetVideoCacheBatch(videoIDs []string) (map[string]*models.CachedVideoInfo, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make(map[string]*models.CachedVideoInfo)
	for _, id := range videoIDs {
		if video, exists := c.videos[id]; exists {
			result[id] = video
		} else {
			return nil, fmt.Errorf("video not found in cache: %s", id)
		}
	}
	return result, nil
}

// UpsertVideoCache adds or updates a video in the cache.
func (c *Cache) UpsertVideoCache(videoID, title string, viewCount int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.videos[videoID]; !exists {
		c.videos[videoID] = &models.CachedVideoInfo{
			VideoID:   videoID,
			Title:     title,
			ViewCount: viewCount,
		}
	} else {
		c.videos[videoID].Title = title
		c.videos[videoID].ViewCount = viewCount
	}
	return nil
}
