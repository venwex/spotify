# Spotify Music Streaming API

A Spotify-like backend written in Go. The API implements JWT authentication, refresh-token rotation, Free/Premium subscriptions, track search and playback, playlists, favorites, listening history, PostgreSQL persistence, Redis caching, and administrator operations.

## Tech stack

Go, Chi, SQLx, PostgreSQL, Redis, JWT, Goose, Docker Compose, Swagger/OpenAPI.

## Run with Docker

```bash
cp .env.example .env
docker compose up --build
```

The API starts on `http://localhost:8080` by default. Docker Compose waits for PostgreSQL and Redis to become healthy, applies Goose migrations, and then starts the application.

## Swagger

Swagger UI:

```text
http://localhost:8080/swagger/index.html
```

Raw specifications:

```text
http://localhost:8080/swagger/doc.json
docs/swagger.yaml
```

Protected endpoints use Bearer authentication. Sign in, copy `access_token`, click **Authorize** in Swagger UI, and enter:

```text
Bearer <access_token>
```

Handler annotations are included. To regenerate the specification after changing endpoints:

```bash
go install github.com/swaggo/swag/cmd/swag@v1.16.6
swag init -g cmd/api/main.go -o docs --parseInternal
go mod tidy
```

## Main API groups

- `Auth`: sign-up, sign-in, refresh, sign-out
- `Users`: current profile and username update
- `Tracks`: catalog, search, track details, playback
- `Playlists`: CRUD and track management
- `Favorites`: list, add, remove
- `Admin`: track management and subscription changes

## Configuration

All supported environment variables are listed in `.env.example`. Do not commit a real `.env` file or production JWT/database credentials.
