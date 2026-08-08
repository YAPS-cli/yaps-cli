# YAPS - YouTube API Playlist Sorter

[![GitHub stars](https://img.shields.io/github/stars/yaps-cli/yaps-cli?style=social)](https://github.com/yaps-cli/yaps-cli) [![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**YAPS** is an open-source tool to supercharge your YouTube playlists: fetch videos from any channel's playlist, analyze them via the YouTube Data API (e.g., views, likes, duration), reorder by custom criteria, and push the optimized list back to YouTube (update existing or create new).

Perfect for curating playlists by popularity, recency, length, or any API metric!

## ✨ Features
- 🔍 **Fetch & Analyze**: Pull playlist videos from any YouTube account/channel.
- 📊 **Smart Reordering**: Sort by criteria like view count, upload date, engagement, or custom logic.
- 🔄 **Sync & Store**: Backup all playlists to local database for offline analysis.
- 🔄 **Seamless Updates**: Use Google OAuth2 to modify playlists (same ID or generate new).
- ⚙️ **Configurable**: Define sort rules, analysis thresholds, and more.
- 🌐 **API-First**: Leverages YouTube Data API v3 with secure auth flows.
- 🔐 **Secure Config**: Optional password encryption for stored credentials and tokens.

## 🚀 Quick Start
1. **Prerequisites**:
   - Go 1.21+ or pre-built binary
   - Google Cloud Platform (GCP) project with YouTube Data API v3 enabled.
   - OAuth2 credentials (Client ID/Secret) – enable "Desktop app" or "Web app" flow.

2. **Install & Configure**:
   ```bash
   # From source
   go install yaps-cli@latest

   # Or download pre-built binary
   # Visit: https://github.com/yaps-cli/yaps-cli/releases

   yaps config
   ```
   Follow the prompts to:
   - Enter your GCP Client ID and Client Secret
   - Set up the OAuth2 callback URL (default: `http://localhost:3000/callback`)
   - Optionally enable password encryption for your config
   - Complete the OAuth2 flow to obtain access and refresh tokens

   Configuration is stored at: `$HOME/.config/yaps-cli/config.json`

3. **Run**:
   ```bash
   yaps sort --playlist-id PLXXXXX --sort-by views --desc --output new
   ```
   - If password encryption is enabled, you'll be prompted for your password.
   - Analyzes, reorders, and updates your playlist!

## 📋 Example Usage
```bash
yaps sort --playlist PLabc123 --sort-by likes --output existing
```
Fetches `PLabc123`, ranks videos by likes (descending), reorders the original playlist.

```bash
yaps sort --playlist PLabc123 --sort-by views --desc --output new
```
Creates a new playlist sorted by views (highest first).

```bash
yaps auth refresh
```
Manually refresh your access token using the stored refresh token.

## 🔄 Sync Commands

```bash
# Sync a specific playlist
yaps sync --playlist-id PLXXXXXXXXXXXXX

# Sync all playlists from your account
yaps sync --all

# List your playlists to find IDs
yaps sync --list-playlists

# Add an API key for read-only operations
yaps sync --add-api-key YOUR_API_KEY
```

The sync command fetches videos from playlists and stores them locally in the database for offline analysis. All videos include the following fields:
- video_id, title, description
- view_count, published_at, duration
- channel information
- category (empty by default, for YAPS internal use)

## ⚠️ API Quota Limitations

**Important**: YouTube Data API has daily quota limits that affect playlist operations:

| Operation | Quota Cost | Max per Day (10,000 quota) |
|-----------|------------|-----------------------------|
| Insert video to playlist | ~50 units | ~200 videos |
| Fetch playlist items | ~5-100 units | Hundreds of playlists |
| Fetch video details | ~1 unit per 50 videos | Thousands of videos |

**Recommendations**:
- For sorting: **Always create a new playlist** (`--output new`) - faster and uses less quota
- Updating existing playlists in-place is **not available** due to quota costs (50 units per video position update)
- The tool will warn you when approaching quota limits

```bash
# Recommended: Create new sorted playlist
yaps sort --playlist PLabc123 --sort-by views --output new

# Quota-efficient: Sort once, reuse the result
yaps sort -p PLabc123 -s views -o new   # Creates "Playlist Name (Sorted)"
```

## 🔧 Configuration

### Initial Setup
Run `yaps config` to set up your configuration interactively.

### Config File
Your configuration is stored at:
```
$HOME/.config/yaps-cli/config.json
```

### Config Contents
- `gcpClientId`: Your Google Cloud Platform OAuth2 Client ID
- `gcpClientSecret`: Your Google Cloud Platform OAuth2 Client Secret
- `callbackUrl`: OAuth2 callback URL (default: `http://localhost:3000/callback`)
- `accessToken`: OAuth2 access token (auto-obtained during config)
- `refreshToken`: OAuth2 refresh token (auto-obtained during config)
- `encrypted`: Whether password encryption is enabled
- `encryptedData` (optional): Encrypted credentials when password protection is active

### Password Encryption (Optional)
During `yaps config`, you can optionally enable password encryption:
- All sensitive data in `config.json` will be encrypted
- Every `yaps` command execution will prompt for your password
- Uses AES-256-GCM encryption for stored credentials

### Classifier Configuration
The video classifier can be configured in two ways:

#### 1. Config File
Classifier settings are stored in your `config.json`:
```json
{
  "classifier": {
    "api_url": "https://api.phishnet.ai/classify",
    "api_token": "sk-your-token-here",
    "timeout": 30,
    "enabled": true
  }
}
```

#### 2. Environment File (.env)
Create a `.env` file in your workspace root for local development:
```env
# Classifier Settings
PHISHNET_API_URL=https://api.phishnet.ai/classify
PHISHNET_API_TOKEN=sk-your-token-here
PHISHNET_TIMEOUT=30
PHISHNET_ENABLED=true
```
The workspace root is automatically detected by looking for the `go.mod` file.

**Available Environment Variables:**
- `PHISHNET_API_URL`: Classifier API endpoint URL
- `PHISHNET_API_TOKEN`: API authentication token
- `PHISHNET_TIMEOUT`: Request timeout in seconds
- `PHISHNET_ENABLED`: Enable/disable classifier (true/false)

### GCP Setup
Create OAuth2 credentials in the [Google Cloud Console](https://console.cloud.google.com/apis/credentials):
1. Create a new OAuth2 Client ID
2. Choose "Desktop app" or "Web app" application type
3. Add your callback URL to authorized redirect URIs
4. Copy the Client ID and Client Secret for `yaps config`

### Custom Sort Criteria
Extend the default sort options by defining custom criteria in your config (future feature).

## 🛠 Tech Stack
- YouTube Data API v3
- Google OAuth2 (with PKCE for security)
- Go (Golang) CLI application

## 📐 Technical Architecture

### Overview

YAPS-CLI is organized into several internal packages:

```
internal/
├── auth/          # OAuth2 token management and refresh
├── cli/           # Command-line interface and Cobra commands
├── config/        # Configuration storage with encryption support
├── db/            # SQLite persistence for sort operations
├── sort/          # Smart sorting algorithms (LIS-based)
└── youtube/       # YouTube API client (OAuth2 + API key)
```

### Smart Sorting Algorithm

YAPS uses the **Longest Increasing Subsequence (LIS)** algorithm to minimize API quota usage when sorting playlists.

#### The Problem

YouTube API quota is expensive:
- **Insert video to playlist**: 50 quota units
- **Daily quota limit**: 10,000 units
- **Maximum videos per day** (creating new playlist): ~200 videos

When sorting a playlist of 100 videos by creating a new playlist:
- Cost = 100 videos × 50 quota = **5,000 units**

#### The LIS Solution

The key insight: **videos already in the correct relative order don't need to be moved**.

By finding the Longest Increasing Subsequence (LIS), we can:
1. Identify videos that are already in correct relative order
2. Only move the remaining videos
3. Significantly reduce quota usage

#### Algorithm (O(n log n))

```go
// For a playlist with target positions [3, 1, 4, 1, 5, 9, 2, 6]:
// LIS = [1, 4, 5, 6] at indices [1, 2, 4, 7]
// Only 4 videos need to be moved instead of all 8

sequence := []int{3, 1, 4, 1, 5, 9, 2, 6}
lisIndices := findLIS(sequence)  // Returns [1, 2, 4, 7]
lisLength := len(lisIndices)     // 4 videos already in order
movesRequired := len(sequence) - lisLength  // Only 4 videos to move
```

#### Quota Savings Example

| Strategy | Videos to Move | Quota Cost | Savings |
|----------|---------------|------------|---------|
| Create new playlist | All 100 | 5,001 | - |
| LIS-based (50% sorted) | 50 | 2,500 | **50%** |
| LIS-based (80% sorted) | 20 | 1,000 | **80%** |

### Database Persistence

YAPS stores sort operation state in `~/.config/yaps-cli/yaps-cli.db`:

```sql
-- Track sort operations for resume capability
CREATE TABLE sort_operations (
    id INTEGER PRIMARY KEY,
    playlist_id TEXT,
    criterion TEXT,
    status TEXT,  -- pending, in_progress, completed, failed
    started_at TEXT,
    completed_at TEXT
);

-- Track processed videos for quota calculation
CREATE TABLE processed_videos (
    id INTEGER PRIMARY KEY,
    sort_operation_id INTEGER,
    video_id TEXT,
    status TEXT,  -- success, failed
    quota_cost INTEGER
);

-- Track failed videos for retry
CREATE TABLE failed_videos (
    id INTEGER PRIMARY KEY,
    sort_operation_id INTEGER,
    video_id TEXT,
    attempts INTEGER
);
```

**Features:**
- **Resume capability**: Interrupted sorts can be resumed
- **Quota tracking**: Track quota usage per operation
- **Retry logic**: Failed videos are logged for retry
- **Auto-cleanup**: Records older than 7 days are automatically removed

### Authentication Strategy

YAPS uses a **two-tier authentication** strategy to optimize quota:

| Operation | Auth Method | Quota | Reason |
|-----------|-------------|-------|--------|
| Fetch video details | **API Key** | 1 unit/50 videos | No OAuth overhead |
| Fetch public playlists | **API Key** | 1 unit | Simpler setup |
| Fetch user playlists | **OAuth2** | ~50 units | User data required |
| Create playlist | **OAuth2** | 1 unit | Write operation |
| Add videos to playlist | **OAuth2** | 50 units/video | Write operation |

**Benefits:**
- API Key: Faster, no token refresh overhead
- OAuth2: Required for write operations
- Same quota pool (tracked together)

### Performance

Benchmarks on AMD Ryzen 7 5700U:

```
BenchmarkFindLIS-16         9396 ns/op    1000 elements
BenchmarkSmartSort-16      44118 ns/op    100 videos
```

The LIS algorithm handles large playlists efficiently:
- **1,000 videos**: ~10μs to analyze
- **10,000 videos**: ~100μs to analyze

### Error Handling

YAPS implements comprehensive error handling:

1. **Failed API requests**: Logged to database with error message
2. **Quota exhausted**: Clear error message with daily reset time
3. **Network failures**: Retry with exponential backoff
4. **Invalid video IDs**: Skipped with warning message
5. **Authentication failures**: Clear instructions to re-run config

### Development

```bash
# Run all tests
go test ./...

# Run specific package tests with coverage
go test ./internal/sort/... -cover

# Run benchmarks
go test ./internal/sort/... -bench=.

# Build with race detection
go build -race -o yaps ./cmd/yaps
```

## 🤝 Contributing & License
Open-source forever! Fork, PR, or star to help build the ultimate playlist tool.

### Development
```bash
# Clone the repo
git clone https://github.com/yaps-cli/yaps-cli.git
cd yaps-cli

# Run tests
go test ./...

# Build locally
go build -o yaps ./cmd/yaps

# Run directly
go run ./cmd/yaps --help
```

- [CONTRIBUTING.md](CONTRIBUTING.md)
- [REQUIREMENTS.md](REQUIREMENTS.md) - GCP setup guide
- License: [MIT](LICENSE)

**Made with ❤️ for YouTube power users. Issues? Open one!**  
*YAPS-cli · 2024*