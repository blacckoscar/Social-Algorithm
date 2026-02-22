# FeedAlgo — Addictive Feed Algorithm (TikTok / Instagram style)

A full **Go** application that implements an **industry-standard, engagement-driven recommendation feed** similar to TikTok, Instagram, and Twitter. It includes auth, posts, engagement events (view, like, comment, share), and a **personalized ranking algorithm** with recency, affinity, and exploration.

## Features

- **JWT auth**: Register, login, protected routes
- **Posts**: Create content (image, video, text) with optional duration for video
- **Engagement**: Record views (with watch time), likes, comments, shares — all feed into the algorithm
- **Feed API**: Personalized feed that combines:
  - **Engagement score**: weighted likes, comments, shares, and **completion rate** (watch time / duration) so “addictive” content ranks higher
  - **Recency**: exponential decay so newer posts get a boost
  - **User affinity**: more from creators you’ve already engaged with (filter-bubble effect)
  - **Exploration**: random “discovery” slots so the feed isn’t only echo chamber
- **SQLite** for persistence; optional env config for port, DB path, JWT secret, and algorithm knobs

## Quick start

```bash
# Install deps
go mod tidy

# Run server (default port 8080)
go run ./cmd/server
```

Server will be at `http://localhost:8080`. Use `PORT=3000` to change port.

## API

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/api/register` | No | Register: `{"handle","email","password"}` → `{user, token}` |
| POST | `/api/login` | No | Login: `{"handle","password"}` → `{user, token}` |
| GET | `/api/feed?limit=30` | Optional | Personalized feed (anonymous = trending) |
| POST | `/api/posts` | Bearer | Create post: `{"kind","caption","media_url","duration_sec"}` |
| GET | `/api/posts/{id}` | No | Get single post |
| POST | `/api/posts/{id}/view` | Bearer | Record view: `{"watch_sec": 12}` |
| POST | `/api/posts/{id}/like` | Bearer | Like |
| POST | `/api/posts/{id}/share` | Bearer | Share |
| POST | `/api/posts/{id}/comment` | Bearer | Comment: `{"text":"..."}` |
| GET | `/health` | No | Health check |

Protected routes use header: `Authorization: Bearer <token>`.

## Algorithm (industry-style)

1. **Engagement rate**  
   `(w_likes*likes + w_comments*comments + w_shares*shares + w_completion*completion) / (views+1)`  
   Completion = total watch time / (duration × views), capped — so high watch-through content scores higher (TikTok-style).

2. **Recency**  
   `exp(-lambda * hours_old)` so newer posts rank higher; configurable decay and max age.

3. **Affinity**  
   If the user has liked/viewed this creator before, score is multiplied by `1 + affinity_weight * log(1 + affinity_sum)`.

4. **Exploration**  
   A fraction of feed slots (e.g. 15%) are replaced with random discovery posts to avoid a pure filter bubble.

5. **Deduplication**  
   For logged-in users, recently seen post IDs are excluded from the candidate pool so the feed feels fresh.

Tuning is via env (see below); defaults are set for a balanced, addictive-style feed.

## Configuration (env)

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP port |
| `DB_PATH` | `./data/feedalgo.db` | SQLite file path |
| `JWT_SECRET` | (change in prod) | Secret for JWT signing |
| `RECENCY_DECAY` | `0.08` | Recency decay rate (higher = newer matters more) |
| `EXPLORATION_RATE` | `0.15` | Fraction of feed that is discovery (0–1) |
| `RECENCY_MAX_HOURS` | `168` | Max hours for recency (e.g. 1 week) |
| `AFFINITY_WEIGHT` | `2.0` | How much creator affinity boosts score |

## Project layout

```
cmd/server/         # Entry point
internal/
  api/              # HTTP handlers + router
  auth/             # JWT issue/parse
  config/           # Config from env
  feed/             # Feed service (algorithm + store)
  algorithm/        # Scoring, ranking, exploration
  models/           # User, Post, Engagement, FeedItem
  store/            # SQLite: users, posts, engagements
```

## Example flow

1. Register and login → get `token`.
2. Create a few posts (optionally with `duration_sec` for video).
3. Call `GET /api/feed` (with or without `Authorization: Bearer <token>`).
4. As a logged-in user, record views with `watch_sec`, and like/comment/share.
5. Next `GET /api/feed` returns a personalized, ranked feed: engaging + recent + from creators you interact with, with some discovery mixed in.

You can run the server and drive it with curl or any HTTP client; add a frontend later if you want.
