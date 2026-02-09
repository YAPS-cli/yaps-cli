package memcache

import (
	"testing"

	"yaps-cli/internal/models"

	"github.com/stretchr/testify/assert"
)

func TestCache(t *testing.T) {
	cache, err := New()
	assert.NoError(t, err, "Cache initialization should not return an error")

	// Test AddVideo and GetVideo
	video := &models.CachedVideoInfo{
		Title:     "Test Video",
		ViewCount: 12345,
	}
	cache.AddVideo("video1", video)

	retrieved, exists := cache.GetVideo("video1")
	assert.True(t, exists, "Video should exist in cache")
	assert.Equal(t, video.Title, retrieved.Title, "Video title should match")
	assert.Equal(t, video.ViewCount, retrieved.ViewCount, "Video view count should match")

	// Test LoadVideos
	videos := map[string]*models.CachedVideoInfo{
		"video2": {Title: "Video 2", ViewCount: 200},
		"video3": {Title: "Video 3", ViewCount: 300},
	}
	cache.LoadVideos(videos)

	retrieved, exists = cache.GetVideo("video2")
	assert.True(t, exists, "Video2 should exist in cache")
	assert.Equal(t, "Video 2", retrieved.Title, "Video2 title should match")
	assert.Equal(t, int64(200), retrieved.ViewCount, "Video2 view count should match")

	retrieved, exists = cache.GetVideo("video3")
	assert.True(t, exists, "Video3 should exist in cache")
	assert.Equal(t, "Video 3", retrieved.Title, "Video3 title should match")
	assert.Equal(t, int64(300), retrieved.ViewCount, "Video3 view count should match")

	// Test GetAllVideos
	allVideos := cache.GetAllVideos()
	assert.Len(t, allVideos, 3, "Cache should contain 3 videos")
	assert.Contains(t, allVideos, "video1", "Cache should contain video1")
	assert.Contains(t, allVideos, "video2", "Cache should contain video2")
	assert.Contains(t, allVideos, "video3", "Cache should contain video3")
}
