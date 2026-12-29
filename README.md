# GitHub Recap (Wrapped-style)

A runnable repo skeleton that generates a **yearly GitHub Recap** (HTML report, PNG cards, MP4/GIF), using:
- **GitHub GraphQL API** for contribution calendar + contribution totals (commits/PRs/issues/reviews)
- **GitHub Search (GraphQL)** for PR/Issue details (merge rate, average merge time, biggest PR, etc.)
- **GitHub REST API** for repo languages + star/fork growth (based on timestamped stargazers & forks where available)

## What you get

### A. Stable metrics (included)
- Total contributions (2025): commits / PRs / issues / reviews
- Contribution calendar heatmap (daily)
- Top repos by activity (commit/PR/issue counts per repo)
- PR stats: opened, merged, average time-to-merge
- Issue stats: opened (created in 2025), closed (closed in 2025) — for issues authored by you
- Languages: weighted by repo language bytes (aggregated across repos you contributed to)
- Stars / Forks gained in 2025 (for **your owned repos**):
  - Stars gained: derived from `stargazers` with `starred_at` (when available)
  - Forks gained: derived from forks list `created_at`

> Note: star/fork *growth* requires iterating stargazers/forks, which can be rate-limit heavy if you have large repos.
> You can disable it with `--skip-growth`.

### B. “Recap-style” extras (included)
- Longest streak (consecutive contribution days)
- Most productive day + most productive ISO week
- Biggest PR (additions + deletions)
- Review impact: total review contributions (from contributionsCollection)
- Time-of-day pattern: based on PR/Issue creation timestamps (commits are not available as a full-year event stream via public APIs)

## Requirements
- Go >= 1.22
- Node >= 18
- A **GitHub Personal Access Token** (Classic PAT recommended):
  - To include **private contributions**, the token must belong to `dennislee928` (you) and include `repo` scope.
  - Also include `read:user` (safe default).

## Quick start

### 1) Create a token
Create a GitHub PAT (Classic):
- Head to https://github.com/settings/tokens
- Scopes: `repo`, `read:user`

### 2) Export env vars
```bash
cp .env.example .env
# edit .env and paste your token
set -a; source .env; set +a
```

### 3) Generate recap JSON
```bash
go run ./cmd/recap --user YOUR_LOGIN --year 2026 --tz Asia/Taipei
```
Writes `web/recap.json`.

### 4) Render HTML, PNG cards, MP4 and GIF
Video rendering needs `ffmpeg` on your PATH.
```bash
cd web
npm ci
npx playwright install chromium
npm run render:all   # or: render, render:story, render:video
```

Outputs in `web/out/`: `report.html`, `cards/*.png`, `instagram/*.png`, `video/recap.mp4`, `video/recap.gif`.

## GitHub Actions
`.github/workflows/recap.yml` runs on December 30 at 12:00 Asia/Taipei and on demand (**Actions → Annual recap → Run workflow**).
Add a repository secret `RECAP_TOKEN` (classic PAT: `repo`, `read:user`, `read:org`). Download the `github-recap` artifact from the run.
Contributions made after the run are missing; re-run in January for the full year.

## Privacy
Private repository names, PR titles and links are hidden by default; counts still include private work.
`--include-private` shows them. Do not publish that output.

See [docs/distribution.md](docs/distribution.md) for Marketplace and Instagram notes.

### Also included
- Developer personality, month-by-month journey, milestones
- Same-period year-over-year comparison, fixed-threshold badges
- Organizations, PR reviewers, releases, discussions

## Useful flags
- `--skip-growth` : skip stars/forks gained calculation (faster, fewer API calls)
- `--max-search 5000` : cap on PRs/issues fetched (searched month by month)
- `--include-private` : show private repository names

## Troubleshooting
- If **completion counts look low**, ensure the token belongs to the same account and includes `repo` to access private items.
- If you hit rate limits, re-run with `--skip-growth`.

## License
MIT
