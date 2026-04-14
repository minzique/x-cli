# Agent workflow: X feed + bookmarks capture

This repo now supports the minimal workflow needed for agents to inspect the same X surfaces you do:

- import auth from a browser login, raw cookie header, or HAR export,
- export the current cookie header to a file you can store in an encrypted internal repo,
- refresh rotating GraphQL query IDs,
- capture home feed, latest/following feed, search results, and bookmarks as JSONL.

## 1. Securely store reusable auth material

If you want to keep the cookie header for future sessions, export it to a file inside a `git-crypt`-protected internal repo.

```bash
x-cli auth export --out /path/to/internal-x-secrets/minzi-x.cookie --format cookie-header
```

Notes:
- the file is written with mode `0600`
- do **not** commit it to a normal repo
- prefer `git-crypt` or another encrypted secret store
- `--format cookie-header` is the safer default; `--format json` writes the full credential blob
- if the cookies expire, replace the file by re-exporting after a fresh import/login

## 2. Restore auth later

From a raw cookie file:

```bash
x-cli auth import --cookies-file /path/to/internal-x-secrets/minzi-x.cookie --screen-name minzicat
```

From a HAR export:

```bash
x-cli auth import --har "/Users/minzi/Downloads/x.com_Archive [YY-MM-DD HH-MM-SS].har"
```

From a raw cookie header pasted directly:

```bash
x-cli auth import --cookies 'ct0=...; auth_token=...; twid=u%3D...'
```

Check status:

```bash
x-cli auth status
```

## 3. Refresh query IDs before a heavier run

X rotates GraphQL query IDs. This command uses bundle scraping plus authenticated route capture through headless Chrome/CDP.

```bash
x-cli query-ids refresh
```

If a command hits a 404 because an ID rotated, `x-cli` will also try one refresh-and-retry automatically.

## 4. Capture the feed surfaces agents care about

### Home / For You feed

```bash
x-cli timeline home --all --max-pages 5 --jsonl --out ./captures/home.jsonl
```

### Latest / Following feed

```bash
x-cli timeline latest --all --max-pages 5 --jsonl --out ./captures/latest.jsonl
```

### Bookmarks

```bash
x-cli bookmarks --all --max-pages 20 --jsonl --out ./captures/bookmarks.jsonl
```

### Targeted search

```bash
x-cli search "from:minzicat OR minzicat" --type latest --all --max-pages 5 --jsonl --out ./captures/search-minzicat.jsonl
```

## 5. What the JSONL contains

Each line includes:
- `source`
- optional `query`
- optional `product`
- `page`
- `cursor_in`
- `cursor_out`
- `fetched_at`
- `url`
- `tweet` (normalized tweet object with author, metrics, media, quoted tweet)

That format is meant for:
- `rg` / `jq`
- local indexing
- agent review passes
- later dedupe / scoring pipelines

## 6. GitHub candidate snapshot/index

This repo also ships a separate GitHub snapshot tool so repo discovery does not get jammed into the X CLI surface.

Default config:
- `config/github-candidate-buckets.json`

Run it with:

```bash
go run ./tools/github-snapshot --out ./captures/github/$(date +%F).jsonl
```

Compare against a prior snapshot to compute star deltas:

```bash
go run ./tools/github-snapshot \
  --previous ./captures/github/2026-04-13.jsonl \
  --out ./captures/github/2026-04-14.jsonl
```

Each record includes:
- `snapshot_at`
- repo metadata (`full_name`, `url`, `created_at`, `pushed_at`, `stargazers_count`, etc.)
- `buckets` and `bucket_count`
- optional `previous_stars` and `star_delta`

## 7. Practical recurring capture loop

Example daily/periodic run:

```bash
mkdir -p ./captures/$(date +%F) ./captures/github

x-cli query-ids refresh
x-cli timeline home --all --max-pages 5 --jsonl --out ./captures/$(date +%F)/home.jsonl
x-cli timeline latest --all --max-pages 5 --jsonl --out ./captures/$(date +%F)/latest.jsonl
x-cli bookmarks --all --max-pages 20 --jsonl --out ./captures/$(date +%F)/bookmarks.jsonl
go run ./tools/github-snapshot --out ./captures/github/$(date +%F).jsonl
```

Then hand those files to an agent to:
- summarize interesting posts
- extract new tools / repos / people to track
- compare new snapshots against prior days
- maintain a long-lived notes file or knowledge base

## 8. Recovery

- If auth fails: re-import from HAR or cookie file, or run `x-cli auth login`
- If endpoints start 404ing: `x-cli query-ids refresh`
- If cookies are stale: export a fresh cookie header and replace the encrypted secret file
