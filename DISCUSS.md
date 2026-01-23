# YouTube API Quota Limit Discussion

## Background

- YouTube API is limited to 10,000 quotas per day
- add/delete/update operations take ~50 quotas each
- It's possible to delete a single video from a playlist
- It's possible to insert at a given index on the playlist
- Sorting by delete + re-add would take 100 quota per item
- This limits to a max of ~99 reorderings if any quota was used for listing

## Authentication Strategy: API Key vs OAuth2

### Key Insight: Public Data Doesn't Require OAuth2

**Public data operations** (read-only, no user data):
- `videos.list` - Get video details
- `playlists.list` - Get public playlist metadata
- `playlistItems.list` - Get playlist items (for public playlists)
- `search.list` - Search for content

**These operations only need an API Key, not OAuth2!**

### Operations Requiring OAuth2

**User-specific operations** (read/write user data):
- `playlists.insert` - Create a new playlist
- `playlistItems.insert` - Add videos to a playlist
- `playlistItems.update` - Update playlist item positions
- `playlistItems.delete` - Remove items from a playlist
- `playlists.list` with `mine=true` - Get user's playlists

### Implementation Strategy

**Two-tier authentication:**

1. **API Key for read operations** (public data)
   - Fetching video details
   - Fetching public playlist items
   - No user consent needed
   - Simpler setup

2. **OAuth2 for write operations** (user data)
   - Creating playlists
   - Inserting/updating playlist items
   - Requires user authentication
   - Current implementation

### How to Get a YouTube Data API Key

**Step-by-step:**

1. **Go to Google Cloud Console**
   - Visit: https://console.cloud.google.com/
   - Create a new project or select existing one

2. **Enable YouTube Data API v3**
   - Navigate to: APIs & Services → Library
   - Search for "YouTube Data API v3"
   - Click "Enable"

3. **Create API Key**
   - Navigate to: APIs & Services → Credentials
   - Click "Create Credentials" → "API Key"
   - Copy the generated key

4. **Restrict the Key (Recommended)**
   - Click on the API key to edit
   - Under "Application restrictions", choose:
     - "IP addresses" if running from a server
     - "None" for CLI usage (but set API restrictions)
   - Under "API restrictions", select "YouTube Data API v3" only
   - Save

5. **Store the Key**
   ```bash
   # Add to config (new field)
   yaps config set api_key YOUR_API_KEY_HERE
   ```

### Config Schema Update

**New config fields:**
```go
type Config struct {
    // OAuth2 credentials (for write operations)
    ClientID     string `json:"client_id"`
    ClientSecret string `json:"client_secret"`
    RefreshToken string `json:"refresh_token"`
    Encrypted    bool   `json:"encrypted"`

    // API Key (for read operations) - NEW
    APIKey string `json:"api_key"`
}
```

### Quota Separation

**Important:** API keys and OAuth2 credentials **share the same quota pool** for a given project.

- If both use the same Google Cloud Project: 10,000 quota total
- If using separate projects: Each gets 10,000 quota

**Recommendation:** Use the same project for both to track total quota usage accurately.

### CLI Usage Flow

```bash
# Setup (one-time)
yaps config set api_key YOUR_API_KEY
yaps config  # Run OAuth2 flow for write operations

# Sorting automatically uses:
# - API Key for fetching video details (read)
# - OAuth2 for creating playlist and inserting videos (write)
```

## Proposed Solution Strategy

### Case 1: Playlist has < 200 items
- Creating a new playlist from scratch should work within quota
- Use **goroutines for batch insert** to speed up the process
- **Error handling**: Log failed insertions to a file/database for retry

### Case 2: Playlist has > 200 items
- Check how many items need sorting using LIS (Longest Increasing Subsequence)
- Calculate NLIS (N - LIS) = items that need to be moved
- If NLIS < 100: sorting is doable within quota
- Use same batch insert and error logging as Case 1

### Case 3: NLIS >= 100
- Do partial sorting, prioritizing lower indexes (beginning of playlist)
- Implement incremental sorting across multiple days
- Ask user for confirmation before proceeding

## SQLite State Management

### Information to Store

**Playlists table:**
- `playlist_id` (PK)
- `title`
- `original_video_count`
- `last_fetched_at`
- `sort_status` (none, in_progress, completed, partially_completed)
- `sort_criterion`
- `sort_direction`

**Videos table:**
- `video_id` (PK)
- `playlist_id` (FK)
- `title`
- `channel_title`
- `original_position`
- `target_position`
- `sort_key` (the value used for sorting: date, views, etc.)
- `status` (pending, sorted, failed, hidden, disabled)
- `error_message`
- `last_updated_at`

