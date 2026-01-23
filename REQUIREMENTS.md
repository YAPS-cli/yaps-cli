# GCP Requirements for YAPS-CLI

This document outlines all required Google Cloud Platform (GCP) configurations for YAPS-CLI to function properly.

## Table of Contents
1. [Prerequisites](#prerequisites)
2. [Create GCP Project](#create-gcp-project)
3. [Enable Required APIs](#enable-required-apis)
4. [Configure OAuth2 Consent Screen](#configure-oauth2-consent-screen)
5. [Create OAuth2 Credentials](#create-oauth2-credentials)
6. [Required OAuth2 Scopes](#required-oauth2-scopes)
7. [Create API Key](#create-api-key)
8. [Callback URL Configuration](#callback-url-configuration)
9. [Verification](#verification)

---

## Prerequisites

- A Google account
- Access to [Google Cloud Console](https://console.cloud.google.com/)
- A credit card on file (required by Google for API usage, though YouTube Data API v3 has a generous free quota)

---

## Create GCP Project

1. Go to the [Google Cloud Console](https://console.cloud.google.com/)
2. Click the project dropdown at the top
3. Click **"New Project"**
4. Fill in:
   - **Project name**: `YAPS-CLI` (or your preferred name)
   - **Organization**: Leave blank for personal projects
   - **Location**: No organization
5. Click **"Create"**
6. Wait for the project to be created (may take 1-2 minutes)
7. Select your new project from the dropdown

---

## Enable Required APIs

YAPS-CLI requires the **YouTube Data API v3** to be enabled.

### Steps:

1. Navigate to **[APIs & Services > Library](https://console.cloud.google.com/apis/library)**
2. Search for **"YouTube Data API v3"**
3. Click on the **YouTube Data API v3** card
4. Click the **"Enable"** button
5. Wait for the API to be enabled (indicated by a checkmark icon)

### Additional APIs (Optional for future features):

| API | Purpose | Status |
|-----|---------|--------|
| YouTube Data API v3 | Core playlist/video operations | **Required** |
| Google+ API | Profile information (optional) | Optional |

---

## Configure OAuth2 Consent Screen

Before creating credentials, you must configure the OAuth consent screen.

### Steps:

1. Navigate to **[APIs & Services > OAuth consent screen](https://console.cloud.google.com/apis/credentials/consent)**
2. Choose **"External"** user type (for personal use)
3. Click **"Create"**
4. Fill in the required fields:

   **App Information**:
   - **App name**: `YAPS-CLI`
   - **User support email**: Your email address
   - **App logo**: (optional) Upload a logo
   - **Application home page**: (optional) Your GitHub repo URL
   - **Application privacy policy link**: (optional) Your repository's policy
   - **Authorized domains**: (optional) Leave blank
   - **Developer contact information**: Your email address

5. Click **"Save and Continue"**
6. **Scopes** page: Click **"Save and Continue"** (scopes will be configured in the next section)
7. Review the summary and click **"Back to Dashboard"**

---

## Create OAuth2 Credentials

### Steps:

1. Navigate to **[APIs & Services > Credentials](https://console.cloud.google.com/apis/credentials)**
2. Click **"+ CREATE CREDENTIALS"** at the top
3. Select **"OAuth client ID"**
4. Choose **Application type**: Select **"Desktop app"**

5. Fill in the details:

   **Name**: `YAPS-CLI Client`

   **Authorized redirect URIs**:
   - Add: `http://localhost:3000/callback`
   > If facing failures without details from Google, try disabling adBlockers or try in a private tab.

6. Click **"Create"**
7. **Add Test Users**: After creating the OAuth client, you'll need to add your email as a test user:
   - Go back to **[APIs & Services > OAuth consent screen](https://console.cloud.google.com/apis/credentials/consent)**
   - Click on your app to edit it
   - Navigate to the **"Test users"** tab
   - Click **"+ Add users"**
   - Add your Google email address
   - Click **"Add"** and then **"Save and Continue"**

8. **Important**: Copy and save the following values:
   - **Client ID**: A long string like `123456789-abcdefg.apps.googleusercontent.com`
   - **Client Secret**: A shorter string (32 characters)

   These values will be needed when running `yaps config`.

---

## Required OAuth2 Scopes

YAPS-CLI requires the following OAuth2 scopes to function:

| Scope | Purpose |
|-------|---------|
| `https://www.googleapis.com/auth/youtube` | Full access to manage YouTube account |
| `https://www.googleapis.com/auth/userinfo.email` | Get user email for verification |

### How to Add Scopes

**IMPORTANT**: You must manually add the scopes to your OAuth consent screen - they are NOT auto-detected.

1. Navigate to **[APIs & Services > OAuth consent screen](https://console.cloud.google.com/apis/credentials/consent)**
2. Click on your app to edit it (if not already in edit mode)
3. Go to the **"Scopes"** tab
4. Click **"+ ADD SCOPE"** to add each scope:

   **For YouTube API access:**
   - In the search box, type: `youtube`
   - Look for: **youtube.googleapis.com** (or just `youtube`)
   - Click on it to expand
   - Check the box: **`.../auth/youtube`** (full access)
   - Click **"ADD"**

   **For email access (optional but recommended):**
   - In the search box, type: `email` or `userinfo`
   - Look for: **googleapis.com/auth/userinfo.email**
   - Click on it to expand
   - Check the box: **`.../auth/userinfo.email`**
   - Click **"ADD"**

5. You should now see the scopes listed in the "Selected scopes" panel
6. Click **"Update"** or **"Save and Continue"** to proceed

### Scope Details

The primary scope `https://www.googleapis.com/auth/youtube` grants:
- Read access to playlists and videos
- Creation of new playlists
- Modification of existing playlists
- Video metadata retrieval

The secondary scope `https://www.googleapis.com/auth/userinfo.email` is optional but recommended for:
- User verification
- Debugging authentication issues

---

## Create API Key

YAPS-CLI can use an **API Key** for public data operations (fetching video details, public playlists). This is **optional but recommended** as it:
- Reduces quota usage (no OAuth token refresh overhead)
- Simplifies setup for read-only operations
- Allows better separation between read and write operations

### API Key vs OAuth2

| Operation | Requires | Recommended |
|-----------|----------|-------------|
| Fetch video details | API Key or OAuth2 | **API Key** |
| Fetch public playlists | API Key or OAuth2 | **API Key** |
| Fetch user's playlists | OAuth2 | **OAuth2** |
| Create new playlist | OAuth2 | **OAuth2** |
| Add videos to playlist | OAuth2 | **OAuth2** |

### Steps to Create an API Key

1. Navigate to **[APIs & Services > Credentials](https://console.cloud.google.com/apis/credentials)**

2. Click **"+ CREATE CREDENTIALS"** at the top

3. Select **"API key"**

4. A dialog will appear with your new API key. Copy it immediately.

5. **Restrict the API Key** (Recommended for security):
   - Click on the API key you just created to edit it
   - Under **Application restrictions**:
     - Choose **"None"** for CLI usage (or **"IP addresses"** if running from a server)
   - Under **API restrictions**:
     - Select **"Restrict key"**
     - Choose **"YouTube Data API v3"** only
     - Click **"Save"**

6. **Store the key in YAPS-CLI**:
   ```bash
   yaps config set api-key YOUR_API_KEY_HERE
   ```

### API Key Security

- **Never commit API keys** to version control
- The API key will be stored in your config file alongside OAuth credentials
- If you enable config encryption, the API key will be encrypted as well
- You can rotate the key anytime by running `yaps config set api-key NEW_KEY`

---

## Callback URL Configuration

YAPS-CLI uses a **local callback server** for OAuth2 authentication. During `yaps config`:

1. A local web server starts on `http://localhost:3000`
2. Your browser opens to the Google OAuth consent screen
3. After authorization, Google redirects to `http://localhost:3000/callback?code=...`
4. The local server captures the authorization code

**Required redirect URI to configure in GCP:**
```
http://localhost:3000/callback
```

**Note**: Ensure this exact URL is added to your OAuth2 client's "Authorized redirect URIs" in the Google Cloud Console.

---

## Verification

### Verify Your Setup

1. **API Enabled**:
   - Go to [APIs & Services > Dashboard](https://console.cloud.google.com/apis/dashboard)
   - Confirm "YouTube Data API v3" appears in your enabled APIs

2. **Credentials Created**:
   - Go to [APIs & Services > Credentials](https://console.cloud.google.com/apis/credentials)
   - Confirm your OAuth 2.0 Client ID appears in the list

3. **Test with YAPS-CLI**:
   ```bash
   yaps config
   ```
   Enter your Client ID and Secret when prompted. Complete the OAuth flow to verify everything works.

   Your configuration will be saved to: `$HOME/.config/yaps-cli/config.json`

---

## Quotas and Limits

The YouTube Data API v3 has the following default quotas:

| Metric | Quota |
|--------|-------|
| Units per day | 10,000 |
| Units per 100 seconds per user | 100 |
| Units per 100 seconds | 50 |

### Cost per Operation

| Operation | Cost |
|-----------|------|
| Playlist items list | 1 |
| Videos list | 1 |
| Playlist insert | 50 |
| Playlist update | 50 |
| Auth token refresh | Negligible |

**Note**: Sorting a typical playlist (50-200 videos) consumes approximately 100-400 quota units.

---

## Troubleshooting

### Common Issues

| Issue | Solution |
|-------|----------|
| "Access blocked: Authorization pending" | Add your email as a test user in OAuth consent screen |
| "API has not been enabled" | Enable YouTube Data API v3 in the API Library |
| "Redirect URI mismatch" | Ensure callback URL in GCP matches your config |
| "Invalid client" | Verify Client ID and Secret are copied correctly |
| "Quota exceeded" | Wait for quota to reset (daily) or request increase |

### Scope-Specific Issues

| Issue | Solution |
|-------|----------|
| Can't find "youtube" scope | Try searching for `googleapis.com` or browse manually |
| Can't find "userinfo.email" scope | Try searching for `email` or `userinfo` or browse manually |
| Scope input keeps failing | Make sure you're on the OAuth consent screen, not the credentials screen |
| "Add Scope" button not working | Try refreshing the page or using incognito/private mode |
| Scope already added but not working | Delete and re-add the scope, then save the consent screen |

### Finding Scopes - Alternative Methods

**Method 1 - Search (Recommended)**:
- In the scopes search box, try these terms:
  - `youtube`
  - `googleapis.com`
  - `email`
  - `userinfo`

**Method 2 - Browse Categories**:
- Click "See all open source permissions" or similar link
- Browse categories: "Social", "Other", "API & Services"
- Look for:
  - Social → YouTube API
  - API Client → Email/Profile

**Method 3 - Manual Input**:
- Some GCP screens allow manual scope entry
- Copy-paste the full scope URL:
  - `https://www.googleapis.com/auth/youtube`
  - `https://www.googleapis.com/auth/userinfo.email`

### Enable Debug Mode

To troubleshoot authentication issues:

```bash
yaps auth status
```

This will show your current token status and whether it needs to be refreshed.

---

## Security Best Practices

1. **Never commit credentials** to version control
2. **Use environment variables** when possible (YAPS-CLI handles this via encrypted config)
3. **Rotate secrets** periodically if compromised
4. **Limit scopes** to only what's necessary (YAPS-CLI uses minimal required scopes)
5. **Enable password encryption** in YAPS-CLI config for local security

---

## Additional Resources

- [YouTube Data API Documentation](https://developers.google.com/youtube/v3)
- [OAuth 2.0 for Mobile & Desktop Apps](https://developers.google.com/identity/protocols/oauth2/native-app)
- [Google Cloud Console](https://console.cloud.google.com/)
- [Quota and Usage Limits](https://developers.google.com/youtube/v3/determine_quota_cost)
