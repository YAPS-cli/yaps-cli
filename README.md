# YAPS - YouTube API Playlist Sorter

[![GitHub stars](https://img.shields.io/github/stars/YAPS-cli/yaps-cli?style=social)](https://github.com/YAPS-cli/yaps-cli) [![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**YAPS** is an open-source tool to supercharge your YouTube playlists: fetch videos from any channel's playlist, analyze them via the YouTube Data API (e.g., views, likes, duration), reorder by custom criteria, and push the optimized list back to YouTube (update existing or create new).

Perfect for curating playlists by popularity, recency, length, or any API metric!

## ✨ Features
- 🔍 **Fetch & Analyze**: Pull playlist videos from any YouTube account/channel.
- 📊 **Smart Reordering**: Sort by criteria like view count, upload date, engagement, or custom logic.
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
   go install github.com/YAPS-cli/yaps-cli@latest

   # Or download pre-built binary
   # Visit: https://github.com/YAPS-cli/yaps-cli/releases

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

## 🤝 Contributing & License
Open-source forever! Fork, PR, or star to help build the ultimate playlist tool.

### Development
```bash
# Clone the repo
git clone https://github.com/YAPS-cli/yaps-cli.git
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