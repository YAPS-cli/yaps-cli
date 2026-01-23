package sort

import (
	"fmt"

	"github.com/YAPS-cli/yaps-cli/internal/youtube"
)

// MoveOperation represents a single move operation for a video
type MoveOperation struct {
	VideoID    string
	FromPos    int64 // Original position in playlist
	ToPos      int64 // Target position in sorted order
	QuotaCost  int   // API quota cost (50 for insert/update)
}

// SmartSortResult contains the result of smart sorting analysis
type SmartSortResult struct {
	// Videos in their sorted order
	SortedVideos []*youtube.Video
	// LIS - videos already in correct relative order (no moves needed)
	AlreadyCorrect []*youtube.Video
	// Videos that need to be moved
	NeedMove []*youtube.Video
	// Move operations to execute (optimized for minimal quota)
	Moves []MoveOperation
	// Quota estimates
	QuotaForMoves    int
	QuotaForNewList  int
	QuotaSavings     int
	// Statistics
	LISLength        int
	TotalVideos      int
	MovesRequired    int
}

// SmartSort analyzes videos and determines the optimal sorting strategy
// using the Longest Increasing Subsequence (LIS) algorithm to minimize API quota usage.
//
// The key insight: videos already in the correct relative order don't need to be moved.
// By finding the LIS, we can minimize the number of insert operations (50 quota each).
func SmartSort(videos []*youtube.Video, opts SortOptions) *SmartSortResult {
	// Handle empty case - still need quota for playlist creation
	if len(videos) == 0 {
		return &SmartSortResult{
			SortedVideos:    []*youtube.Video{},
			QuotaForNewList:  1, // Just playlist creation
			QuotaForMoves:    0,
			QuotaSavings:     1,
		}
	}

	// Sort to get the target order
	sorted := Sort(videos, opts)

	// Create a map from video ID to its target position
	targetPos := make(map[string]int64)
	for i, v := range sorted {
		targetPos[v.ID] = int64(i)
	}

	// Get current positions (from original playlist)
	currentPos := make(map[string]int64)
	for _, v := range videos {
		currentPos[v.ID] = v.Position
	}

	// Create a sequence of target positions in the current order
	// This represents what we want to achieve
	sequence := make([]int, len(videos))
	for i, v := range videos {
		sequence[i] = int(targetPos[v.ID])
	}

	// Find LIS - these videos are already in correct relative order
	lisIndices := findLIS(sequence)

	// Create result
	result := &SmartSortResult{
		SortedVideos:    sorted,
		TotalVideos:     len(videos),
		LISLength:       len(lisIndices),
		AlreadyCorrect:  make([]*youtube.Video, 0, len(lisIndices)),
		NeedMove:        make([]*youtube.Video, 0),
		Moves:           make([]MoveOperation, 0),
	}

	// Mark LIS videos as already correct
	lisSet := make(map[int]bool)
	for _, idx := range lisIndices {
		lisSet[idx] = true
		result.AlreadyCorrect = append(result.AlreadyCorrect, videos[idx])
	}

	// Videos not in LIS need to be moved
	for i, v := range videos {
		if !lisSet[i] {
			result.NeedMove = append(result.NeedMove, v)
		}
	}

	// Calculate quota estimates
	// Option 1: Create new playlist (50 per insert + 1 for playlist creation)
	result.QuotaForNewList = (len(videos) * 50) + 1

	// Option 2: Only move videos not in LIS (50 per insert)
	result.MovesRequired = len(result.NeedMove)
	result.QuotaForMoves = result.MovesRequired * 50

	// Calculate savings
	result.QuotaSavings = result.QuotaForNewList - result.QuotaForMoves

	// Generate optimized move operations
	// Strategy: Remove non-LIS videos, then insert them in correct positions
	// For minimal quota, we'll track what needs to be moved where
	for i, v := range videos {
		if !lisSet[i] {
			result.Moves = append(result.Moves, MoveOperation{
				VideoID:   v.ID,
				FromPos:   v.Position,
				ToPos:     targetPos[v.ID],
				QuotaCost: 50,
			})
		}
	}

	return result
}

// findLIS finds the Longest Increasing Subsequence using O(n log n) algorithm
// Returns the indices of elements in the LIS
func findLIS(sequence []int) []int {
	if len(sequence) == 0 {
		return []int{}
	}

	n := len(sequence)

	// For each element, store the index of the previous element in the LIS
	prev := make([]int, n)
	// For each length, store the index of the ending element
	tailIndices := make([]int, n+1)
	// For each index, store the length of LIS ending at that index
	lisLength := make([]int, n)

	// Initialize
	for i := range prev {
		prev[i] = -1
		lisLength[i] = 1
	}
	for i := range tailIndices {
		tailIndices[i] = -1
	}

	// Length of longest LIS found so far
	longest := 1
	tailIndices[1] = 0

	for i := 1; i < n; i++ {
		// Binary search for the largest tailIndices[j] < sequence[i]
		j := binarySearchTail(sequence, tailIndices, longest, sequence[i])

		if j == 0 {
			// sequence[i] is smaller than all tails, start new LIS
			lisLength[i] = 1
			tailIndices[1] = i
			prev[i] = -1
		} else {
			// Extend LIS of length j with sequence[i]
			lisLength[i] = lisLength[tailIndices[j]] + 1
			prev[i] = tailIndices[j]
			tailIndices[j+1] = i

			if lisLength[i] > longest {
				longest = lisLength[i]
			}
		}
	}

	// Reconstruct LIS by following prev pointers
	lis := make([]int, longest)
	k := tailIndices[longest]
	for i := longest - 1; i >= 0 && k != -1; i-- {
		lis[i] = k
		k = prev[k]
	}

	return lis
}

