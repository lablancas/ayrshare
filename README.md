# ayrshare

A command-line tool for the [Ayrshare](https://www.ayrshare.com/) social media API. Publish posts, view analytics, manage comments, upload media, shorten links, run Facebook ads, manage DMs, and more — all from your terminal.

Designed for both humans and AI agents, with structured JSON output, differentiated exit codes, and actionable error messages.

## Installation

```bash
go install github.com/lablancas/ayrshare@latest
```

Or build from source:

```bash
git clone <repo-url>
cd ayrshare
go build -o ayrshare .
```

## Configuration

### API Key (required)

Every API call requires an Ayrshare API key for authentication. The key is sent as a Bearer token in the `Authorization` header.

1. Sign in to the [Ayrshare Dashboard](https://app.ayrshare.com/)
2. Switch to your **Primary Profile** via the User Profiles page
3. Find your API key under the **API Key** page in the left navigation

Set it as an environment variable (recommended):

```bash
export AYRSHARE_API_KEY="2MPXPKQ-S03M5LS-GR5RX5G-AZCK8EA"
```

Or pass it per-command with `--api-key`:

```bash
ayrshare --api-key "2MPXPKQ-S03M5LS-GR5RX5G-AZCK8EA" user
```

### Profile Key (Business/Enterprise plans)

If you manage multiple users or clients, each one has an Ayrshare **User Profile** with its own Profile Key. Include the Profile Key to act on behalf of that user — posting to their linked accounts, viewing their analytics, etc.

You receive the Profile Key when you create a user profile via `profiles create`, or you can find it in the dashboard by switching to that profile and navigating to the Profile Key page.

**Both** the API Key and Profile Key are required in the headers when operating on a user profile:

```bash
export AYRSHARE_API_KEY="2MPXPKQ-S03M5LS-GR5RX5G-AZCK8EA"
export AYRSHARE_PROFILE_KEY="AX1XGG-9jK3M5LS-GR5RX5G-LLCK8EA"

# This posts to the user profile's linked accounts, not your primary profile
ayrshare post create --text "Hello from client!" --platforms twitter,instagram
```

Or pass it per-command with `--profile-key`:

```bash
ayrshare --profile-key "AX1XGG-9jK3M5LS-GR5RX5G-LLCK8EA" post create --text "Hello" --platforms twitter
```

If you're on a Premium plan (single user), you only need the API Key — no Profile Key required.

### Security

Keep your API key and profile keys secret. Do not commit them to version control. Use environment variables or a secrets manager.

## Quick Start

```bash
# Publish a post to Twitter and LinkedIn
ayrshare post create --text "Hello world!" --platforms twitter,linkedin

# Publish with an image
ayrshare post create --text "Check this out" --platforms instagram --media-urls "https://example.com/photo.jpg"

# Schedule a post for later
ayrshare post create --text "Coming soon" --platforms facebook --schedule "2026-07-08T12:30:00Z"

# View recent post history
ayrshare history list --limit 10

# Get analytics for a post
ayrshare analytics post <post-id>

# Get your Instagram account analytics
ayrshare analytics social instagram
```

## Commands

| Command | Description |
|---------|-------------|
| **Post** | |
| `post create` | Publish a post to social media platforms |
| `post get <id>` | Get details for a specific post |
| `post update <id>` | Update a scheduled or published post |
| `post delete` | Delete one or more posts |
| `post retry <id>` | Retry a failed post |
| `post bulk` | Publish multiple posts in bulk |
| `post reddit-flair <sub>` | Get Reddit flair options for a subreddit |
| **History** | |
| `history list` | Get history of posts sent via Ayrshare |
| `history get <id>` | Get history for a specific post |
| `history platform <platform>` | Get post history for a social platform |
| **Analytics** | |
| `analytics post <id>` | Get analytics for a specific post |
| `analytics social <platform>` | Get account-level analytics |
| `analytics social-by-id` | Get analytics by social platform post ID |
| `analytics link [id]` | Get analytics for shortened links |
| **Comments** | |
| `comments get <id>` | Get comments on a post |
| `comments add <id>` | Add a comment to a post |
| `comments reply <id>` | Reply to a comment |
| `comments delete` | Delete comments |
| **Media** | |
| `media upload <file>` | Upload an image or video |
| `media list` | List all media in the gallery |
| `media upload-url` | Get a presigned URL for large uploads |
| `media verify <url>` | Verify an uploaded media URL exists |
| `media resize` | Resize an image for social media |
| **Links** | |
| `links create <url>` | Create a shortened link |
| `links analytics [id]` | Get click analytics for links |
| **Schedule** | |
| `schedule set` | Set up an auto-post schedule |
| `schedule list` | List active auto schedules |
| `schedule pending` | Get pending auto-scheduled posts |
| `schedule delete` | Delete an auto schedule |
| **User** | |
| `user` | Get user profile details |
| `user batch` | Batch retrieve all user profile data |
| **Profiles** | |
| `profiles create` | Create a new user profile |
| `profiles list` | List all user profiles |
| `profiles update` | Update a user profile |
| `profiles delete` | Delete a user profile |
| `profiles unlink <platform>` | Unlink a social network |
| `profiles generate-jwt` | Generate a JWT for social account linking |
| **Reviews** | |
| `reviews list` | Get all reviews |
| `reviews get <id>` | Get a single review |
| `reviews reply` | Reply to a review |
| `reviews delete` | Delete a review reply |
| **Ads (Facebook)** | |
| `ads boost` | Boost a Facebook post as an ad |
| `ads get` | Get boosted ads and performance metrics |
| `ads update` | Update an ad's status |
| `ads history` | Get ad spend and performance history |
| `ads accounts` | List Facebook ad accounts |
| `ads interests <term>` | Search ad targeting interests |
| `ads regions` | Search regions for ad targeting |
| `ads cities` | Search cities for ad targeting |
| `ads dsa` | Get DSA recommendations for EU compliance |
| **Messages** | |
| `messages get <platform>` | Get DM conversations or messages |
| `messages send <platform>` | Send a direct message |
| `messages update` | Archive or reactivate a conversation |
| **Webhooks** | |
| `webhooks register` | Register a webhook for an event |
| `webhooks list` | List all registered webhooks |
| `webhooks unregister` | Unregister a webhook |
| `webhooks history` | Get webhook delivery history |
| **Other** | |
| `brand` | Look up public social media profiles |
| `generate post` | Generate a post using AI |
| `generate rewrite` | Generate post variations using AI |
| `generate transcribe` | Transcribe a video using AI |
| `generate alt-text` | Generate image alt text using AI |
| `hashtags` | Generate relevant hashtags |
| `feed add <url>` | Add an RSS feed for auto-posting |
| `feed list` | List registered RSS feeds |
| `feed update <id>` | Update an RSS feed |
| `feed delete <id>` | Delete an RSS feed |
| `validate post` | Validate a post before publishing |
| `validate json` | Validate JSON formatting |
| `validate length` | Check post length against platform limits |
| `validate subreddit <name>` | Check if a subreddit exists |

Run `ayrshare <command> --help` for detailed usage and examples.

## Examples

### Publishing

```bash
# Basic text post to multiple platforms
ayrshare post create --text "Big announcement today!" --platforms twitter,linkedin,facebook

# Post with media
ayrshare post create \
  --text "New product launch" \
  --platforms instagram,facebook \
  --media-urls "https://example.com/product.jpg"

# Schedule a post
ayrshare post create \
  --text "Happy New Year!" \
  --platforms twitter,instagram \
  --schedule "2027-01-01T00:00:00Z"

# Advanced: pass the full API JSON body
ayrshare post create --body '{
  "post": "Custom post",
  "platforms": ["twitter"],
  "shortenLinks": true,
  "autoHashtag": true
}'
```

### Analytics

```bash
# Post-level analytics
ayrshare analytics post abc123

# Account-level analytics
ayrshare analytics social instagram
ayrshare analytics social facebook

# Link click analytics
ayrshare analytics link
```

### Comments

```bash
# Get comments on a post
ayrshare comments get <post-id>

# Add a comment
ayrshare comments add <post-id> --comment "Great post!" --platforms facebook

# Reply to a comment
ayrshare comments reply <comment-id> --comment "Thanks!" --platforms instagram
```

### Media

```bash
# Upload an image
ayrshare media upload ./photo.jpg --description "Product photo"

# Get a presigned URL for large video upload
ayrshare media upload-url --content-type "video/mp4"

# Resize an image for Instagram
ayrshare media resize --url "https://example.com/img.jpg" --platform instagram
```

### Auto Scheduling

```bash
# Set a posting schedule (UTC times)
ayrshare schedule set --times "09:00Z,13:00Z,18:00Z" --title "Daily"

# Set schedule for weekdays only
ayrshare schedule set --times "10:00Z,15:00Z" --title "Weekday" --days "1,2,3,4,5"

# View active schedules
ayrshare schedule list

# View pending posts
ayrshare schedule pending
```

### AI Generation

```bash
# Generate a post from a prompt
ayrshare generate post --text "Write about sustainable fashion trends"

# Rewrite a post with emojis and hashtags
ayrshare generate rewrite --text "We launched a new product" --emojis --hashtags --count 3

# Generate alt text for an image
ayrshare generate alt-text --url "https://example.com/photo.jpg"
```

### Facebook Ads

```bash
# List your ad accounts
ayrshare ads accounts

# Boost a post
ayrshare ads boost --account-id act_123 --post-id abc --budget 10 --goal engagement --countries US,CA

# Check ad performance
ayrshare ads get --account-id act_123

# Search targeting interests
ayrshare ads interests "fitness"
```

### Direct Messages

```bash
# Get Instagram DM conversations
ayrshare messages get instagram

# Send a DM
ayrshare messages send instagram --recipient-id 283j839222 --message "Hello!"

# Archive a conversation
ayrshare messages update --conversation-id abc123 --status archived
```

### Webhooks

```bash
# Register a webhook for scheduled post events
ayrshare webhooks register --url https://example.com/hook --action scheduled

# List all registered webhooks
ayrshare webhooks list

# View webhook delivery history
ayrshare webhooks history
```

### Validation

```bash
# Validate a post before publishing
ayrshare validate post --text "Hello!" --platforms twitter,instagram

# Check post length against platform limits
ayrshare validate length --text "Is this too long for Twitter?"

# Validate JSON formatting
ayrshare validate json '{"post":"test","platforms":["twitter"]}'

# Check if a subreddit exists
ayrshare validate subreddit test
```

## Global Flags

| Flag | Env Variable | Description |
|------|-------------|-------------|
| `--api-key` | `AYRSHARE_API_KEY` | Ayrshare API key |
| `--profile-key` | `AYRSHARE_PROFILE_KEY` | User profile key (Business/Enterprise) |
| `--verbose` | — | Show HTTP request/response details and rate-limit headers |
| `--output-json` | — | Wrap output in a machine-readable JSON envelope |

## Agent / Machine-Readable Mode

Use `--output-json` to get a structured JSON envelope around every response. This is designed for AI agents and scripts that need to parse output programmatically.

### JSON Envelope Format

**Success:**

```json
{
  "ok": true,
  "status_code": 200,
  "data": { "status": "success", "postIds": [...] }
}
```

**Error:**

```json
{
  "ok": false,
  "status_code": 429,
  "data": { "status": "error", "message": "rate limit exceeded" },
  "error": "rate limited (429): too many requests (used 300 of 300 per 5-min window). Wait 5 minutes before retrying.",
  "retryable": true,
  "retry_hint": "Wait 5 minutes before retrying.",
  "rate_limit": { "max": "300", "used": "300" }
}
```

### Exit Codes

| Code | Meaning | Action |
|------|---------|--------|
| 0 | Success | — |
| 1 | General/transport error | Check network connectivity |
| 2 | Authentication error (401, 403) | Check API key and permissions; do not retry |
| 3 | Rate limit exceeded (429) | Wait 5 minutes and retry |
| 4 | Client error (400, 404, etc.) | Fix request parameters and retry |
| 5 | Server error (5xx) | Retry the request; use `api.ayrshare.com` for 502/504 |

### Error Messages Include Retry Guidance

All error messages from the CLI include actionable guidance:

- **401**: "authentication failed: check your API key and ensure it is valid"
- **429**: "rate limited: too many requests (used N of M per 5-min window). Wait 5 minutes before retrying."
- **500**: "server error: ... Retry the request."
- **502/504**: "gateway error: ... Retry the request, and consider using api.ayrshare.com as the base endpoint."

### Rate-Limit Visibility

Use `--verbose` to see rate-limit headers on every response (not just errors):

```
→ POST https://api.ayrshare.com/api/post
← 200 200 OK
  Rate-Limit: 42/300 per 5-min window
```

## Rate Limits

Understanding rate limits is critical for avoiding errors and account suspension.

### API Rate Limit

Each User Profile allows **300 API requests per 5-minute window**. You can monitor usage via:

- `--verbose`: prints `Rate-Limit: 42/300 per 5-min window` on every response
- `--output-json`: includes `rate_limit` object on error responses
- Response headers: `x-ratelimit-max` and `x-ratelimit-count`

**Suspension risk:** If a User Profile accumulates 1,000 rate-limit violations (429 errors) within 24 hours, it will be automatically suspended. Spread your requests across the full 5-minute window rather than bursting.

### X/Twitter Analytics Limits

X analytics endpoints have separate daily and monthly caps:

| Plan | Daily Limit | Monthly Limit (resets 2nd of month) |
|------|-------------|-------------------------------------|
| Business | 1,000 requests/day | 100,000 requests/month |
| Premium | 500 requests/day | 5,000 requests/month |

### Social Network Posting Limits (per account, per 24 hours)

Social networks enforce hard limits on how many posts an account can make. Exceeding recommended limits decreases engagement and may trigger platform-level blocking.

| Platform | Recommended Daily Limit |
|----------|------------------------|
| Bluesky | 50 |
| Facebook | 25 |
| Google Business Profile | 15 |
| Instagram | 30 |
| LinkedIn | 25 |
| Pinterest | 20 |
| Reddit | 40 |
| Snapchat | 30 |
| Telegram | 25 |
| Threads | 50 |
| TikTok | 15 |
| X/Twitter | 50 |
| YouTube | 10 |

### AI Token Limits (generate commands)

Monthly token allocation for AI-powered endpoints (`generate post`, `generate rewrite`, `generate transcribe`, `generate alt-text`):

| Plan | Monthly Tokens |
|------|---------------|
| Business | 300,000 |
| Premium Plus | 100,000 |
| Premium | 50,000 |

Token usage is returned in the HTTP response and resets on the 1st of each month.

## Supported Platforms

Bluesky, Facebook, Google Business Profile, Instagram, LinkedIn, Pinterest, Reddit, Snapchat, Telegram, Threads, TikTok, X/Twitter, YouTube.

## Development

```bash
# Run tests
go test ./...

# Build
go build -o ayrshare .

# Vet
go vet ./...
```

## Project Structure

```
├── main.go                  # Entry point
├── go.mod
├── internal/api/
│   ├── client.go            # HTTP client with auth, JSON, upload, and error handling
│   └── client_test.go       # Client and error handling tests (34 tests)
└── cmd/
    ├── root.go              # Root command, global flags, handleResult, JSON envelope
    ├── helpers_test.go      # Tests for helper functions
    ├── post.go              # post create/get/update/delete/retry/bulk
    ├── reddit.go            # post reddit-flair
    ├── history.go           # history list/get/platform
    ├── analytics.go         # analytics post/social/social-by-id/link
    ├── comments.go          # comments get/add/reply/delete
    ├── media.go             # media upload/list/upload-url/verify/resize
    ├── links.go             # links create/analytics
    ├── schedule.go          # schedule set/list/pending/delete
    ├── user.go              # user details/batch
    ├── profiles.go          # profiles create/list/update/delete/unlink/generate-jwt
    ├── reviews.go           # reviews list/get/reply/delete
    ├── ads.go               # ads boost/get/update/history/accounts/interests/regions/cities/dsa
    ├── messages.go          # messages get/send/update
    ├── webhooks.go          # webhooks register/list/unregister/history
    ├── brand.go             # brand lookup
    ├── generate.go          # AI generate post/rewrite/transcribe/alt-text
    ├── hashtags.go          # hashtag generation
    ├── feed.go              # RSS feed add/list/update/delete
    └── validate.go          # validate post/json/length/subreddit
```

## License

See [Ayrshare Terms of Use](https://www.ayrshare.com/terms-of-use) for API usage terms.
