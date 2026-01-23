package sort

import (
	"fmt"
	"testing"
	"time"

	"github.com/YAPS-cli/yaps-cli/internal/youtube"
)

// Helper function to create test videos
func makeTestVideo(id string, pos int64, publishedAt string) *youtube.Video {
	t, _ := time.Parse(time.RFC3339, publishedAt)
	return &youtube.Video{
		ID:          id,
		Title:       "Video " + id,
		Position:    pos,
		PublishedAt: t,
		ViewCount:   1000,
		Duration:    time.Minute * 10,
	}
}

// Helper to create test videos with positions
func makeVideosWithPositions(ids []string) []*youtube.Video {
	videos := make([]*youtube.Video, len(ids))
	for i, id := range ids {
		videos[i] = makeTestVideo(id, int64(i), "2024-01-01T00:00:00Z")
	}
	return videos
}

// TestFindLIS tests the LIS algorithm with various sequences
func TestFindLIS(t *testing.T) {
	tests := []struct {
		name     string
		sequence []int
		expected []int
	}{
		{
			name:     "empty sequence",
			sequence: []int{},
			expected: []int{},
		},
		{
			name:     "single element",
			sequence: []int{5},
			expected: []int{0},
		},
		{
			name:     "already sorted",
			sequence: []int{1, 2, 3, 4, 5},
			expected: []int{0, 1, 2, 3, 4},
		},
		{
			name:     "reverse sorted",
			sequence: []int{5, 4, 3, 2, 1},
			expected: []int{0}, // Any single element is valid
		},
		{
			name:     "all same",
			sequence: []int{3, 3, 3, 3},
			expected: []int{0}, // For non-decreasing, should be all
		},
		{
			name:     "simple case",
			sequence: []int{3, 1, 4, 1, 5, 9, 2, 6},
			expected: []int{1, 2, 4, 7}, // 1, 4, 5, 6 at indices 1,2,4,7 (LIS length 4)
		},
		{
			name:     "typical playlist positions",
			sequence: []int{5, 0, 3, 1, 4, 2},
			expected: []int{1, 2, 4}, // 0, 3, 4 at indices 1, 2, 4
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := findLIS(tt.sequence)

			// Check length
			if len(result) != len(tt.expected) {
				t.Errorf("findLIS() length = %v, want %v", len(result), len(tt.expected))
				return
			}

			// Verify the result is actually increasing
			for i := 1; i < len(result); i++ {
				prevIdx, currIdx := result[i-1], result[i]
				if tt.sequence[prevIdx] >= tt.sequence[currIdx] {
					t.Errorf("findLIS() result not strictly increasing: [%d]=%d >= [%d]=%d",
						prevIdx, tt.sequence[prevIdx], currIdx, tt.sequence[currIdx])
				}
			}

			// Check that the expected indices are also a valid LIS
			// (there might be multiple valid LIS of the same length)
			if len(result) == len(tt.expected) {
				for i := 1; i < len(tt.expected); i++ {
					prevIdx, currIdx := tt.expected[i-1], tt.expected[i]
					if tt.sequence[prevIdx] >= tt.sequence[currIdx] {
						t.Errorf("expected sequence not increasing: [%d]=%d >= [%d]=%d",
							prevIdx, tt.sequence[prevIdx], currIdx, tt.sequence[currIdx])
					}
				}
			}
		})
	}
}

// TestFindLISConsistency verifies both LIS implementations give same length results
func TestFindLISConsistency(t *testing.T) {
	sequences := [][]int{
		{1, 2, 3, 4, 5},
		{5, 4, 3, 2, 1},
		{3, 1, 4, 1, 5, 9, 2, 6},
		{10, 22, 9, 33, 21, 50, 41, 60, 80},
		{3, 4, -1, 0, 6, 2, 3},
		{},
		{1},
		{5, 5, 5, 5},
	}

	for _, seq := range sequences {
		t.Run("", func(t *testing.T) {
			fast := findLIS(seq)
			slow := findLISSlow(seq)

			if len(fast) != len(slow) {
				t.Errorf("Fast LIS length = %d, slow LIS length = %d for sequence %v",
					len(fast), len(slow), seq)
			}
		})
	}
}

