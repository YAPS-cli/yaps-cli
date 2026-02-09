# YAPS-CLI Development Plan

> /internal/db interaction is overcomplicated, remove all hand-written queries, schemas and migrations and replace by gorm direct methods that build the queries in the underground

## Phase 1: Documentation Consolidation

### GCP Requirements
- Create GCP project with YouTube Data API v3 enabled
- Configure OAuth2 consent screen for external users
- Create OAuth2 credentials (Desktop app type)
- Required scopes: `https://www.googleapis.com/auth/youtube`, `https://www.googleapis.com/auth/userinfo.email`
- Optional API key for read-only operations (recommended for efficiency)

### Installation & Setup
- Go 1.21+ or pre-built binary
- `yaps config` command for interactive setup
- OAuth2 flow with local callback server (http://localhost:3000/callback)
- Optional password encryption for config data
- Config stored at: `$HOME/.config/yaps-cli/config.json`

### Quota Management
- YouTube API quota: 10,000 units/day
- Insert video to playlist: 50 units
- Fetch video details: 1 unit per 50 videos
- Create new playlist strategy recommended for efficiency

## Phase 2: Playlist Sync System

### Database Design (yaps.db)
```
Location: /workspace/yaps.db

Tables:
1. playlists
   - id: INTEGER PRIMARY KEY
   - playlist_id: TEXT UNIQUE (YouTube playlist ID)
   - title: TEXT
   - description: TEXT
   - channel_id: TEXT
   - channel_title: TEXT
   - item_count: INTEGER
   - last_sync: TIMESTAMP
   - created_at: TIMESTAMP

2. videos
   - id: INTEGER PRIMARY KEY
   - video_id: TEXT UNIQUE (YouTube video ID)
   - playlist_id: INTEGER REFERENCES playlists(id)
   - title: TEXT
   - description: TEXT
   - channel_id: TEXT
   - channel_title: TEXT
   - published_at: TIMESTAMP
   - view_count: INTEGER
   - like_count: INTEGER
   - duration: TEXT (ISO 8601)
   - category: TEXT (from classifier)
   - tags: TEXT (JSON array)
   - last_sync: TIMESTAMP
   - created_at: TIMESTAMP

3. api_keys
   - id: INTEGER PRIMARY KEY
   - key_value: TEXT UNIQUE
   - quota_used: INTEGER
   - quota_limit: INTEGER
   - created_at: TIMESTAMP
   - last_used: TIMESTAMP

4. sync_operations
   - id: INTEGER PRIMARY KEY
   - playlist_id: INTEGER REFERENCES playlists(id)
   - operation_type: TEXT ('full_sync', 'incremental')
   - status: TEXT ('pending', 'in_progress', 'completed', 'failed')
   - videos_processed: INTEGER
   - videos_added: INTEGER
   - videos_updated: INTEGER
   - quota_used: INTEGER
   - started_at: TIMESTAMP
   - completed_at: TIMESTAMP
```

### Sync Flow Architecture

#### 1. Initiate Sync
```bash
yaps sync --playlist-id PLXXXXXX
```

#### 2. Sync Process
1. **Check Authentication**: Verify OAuth2 token validity
2. **List User Playlists**: Fetch user's playlists
3. **Sync Selected Playlist**: Fetch playlist details
4. **List Videos**: Get all videos from playlist
5. **Fetch Video Details**: For each video:
   - Use API key if available (read-only operations)
   - Fall back to OAuth2 if no keys or if write operations needed
   - Apply video classification using PhishNet API
6. **Store in Local DB**: Save video and playlist metadata
7. **Show Statistics**: Keys used, quota consumed, sync summary

#### 3. API Key Management
- **During sync**: Check available keys and show count
- **Prompt user**: "Would you like to add more API keys? (y/n)"
- **Add keys**: Store new keys in database
- **Track usage**: Monitor quota per key
- **Rotate**: When a key is exhausted, use next available key

#### 4. Video Categorization
- Use existing classifier package ([pkg/classifier/](pkg/classifier/))
- Categories: educational, entertainment, news, music, sports, gaming, technology, lifestyle, other
- Apply to each video during sync
- Store category in local database

### CLI Commands

#### New Commands
```bash
# Sync a playlist
yaps sync --playlist-id PLXXXXXX

# Sync with specific options
yaps sync --playlist-id PLXXXXXX --incremental --classify

# List available playlists
yaps playlists

# Show sync status
yaps sync status --sync-id XXX

# Add API keys
yaps sync add-key --key YOUR_API_KEY

# List API keys and status
yaps sync keys
```

#### Existing Commands
```bash
# Configure authentication
yaps config

# Sort playlist (existing functionality)
yaps sort --playlist-id PLXXXXXX --sort-by views --output new

# Refresh auth token
yaps auth refresh
```

### Key Features

#### 1. Efficient Quota Management
- Use API keys for read-only video detail fetching
- OAuth2 only for write operations or when no keys available
- Track quota usage per key
- Automatic key rotation when quota exhausted

#### 2. Incremental Sync
- Sync only changed videos since last sync
- Track last sync timestamp for each playlist
- Update existing records instead of full recreation

#### 3. Video Classification
- Integrate with existing PhishNet classifier
- Category videos during sync process
- Enable category-based sorting in future

#### 4. Offline Capabilities
- Store all metadata locally in SQLite
- Access playlist information without API calls
- Enable playlist analysis and planning

### Security Considerations
- API keys stored encrypted in database
- Password encryption option for config
- OAuth2 tokens refreshed automatically
- No sensitive data logged to console

### Performance Optimizations
- Batch video detail requests (50 per API call)
- Parallel processing for video classification
- Database indexing on frequently queried fields
- Cache frequently accessed data

### Future Enhancements
- Sync scheduling
- Two-way playlist synchronization
- Conflict resolution for modified playlists
- Export sync data to various formats
- Web dashboard for sync management