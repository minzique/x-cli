# x-cli

[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A command-line tool for interacting with X (Twitter) via its internal GraphQL API.

Fetch timelines, bookmarks, tweets, user profiles, search results, followers, and following lists directly from your terminal.

## Installation

**Prerequisites:** Go 1.25+ and Google Chrome (for browser-based login).

```bash
git clone https://github.com/Gladium-AI/x-cli.git
cd x-cli
make build
sudo make install
```

This installs `x-cli` to `/usr/local/bin`. To uninstall:

```bash
sudo make uninstall
```

Install the Claude and Codex skill:

```bash
curl -fsSL https://raw.githubusercontent.com/Gladium-AI/x-cli/main/install-skill.sh | sh
```

That installs the skill to `~/.claude/skills/x-cli` and `~/.codex/skills/x-cli` by default. Override the destination with `SKILLS_DIR=/path/to/skills`, or target each tool separately with `CLAUDE_SKILLS_DIR` and `CODEX_SKILLS_DIR`.

## Authentication

x-cli supports three auth paths:
- browser login (`x-cli auth login`)
- raw cookie import (`x-cli auth import --cookies ...` or `--cookies-file ...`)
- HAR import (`x-cli auth import --har capture.har`)

Session credentials are stored locally at `~/.x-cli/credentials.json`.

```bash
# Log in via browser
x-cli auth login

# Import from a raw cookie header or file
x-cli auth import --cookies 'ct0=...; auth_token=...; twid=u%3D...'
x-cli auth import --cookies-file ./minzi-x.cookie

# Import directly from a HAR export
x-cli auth import --har "/Users/minzi/Downloads/x.com_Archive [YY-MM-DD HH-MM-SS].har"

# Export the current cookie header for secure storage (for example in a git-crypt repo)
x-cli auth export --out ./minzi-x.cookie --format cookie-header
# `--format json` is also available, but it writes the full credential blob

# Check auth status
x-cli auth status

# Log out (clears stored credentials)
x-cli auth logout
```

## Commands

### Timeline

```bash
# Home / For You timeline
x-cli timeline home

# Latest / Following timeline
x-cli timeline latest

# A user's tweets
x-cli timeline user @elonmusk

# Paginate through all results
x-cli timeline home --all --max-pages 5

# Emit normalized JSONL for agent/indexing workflows
x-cli timeline latest --all --max-pages 5 --jsonl --out ./captures/latest.jsonl
```

| Flag | Default | Description |
|------|---------|-------------|
| `--count` | 20 | Tweets per page |
| `--cursor` | | Pagination cursor |
| `--all` | false | Auto-paginate through results |
| `--max-pages` | 10 | Max pages when using `--all` |
| `--jsonl` | false | Emit normalized tweet records as JSON Lines |
| `--out` | | Write JSON or JSONL output to a file |

### Search

```bash
# Top results
x-cli search "golang"

# Latest tweets
x-cli search "breaking news" --type latest

# People
x-cli search "elon" --type people

# Multi-page JSONL capture for agent workflows
x-cli search "agent runtime" --type latest --all --max-pages 5 --jsonl --out ./captures/search-agent-runtime.jsonl
```

| Flag | Default | Description |
|------|---------|-------------|
| `--count` | 20 | Results per page |
| `--cursor` | | Pagination cursor |
| `--type` | top | Search type: `top`, `latest`, `people`, `media` |
| `--all` | false | Auto-paginate through results |
| `--max-pages` | 10 | Max pages when using `--all` |
| `--jsonl` | false | Emit normalized tweet records as JSON Lines |
| `--out` | | Write JSON or JSONL output to a file |

### Bookmarks

```bash
# First page of bookmarks
x-cli bookmarks

# Full bookmarks capture for later agent review
x-cli bookmarks --all --max-pages 20 --jsonl --out ./captures/bookmarks.jsonl
```

| Flag | Default | Description |
|------|---------|-------------|
| `--count` | 20 | Bookmarks per page |
| `--cursor` | | Pagination cursor |
| `--all` | false | Auto-paginate through bookmarks |
| `--max-pages` | 10 | Max pages when using `--all` |
| `--jsonl` | false | Emit normalized tweet records as JSON Lines |
| `--out` | | Write JSON or JSONL output to a file |

### User Profile

```bash
x-cli user get @paoloanzn
```

### Tweet

Accepts a tweet ID or full URL:

```bash
x-cli tweet get 1234567890
x-cli tweet get https://x.com/user/status/1234567890
```

### Followers & Following

```bash
x-cli followers @paoloanzn
x-cli following @paoloanzn --count 50
```

| Flag | Default | Description |
|------|---------|-------------|
| `--count` | 20 | Users per page |
| `--cursor` | | Pagination cursor |

## Global Flags

These flags work with every command:

| Flag | Description |
|------|-------------|
| `--json` | Output raw JSON from the API |
| `--verbose` | Print request URLs, HTTP status codes, and response details |

## Pagination

Most commands that return lists support cursor-based pagination. When results are available, x-cli prints a "Next page" hint with the command to run:

```
Next page: x-cli timeline home --cursor "DAABCgABGRI..."
```

Use `--all` on timeline, search, and bookmarks commands to auto-paginate. Rate limits are respected automatically with wait-and-retry.

## Query ID Rotation

X rotates GraphQL query IDs on every deploy. x-cli now ships with a baked baseline plus a local cache at `~/.x-cli/query_ids.json`.

Refresh the cache with:

```bash
x-cli query-ids refresh
```

That command uses a combination of:
- public bundle scraping from `x.com`
- authenticated route capture through headless Chrome/CDP (for route-specific operations like bookmarks)

If a command hits a GraphQL 404 because a query ID rotated, x-cli will attempt one refresh-and-retry automatically.

For a practical capture workflow, see:
- `docs/agent-feed-bookmarks-workflow.md`

## Project Structure

```
x-cli/
├── main.go
├── Makefile
├── cmd/                    # CLI command definitions (cobra)
│   ├── root.go
│   ├── auth.go
│   ├── bookmarks.go
│   ├── timeline.go
│   ├── user.go
│   ├── tweet.go
│   ├── search.go
│   ├── query_ids.go
│   └── followers.go
└── internal/
    ├── api/                # GraphQL API client & endpoint registry
    ├── auth/               # Browser login flow & credential storage
    ├── models/             # Domain types (Tweet, User, Timeline)
    └── output/             # Pretty-print & JSON output formatting
```

## License

MIT