// TestSmartSort tests the smart sort functionality
func TestSmartSort(t *testing.T) {
	tests := []struct {
		name     string
		videos   []*youtube.Video
		criterion SortCriterion
		ascending bool
		wantMovesGE int // Minimum expected moves (there may be multiple valid LIS)
		wantMovesLE int // Maximum expected moves
	}{
		{
			name:        "empty playlist",
			videos:      []*youtube.Video{},
			criterion:   SortByName,
			ascending:   true,
			wantMovesGE: 0,
			wantMovesLE: 0,
		},
		{
			name: "single video",
			videos: []*youtube.Video{
				makeTestVideo("a", 0, "2024-01-01T00:00:00Z"),
			},
			criterion:   SortByName,
			ascending:   true,
			wantMovesGE: 0,
			wantMovesLE: 0,
		},
		{
			name: "already sorted by name",
			videos: []*youtube.Video{
				makeTestVideo("a", 0, "2024-01-01T00:00:00Z"),
				makeTestVideo("b", 1, "2024-01-02T00:00:00Z"),
				makeTestVideo("c", 2, "2024-01-03T00:00:00Z"),
			},
			criterion:   SortByName,
			ascending:   true,
			wantMovesGE: 0,
			wantMovesLE: 0,
		},
		{
			name: "reverse sorted by name",
			videos: []*youtube.Video{
				makeTestVideo("c", 0, "2024-01-01T00:00:00Z"),
				makeTestVideo("b", 1, "2024-01-02T00:00:00Z"),
				makeTestVideo("a", 2, "2024-01-03T00:00:00Z"),
			},
			criterion:   SortByName,
			ascending:   true,
			wantMovesGE: 2,
			wantMovesLE: 2,
		},
		{
			name: "random order - should find some LIS",
			videos: func() []*youtube.Video {
				return []*youtube.Video{
					makeTestVideo("video_d", 0, "2024-01-01T00:00:00Z"),
					makeTestVideo("video_a", 1, "2024-01-02T00:00:00Z"),
					makeTestVideo("video_c", 2, "2024-01-03T00:00:00Z"),
					makeTestVideo("video_b", 3, "2024-01-04T00:00:00Z"),
				}
			}(),
			criterion:   SortByName,
			ascending:   true,
			wantMovesGE: 2, // At least 2 videos need to move
			wantMovesLE: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := SortOptions{
				Criterion: tt.criterion,
				Ascending: tt.ascending,
			}

			result := SmartSort(tt.videos, opts)

			// Check basic fields
			if result.TotalVideos != len(tt.videos) {
				t.Errorf("TotalVideos = %d, want %d", result.TotalVideos, len(tt.videos))
			}

			// Check LIS length is valid
			if result.LISLength < 0 || result.LISLength > result.TotalVideos {
				t.Errorf("LISLength = %d, want between 0 and %d", result.LISLength, result.TotalVideos)
			}

			// Check moves required
			if result.MovesRequired < tt.wantMovesGE || result.MovesRequired > tt.wantMovesLE {
				t.Errorf("MovesRequired = %d, want between %d and %d",
					result.MovesRequired, tt.wantMovesGE, tt.wantMovesLE)
			}

			// Verify LIS + moves = total
			if result.LISLength+len(result.NeedMove) != result.TotalVideos {
				t.Errorf("LISLength(%d) + NeedMove(%d) != TotalVideos(%d)",
					result.LISLength, len(result.NeedMove), result.TotalVideos)
			}

			// Verify quota calculations
			expectedQuotaForNew := len(tt.videos)*50 + 1
			if result.QuotaForNewList != expectedQuotaForNew {
				t.Errorf("QuotaForNewList = %d, want %d", result.QuotaForNewList, expectedQuotaForNew)
			}

			expectedQuotaForMoves := result.MovesRequired * 50
			if result.QuotaForMoves != expectedQuotaForMoves {
				t.Errorf("QuotaForMoves = %d, want %d", result.QuotaForMoves, expectedQuotaForMoves)
			}

			expectedSavings := result.QuotaForNewList - result.QuotaForMoves
			if result.QuotaSavings != expectedSavings {
				t.Errorf("QuotaSavings = %d, want %d", result.QuotaSavings, expectedSavings)
			}

			// Verify sorted videos is actually sorted
			if len(result.SortedVideos) > 1 {
				for i := 1; i < len(result.SortedVideos); i++ {
					prev, curr := result.SortedVideos[i-1], result.SortedVideos[i]
					var isCorrect bool
					switch tt.criterion {
					case SortByName:
						if tt.ascending {
							isCorrect = prev.Title <= curr.Title
						} else {
							isCorrect = prev.Title >= curr.Title
						}
					case SortByDate:
						if tt.ascending {
							isCorrect = prev.PublishedAt.Before(curr.PublishedAt) || prev.PublishedAt.Equal(curr.PublishedAt)
						} else {
							isCorrect = prev.PublishedAt.After(curr.PublishedAt) || prev.PublishedAt.Equal(curr.PublishedAt)
						}
					}
					if !isCorrect {
						t.Errorf("SortedVideos not correctly sorted at position %d", i)
					}
				}
			}
		})
	}
}

