# Years in Review

Generate beautiful annual review reports for your GitHub organization. See commits, pull requests, top contributors, language breakdowns, and fun facts about your team's development activity.

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)
![Svelte](https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-3-003B57?logo=sqlite&logoColor=white)

## Screenshots

| Landing Page | Year Review |
|:---:|:---:|
| ![Landing](screenshots/landing.png) | ![Year Review](screenshots/year-review.png) |

## Features

- **Year-by-Year Reviews** - Navigate through each year's development activity
- **All-Time Statistics** - See cumulative stats across all years
- **Top Contributors** - Commits, PR authors, and reviewers leaderboards
- **Monthly Activity Charts** - Visualize commit patterns throughout the year
- **Language Breakdown** - See which languages your team uses most
- **Repository Stats** - Activity breakdown by repository
- **Fun Facts** - Interesting insights like busiest days, longest streaks, and more

## Quick Start

### Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- [Node.js 18+](https://nodejs.org/)
- A [GitHub Personal Access Token](https://github.com/settings/tokens) with `repo` and `read:org` scopes

### 1. Clone and install dependencies

```bash
git clone https://github.com/Tazer/years-in-review.git
cd years-in-review
make deps
```

### 2. Build the project

```bash
make build
```

### 3. Set your GitHub token

```bash
export GITHUB_TOKEN=ghp_your_token_here
```

### 4. Sync your organization's data

```bash
make sync ORG=your-org-name
```

This fetches commits, PRs, issues, and reviews from the last 5 years. The initial sync may take a few minutes depending on your organization's size.

### 5. Start the server

```bash
make server
```

Open [http://localhost:8080](http://localhost:8080) in your browser.

## Development

Run the frontend with hot reload:

```bash
# Terminal 1: Start the backend
make server

# Terminal 2: Start the frontend dev server
make dev
```

The dev server runs at [http://localhost:5173](http://localhost:5173) and proxies API requests to the backend.

## Commands

| Command | Description |
|---------|-------------|
| `make deps` | Install all dependencies (Go modules + npm packages) |
| `make build` | Build frontend and backend |
| `make frontend` | Build frontend only |
| `make backend` | Build backend binaries only |
| `make sync ORG=name` | Sync GitHub data for an organization |
| `make server` | Run the web server |
| `make dev` | Run frontend dev server with hot reload |
| `make clean` | Remove all build artifacts and data |
| `make rebuild` | Clean and rebuild everything |

## Configuration

### Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `GITHUB_TOKEN` | Yes | GitHub Personal Access Token |
| `GITHUB_ORG` | No | Default organization (alternative to `-org` flag) |

### Command-line Flags

**Sync command:**
```bash
./bin/sync -org myorg -db ./data/github.db -workers 5 -private-only
```

| Flag | Default | Description |
|------|---------|-------------|
| `-org` | `$GITHUB_ORG` | GitHub organization name |
| `-db` | `./data/github.db` | SQLite database path |
| `-workers` | `5` | Number of concurrent API workers |
| `-private-only` | `true` | Only sync private repositories |

**Server command:**
```bash
./bin/server -port 3000 -db ./data/github.db
```

| Flag | Default | Description |
|------|---------|-------------|
| `-port` | `8080` | HTTP server port |
| `-db` | `./data/github.db` | SQLite database path |

## Project Structure

```
years-in-review/
├── cmd/
│   ├── server/         # HTTP server with embedded frontend
│   └── sync/           # GitHub data synchronization tool
├── internal/
│   ├── db/             # SQLite database layer
│   ├── github/         # GitHub API client
│   ├── handlers/       # HTTP request handlers
│   └── models/         # Data structures
├── web/                # Svelte frontend
│   └── src/
│       ├── lib/        # Components (charts, stats, contributors)
│       └── App.svelte  # Main application
├── data/               # SQLite database (gitignored)
├── Makefile
└── go.mod
```

## API Endpoints

| Endpoint | Description |
|----------|-------------|
| `GET /api/health` | Health check |
| `GET /api/org` | Organization overview with available years |
| `GET /api/year/:year` | Statistics for a specific year |
| `GET /api/total` | All-time statistics |

## How It Works

1. **Sync** - The sync tool uses the GitHub API to fetch your organization's repositories, commits, pull requests, issues, and reviews. Data is stored in a local SQLite database.

2. **Serve** - The server provides a REST API for the frontend and serves the static web assets.

3. **View** - The Svelte frontend displays interactive dashboards with charts and statistics.

## Rate Limiting

The sync tool automatically handles GitHub API rate limiting:
- Uses 5 concurrent workers by default
- Automatically pauses and retries when rate limited
- Shows progress during sync

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

[MIT](LICENSE)