**Operations log table:**
- `id` (PK)
- `playlist_id` (FK)
- `operation_type` (create, insert, update, delete)
- `video_id`
- `quota_cost`
- `status` (success, failed)
- `error_message`
- `timestamp`

### CLI Integration

- Add `--persist-state` / `--no-persist-state` flag to sort command
- Default to `--no-persist-state` for privacy/simplicity
- When enabled: show API quota limits and estimated costs
- When NLIS >= 100: prompt user for partial sort preference

### Error Handling with SQLite

- Log all failed operations with error messages
- Store videos that need to be re-added/retried
- Implement `yaps sort --retry` command to process failed items
- **Important**: Failed requests still consume quota
- Retries must wait until quota resets (next day)
- Show summary of errors after operation completes
- Inform user: "Failed operations consumed quota. Retry tomorrow after quota reset."

## Hidden/Disabled Videos

### Research Findings ✅

**Sources:**
- [YouTube Data API - PlaylistItems](https://developers.google.com/youtube/v3/docs/playlistItems)
- [YouTube Data API - Videos](https://developers.google.com/youtube/v3/docs/videos)
- [Stack Overflow - YouTube API returning unlisted videos](https://stackoverflow.com/questions/19321711/youtube-api-returning-unlisted-videos)
- [Stack Overflow - Get list of deleted videos](https://stackoverflow.com/questions/34158097/how-can-i-get-a-list-of-deleted-videos-via-the-youtube-api)

### Key Discoveries

**1. No API Filter for Unavailable Videos**
- `playlistItems.list` does NOT have a filter parameter to exclude unavailable videos
- Detection must be done client-side by comparing requested IDs vs returned results

**2. How Deleted Videos Behave**
- When calling `videos.list` with multiple video IDs, **deleted videos are simply NOT returned** in the response
- The API doesn't error - it just silently omits unavailable videos
- Example: Request 100 video IDs → get back 95 results = 5 deleted/unavailable videos

**3. Video Status Properties** (from `videos.list` response)
- `status.uploadStatus`: `deleted`, `failed`, `processed`, `rejected`, `uploaded`
- `status.privacyStatus`: `public`, `private`, `unlisted`
- `status.failureReason`: `codec`, `conversion`, `emptyFile`, `invalidFile`, `tooSmall`, `uploadAborted`
- `status.rejectionReason`: `claim`, `copyright`, `duplicate`, `inappropriate`, `legal`, `length`, `termsOfUse`, `trademark`

**4. Region Restrictions**
- `contentDetails.regionRestriction.allowed[]`: Countries where video IS viewable
- `contentDetails.regionRestriction.blocked[]`: Countries where video is blocked

**5. PlaylistItem vs Video Status**
- `playlistItems.list` has `status.privacyStatus` but this refers to the **playlist item's visibility**, not the video's availability
- Must call `videos.list` separately to check actual video availability

### Known Video States

1. **Public/Normal**: Standard playable video (`status.privacyStatus = "public"`)
2. **Private**: Video exists but not accessible to non-owners (`status.privacyStatus = "private"`)
3. **Unlisted**: Video accessible via direct link only (`status.privacyStatus = "unlisted"`)
4. **Deleted**: Video removed from YouTube (`status.uploadStatus = "deleted"` OR not returned in `videos.list`)
5. **Region restricted**: Not available in user's country (check `contentDetails.regionRestriction`)
6. **Failed upload**: Upload failed (`status.uploadStatus = "failed"`, see `status.failureReason`)
7. **Rejected**: Video rejected by YouTube (`status.uploadStatus = "rejected"`, see `status.rejectionReason`)

### Proposed Handling

**Default behavior: Skip unavailable videos**
- After `FetchVideoDetails()`, compare requested video IDs with returned results
- Missing IDs = deleted/unavailable videos
- Collect details from `status` object for returned but unavailable videos
- Log skipped videos with count and reasons

**Detection Algorithm:**
```go
// After calling videos.list with videoIDs
available := make(map[string]bool)
for _, video := range response.Items {
    available[video.Id] = true

    // Check for unavailable but returned videos
    if video.Status.UploadStatus == "deleted" ||
       video.Status.UploadStatus == "failed" ||
       video.Status.UploadStatus == "rejected" ||
       video.Status.PrivacyStatus == "private" {
        // Add to unavailable list with reason
    }

    // Check region restrictions
    if video.ContentDetails.RegionRestriction != nil {
        // Check if user's region is blocked or not in allowed list
    }
}

// Find deleted videos (not returned at all)
for _, id := range videoIDs {
    if !available[id] {
        // Video was deleted or completely unavailable
    }
}
```

**User prompt for unavailable videos:**
- After fetch, show summary of unavailable videos detected
- Ask user: "Include unavailable videos in sorted playlist?"
- Warn that including them may cause errors and waste quota
- Example prompt:
  ```
  Found 15 unavailable videos (deleted: 8, private: 4, region-restricted: 3)
  These will be skipped by default to avoid errors and quota waste.

  Include unavailable videos anyway? [y/N] (may cause insertion failures)
  ```

**Flags:**
- `--include-unavailable`: Skip the prompt and include unavailable videos (attempt insert anyway)
- `--skip-unavailable`: Explicitly skip (default behavior, for clarity)

**Quota consideration:**
- Attempting to insert a deleted video still costs 50 quota (even if it fails)
- Better to detect and skip early to avoid wasting quota
- **Failed API requests still consume quota**
- All operations count toward the 10,000 daily limit, successful or not

## API Quota Estimation

| Operation | Quota Cost |
|-----------|------------|
| Playlist list | 1 |
| Playlist items list | 1 |
| Video details list | 1 |
| Playlist insert | 50 |
| Playlist update | 50 |
| Playlist delete | 50 |

### Example Calculations

- Fetch 200-item playlist: ~5 quota (listing)
- Insert 200 videos: ~10,000 quota
- **Total: ~10,005 quota** (exceeds daily limit)

- Fetch 100-item playlist: ~3 quota (listing)
- Insert 100 videos: ~5,000 quota
- **Total: ~5,003 quota** (50% of daily limit)

## Implementation Complexity

### Low Complexity (1-2 hours)

| Task | Effort | Notes |
|------|--------|-------|
| Add API key support for read operations | 2h | Update config, client uses API key for read ops |
| Add `--include-unavailable` / `--skip-unavailable` flags | 1h | Simple flag handling |
| Add quota estimation display | 1h | Basic math, already partially done |
| Add user prompts for unavailable videos | 1h | Uses existing survey framework |
| Add `--persist-state` / `--no-persist-state` flags | 1h | Boolean flag, feature-gating |

### Medium Complexity (2-4 hours)

| Task | Effort | Dependencies | Notes |
|------|--------|--------------|-------|
| ~~Research hidden/disabled video handling~~ | ✅ Done | None | Findings documented above |
| Implement LIS algorithm | 3h | None | Standard algorithm, O(n log n) |
| Add batch insert with goroutines + error handling | 4h | None | Concurrent inserts, error collection, rate limiting |
| Implement unavailable video detection | 2h | None | Compare requested IDs vs returned, check status fields |
| Show summary of unavailable videos | 1h | Detection task | Display counts by reason |
| Log skipped videos with reasons | 1h | Detection task | Simple logging once detection works |

### High Complexity (4-8 hours)

| Task | Effort | Dependencies | Notes |
|------|--------|--------------|-------|
| Add SQLite schema and migrations | 4h | None | Design tables, write migrations |
| Implement state persistence | 6h | Schema | CRUD operations, DB lifecycle |
| Implement retry mechanism (`--retry`) | 4h | State persistence | Query failed items, re-process |
| Add `--resume` flag for interrupted sorts | 6h | State persistence | Restore state, continue from checkpoint |

### Very High Complexity (8+ hours)

| Task | Effort | Dependencies | Notes |
|------|--------|--------------|-------|
| Implement partial sorting logic | 8h | LIS, State | Complex: slice playlist, track progress, resume |
| Implement in-place position updates | 6h | None | Must update from high→low index to avoid shifting |

### Total Effort Estimate

| Category | Tasks | Hours |
|----------|-------|-------|
| Low | 5 | ~6h |
| Medium | 5 | ~11h |
| High | 4 | ~20h |
| Very High | 2 | ~14h |
| **Total** | **15** | **~51h** |

### Recommended Implementation Order

1. **Phase 1** (Quick wins, ~6h): API key support, flags, quota display, unavailable video prompt
2. **Phase 2** (Core algorithm, ~5h): LIS algorithm, implement unavailable video detection
3. **Phase 3** (Error handling, ~6h): Batch insert with goroutines + errors, skip unavailable videos
4. **Phase 4** (State management, ~20h): SQLite, persistence, retry, resume
5. **Phase 5** (Advanced features, ~14h): Partial sorting, in-place updates