// TestMinimalMovesToSort tests the minimal moves calculation
func TestMinimalMovesToSort(t *testing.T) {
	videos := []*youtube.Video{
		makeTestVideo("c", 0, "2024-01-01T00:00:00Z"),
		makeTestVideo("a", 1, "2024-01-02T00:00:00Z"),
		makeTestVideo("b", 2, "2024-01-03T00:00:00Z"),
	}

	moves := MinimalMovesToSort(videos, SortByName)

	// With videos in order c, a, b and sorting alphabetically:
	// Target order: a(0), b(1), c(2)
	// Current: c at 0 (wants 2), a at 1 (wants 0), b at 2 (wants 1)
	// LIS could be just one video, or two depending on the sequence
	if moves < 1 || moves > 3 {
		t.Errorf("MinimalMovesToSort = %d, want between 1 and 3", moves)
	}
}

// TestQuotaEstimate tests quota estimation
func TestQuotaEstimate(t *testing.T) {
	videos := makeVideosWithPositions([]string{"a", "b", "c", "d", "e"})

	estimate := EstimateQuota(videos, SortByName)

	// Create new playlist: 5 videos * 50 + 1 = 251
	if estimate.CreateNewPlaylist != 251 {
		t.Errorf("CreateNewPlaylist = %d, want 251", estimate.CreateNewPlaylist)
	}

	// Update in place: worst case 5 * 50 = 250
	if estimate.UpdateInPlace != 250 {
		t.Errorf("UpdateInPlace = %d, want 250", estimate.UpdateInPlace)
	}

	// Smart LIS should be <= UpdateInPlace
	if estimate.SmartLIS > estimate.UpdateInPlace {
		t.Errorf("SmartLIS = %d should be <= UpdateInPlace = %d",
			estimate.SmartLIS, estimate.UpdateInPlace)
	}

	// Smart LIS should be >= 0
	if estimate.SmartLIS < 0 {
		t.Errorf("SmartLIS = %d should be >= 0", estimate.SmartLIS)
	}
}

// TestSmartSortResultString tests the String() output
func TestSmartSortResultString(t *testing.T) {
	videos := makeVideosWithPositions([]string{"a", "b", "c"})
	opts := SortOptions{Criterion: SortByName, Ascending: true}
	result := SmartSort(videos, opts)

	s := result.String()
	if s == "" {
		t.Error("String() returned empty string")
	}

	// Should contain key information
	expectedSubstrings := []string{
		"Smart Sort Analysis",
		"LIS Length",
	}

	for _, substr := range expectedSubstrings {
		if !contains(s, substr) {
			t.Errorf("String() output should contain %q", substr)
		}
	}
}