// binarySearchTail finds the largest j such that tailIndices[j] < key
func binarySearchTail(sequence []int, tailIndices []int, length, key int) int {
	left, right := 1, length

	for left <= right {
		mid := (left + right) / 2
		if tailIndices[mid] == -1 {
			right = mid - 1
			continue
		}
		if sequence[tailIndices[mid]] < key {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return right
}

// findLISSlow is a simpler O(n²) implementation for testing
// This is easier to verify correctness against
func findLISSlow(sequence []int) []int {
	n := len(sequence)
	if n == 0 {
		return []int{}
	}

	// dp[i] = length of LIS ending at index i
	dp := make([]int, n)
	// prev[i] = previous index in LIS ending at i
	prev := make([]int, n)

	for i := range dp {
		dp[i] = 1
		prev[i] = -1
	}

	maxLength := 1
	maxIndex := 0

	for i := 1; i < n; i++ {
		for j := 0; j < i; j++ {
			if sequence[j] < sequence[i] && dp[j]+1 > dp[i] {
				dp[i] = dp[j] + 1
				prev[i] = j
			}
		}
		if dp[i] > maxLength {
			maxLength = dp[i]
			maxIndex = i
		}
	}

	// Reconstruct LIS
	lis := make([]int, maxLength)
	k := maxIndex
	for i := maxLength - 1; i >= 0 && k != -1; i-- {
		lis[i] = k
		k = prev[k]
	}

	return lis
}

// GetOptimalStrategy returns a human-readable recommendation for the optimal strategy
func (r *SmartSortResult) GetOptimalStrategy() string {
	if r.TotalVideos == 0 {
		return "No videos to sort"
	}

	savings := float64(r.QuotaSavings) / float64(r.QuotaForNewList) * 100

	if r.MovesRequired == 0 {
		return "✓ Videos already in sorted order! No quota needed."
	}

	if savings < 10 {
		return fmt.Sprintf("Create new playlist recommended (savings: %.0f%% < 10%% threshold)", savings)
	}

	if savings > 50 {
		return fmt.Sprintf("Strong recommendation for LIS-based sorting (saves %.0f%% quota, %d videos)", savings, r.MovesRequired)
	}

	return fmt.Sprintf("LIS-based sorting recommended (saves %d quota = %.0f%%)", r.QuotaSavings, savings)
}

// String returns a detailed string representation of the SmartSortResult
func (r *SmartSortResult) String() string {
	if r.TotalVideos == 0 {
		return "No videos to sort"
	}

	s := fmt.Sprintf("Smart Sort Analysis (%d videos)\n", r.TotalVideos)
	s += fmt.Sprintf("├─ LIS Length: %d videos already in correct order\n", r.LISLength)
	s += fmt.Sprintf("├─ Videos to move: %d\n", r.MovesRequired)

	if r.MovesRequired > 0 {
		s += fmt.Sprintf("├─ Quota - Create new playlist: %d\n", r.QuotaForNewList)
		s += fmt.Sprintf("├─ Quota - Move only (LIS): %d\n", r.QuotaForMoves)
		s += fmt.Sprintf("├─ Quota saved: %d (%.1f%%)\n", r.QuotaSavings,
			float64(r.QuotaSavings)/float64(r.QuotaForNewList)*100)
	}

	s += fmt.Sprintf("└─ Strategy: %s", r.GetOptimalStrategy())

	return s
}

// MinimalMovesToSort returns the minimum number of move operations required
// to achieve the sorted order. This is useful for quota estimation.
func MinimalMovesToSort(videos []*youtube.Video, criterion SortCriterion) int {
	opts := SortOptions{Criterion: criterion, Ascending: true}
	result := SmartSort(videos, opts)
	return result.MovesRequired
}

// QuotaEstimate returns quota estimates for different sorting strategies
type QuotaEstimate struct {
	CreateNewPlaylist int // Quota for creating a new playlist
	UpdateInPlace     int // Quota for updating positions in place
	SmartLIS          int // Quota for LIS-based minimal moves
}

// EstimateQuota returns quota estimates for all sorting strategies
func EstimateQuota(videos []*youtube.Video, criterion SortCriterion) *QuotaEstimate {
	opts := SortOptions{Criterion: criterion, Ascending: true}
	result := SmartSort(videos, opts)

	return &QuotaEstimate{
		CreateNewPlaylist: result.QuotaForNewList,
		UpdateInPlace:     len(videos) * 50, // Worst case: move everything
		SmartLIS:          result.QuotaForMoves,
	}
}
