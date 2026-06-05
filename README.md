# GitHub Gists API

A simple HTTP API server that exposes a user's public GitHub Gists at `/<username>`.

## Requirements

- [Go 1.22+](https://go.dev/dl/) — to build and test locally
- [Docker](https://docs.docker.com/get-docker/) — to build and run the container

## Running locally

```bash
go run .
```

The server starts on port `8080` by default. Override with the `PORT` environment variable.

### Optional: GitHub token

To avoid GitHub API rate limits (60 req/hour unauthenticated), set a personal access token:

```bash
export GITHUB_TOKEN=your_token_here
go run .
```

### Endpoints

| Endpoint | Description |
|----------|-------------|
| `GET /<username>` | Lists public gists for the given GitHub user |
| `GET /health` | Health check |

Query parameters for `/<username>`:
- `page` — page number (default: `1`)
- `per_page` — results per page, max 100 (default: `30`)

**Example:**

```bash
curl http://localhost:8080/octocat
curl "http://localhost:8080/octocat?page=2&per_page=10"
```

## Running tests

```bash
go test ./... -v -cover
```

Expected output shows 6 passing tests covering: success response, user not found (404), GitHub errors (502), pagination parameters, health endpoint, and auth header forwarding.

## Docker

### Build

```bash
docker build -t gist-api .
```

The Dockerfile uses a **multi-stage build**: Go compiles a static binary in the `golang:1.22-alpine` stage; the final image is based on `scratch` (no OS), keeping the image minimal. The container runs as UID `65534` (the conventional `nobody` user) — not root.

### Run

```bash
docker run -p 8080:8080 gist-api
```

With a GitHub token:

```bash
docker run -p 8080:8080 -e GITHUB_TOKEN=your_token_here gist-api
```

### Test it

```bash
curl http://localhost:8080/octocat
curl http://localhost:8080/health
```

## Design notes

- No external dependencies — uses only the Go standard library.
- Pagination is passed through to the GitHub API via query parameters.
- An optional `GITHUB_TOKEN` env var is forwarded as a Bearer token to increase the rate limit from 60 to 5000 requests/hour.
- The server sets a 10-second timeout on outbound GitHub API calls.
