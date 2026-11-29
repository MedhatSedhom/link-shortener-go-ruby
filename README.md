# Link Shortener (Go + Ruby)

[![CI](https://github.com/MedhatSedhom/link-shortener-go-ruby/actions/workflows/ci.yml/badge.svg)](https://github.com/MedhatSedhom/link-shortener-go-ruby/actions)

A two-service URL shortener: a **Go** service handles the hot path (redirects and atomic click counting) and a **Ruby / Sinatra** dashboard lets people create links and see click stats. The services talk over a small JSON REST API.

## Why this project

- **Polyglot microservices:** each language does what it is good at. Go serves fast, concurrent redirects with a single static binary; Ruby gives a quick, readable web UI.
- **Clean service boundary:** the dashboard never touches the database. It only uses the Go REST API, so either side can be replaced.
- **Tested and automated:** Go tests run against a real in-memory SQLite database, RSpec covers the dashboard with the API stubbed, and GitHub Actions runs both plus a Docker build on every push.

## Architecture

```
Browser ──► Ruby dashboard (Sinatra, :4567) ──REST/JSON──► Go shortener (:8080) ──► SQLite
Visitor ──► GET /{code} ─────────────────────────────────► Go shortener ── 302 ──► target URL
```

## Tech stack

| Area | Tools |
|---|---|
| Redirect service | Go 1.24, `net/http` (method routing), SQLite via pure-Go `modernc.org/sqlite` |
| Dashboard | Ruby 3.3, Sinatra 4, ERB, Net::HTTP |
| Tests | `go test` with `httptest`, RSpec, Rack::Test, WebMock |
| DevOps | Docker multi-stage builds, docker-compose, GitHub Actions |

## Quick start

```bash
docker compose up --build
# Dashboard: http://localhost:4567
# API:       http://localhost:8080/api/links
```

## REST API (Go service)

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/links` | Create a link. Body: `{"url": "https://...", "code": "optional"}` |
| `GET` | `/api/links` | List links, most clicked first |
| `GET` | `/api/links/{code}` | Get one link with its click count |
| `DELETE` | `/api/links/{code}` | Delete a link |
| `GET` | `/{code}` | 302 redirect to the target and count the click |
| `GET` | `/healthz` | Health check |

```bash
curl -X POST localhost:8080/api/links -d '{"url":"https://example.com/docs","code":"docs"}'
curl -i localhost:8080/docs   # 302 Location: https://example.com/docs
```

Validation: only absolute `http(s)` URLs are accepted, custom codes must be 3 to 32 letters, digits, `-` or `_`, and duplicate codes return `409 Conflict`. Generated codes use a crypto-random alphabet without look-alike characters (`0/O`, `1/l`).

## Running tests locally

```bash
cd shortener && go test ./...
cd dashboard && bundle install && bundle exec rspec
```

## Design notes

- Click counting uses a single `UPDATE ... RETURNING` statement, so a redirect is one atomic database round trip with no read-then-write race.
- The dashboard escapes all API data before rendering and shows a friendly error if the Go service is down instead of crashing.
- All sample data in tests is made up.