// TestAlreadySortedPlaylist tests edge case of already sorted playlist
func TestAlreadySortedPlaylist(t *testing.T) {
	videos := []*youtube.Video{
		makeTestVideo("a", 0, "2024-01-01T00:00:00Z"),
		makeTestVideo("b", 1, "2024-01-02T00:00:00Z"),
		makeTestVideo("c", 2, "2024-01-03T00:00:00Z"),
		makeTestVideo("d", 3, "2024-01-04T00:00:00Z"),
	}

	opts := SortOptions{Criterion: SortByName, Ascending: true}
	result := SmartSort(videos, opts)

	// Already sorted, so LIS should be all videos
	if result.LISLength != len(videos) {
		t.Errorf("Already sorted playlist: LISLength = %d, want %d",
			result.LISLength, len(videos))
	}

	if result.MovesRequired != 0 {
		t.Errorf("Already sorted playlist: MovesRequired = %d, want 0", result.MovesRequired)
	}

	if result.QuotaSavings != result.QuotaForNewList {
		t.Errorf("Already sorted playlist: should save all quota, savings = %d, new list = %d",
			result.QuotaSavings, result.QuotaForNewList)
	}

	// Check strategy message
	strategy := result.GetOptimalStrategy()
	if !contains(strategy, "already") {
		t.Errorf("Strategy should mention already sorted, got: %s", strategy)
	}
}

// TestReverseSortedPlaylist tests edge case of reverse sorted playlist
func TestReverseSortedPlaylist(t *testing.T) {
	videos := []*youtube.Video{
		makeTestVideo("d", 0, "2024-01-01T00:00:00Z"),
		makeTestVideo("c", 1, "2024-01-02T00:00:00Z"),
		makeTestVideo("b", 2, "2024-01-03T00:00:00Z"),
		makeTestVideo("a", 3, "2024-01-04T00:00:00Z"),
	}

	opts := SortOptions{Criterion: SortByName, Ascending: true}
	result := SmartSort(videos, opts)

	// Reverse sorted has LIS of 1 (any single element)
	if result.LISLength < 1 {
		t.Errorf("Reverse sorted playlist: LISLength = %d, want >= 1", result.LISLength)
	}

	// Should need to move most videos
	if result.MovesRequired < 3 {
		t.Errorf("Reverse sorted playlist: MovesRequired = %d, want >= 3", result.MovesRequired)
	}
}

// TestLargePlaylist tests performance with a larger playlist
func TestLargePlaylist(t *testing.T) {
	// Create 100 videos
	videos := make([]*youtube.Video, 100)
	for i := 0; i < 100; i++ {
		videos[i] = makeTestVideo(
			fmt.Sprintf("video_%03d", i),
			int64(i),
			"2024-01-01T00:00:00Z",
		)
	}

	opts := SortOptions{Criterion: SortByName, Ascending: true}
	result := SmartSort(videos, opts)

	// Check basic invariants
	if result.TotalVideos != 100 {
		t.Errorf("TotalVideos = %d, want 100", result.TotalVideos)
	}

	if result.LISLength < 1 || result.LISLength > 100 {
		t.Errorf("LISLength = %d, want between 1 and 100", result.LISLength)
	}

	if result.MovesRequired+result.LISLength != 100 {
		t.Errorf("MovesRequired(%d) + LISLength(%d) != 100",
			result.MovesRequired, result.LISLength)
	}

	// Verify quota calculations
	if result.QuotaForNewList != 100*50+1 {
		t.Errorf("QuotaForNewList = %d, want %d", result.QuotaForNewList, 100*50+1)
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		len(s) > len(substr) && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// BenchmarkFindLIS benchmarks the O(n log n) LIS implementation
func BenchmarkFindLIS(b *testing.B) {
	// Create a sequence of 1000 elements
	sequence := make([]int, 1000)
	for i := range sequence {
		sequence[i] = 1000 - i // Reverse sorted for worst case
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		findLIS(sequence)
	}
}

// BenchmarkSmartSort benchmarks the entire smart sort operation
func BenchmarkSmartSort(b *testing.B) {
	// Create 100 videos
	videos := make([]*youtube.Video, 100)
	for i := 0; i < 100; i++ {
		videos[i] = makeTestVideo(
			fmt.Sprintf("video_%03d", i),
			int64(i),
			"2024-01-01T00:00:00Z",
		)
	}

	opts := SortOptions{Criterion: SortByName, Ascending: true}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		SmartSort(videos, opts)
	}
}
