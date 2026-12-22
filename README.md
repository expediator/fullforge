# FullForge

Full-stack productivity app — Go REST API backend with Vanilla JS frontend.

## Features

- **Todos**: Create, toggle done/undone, delete
- **Notes**: Create with tags, delete
- **Stats**: Live dashboard (todo counts, uptime)
- Zero external dependencies — standard library Go only

## Stack

- **Backend**: Go 1.22 stdlib (`net/http`, `encoding/json`, `sync`)
- **Frontend**: Vanilla JS + Tailwind CDN
- **Storage**: In-memory with sync.RWMutex (drop-in Redis/Postgres upgrade path)

## Run

```bash
go run src/main.go
# API on http://localhost:8080
# Open frontend/index.html in browser
```

## API

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/todos | List all todos |
| POST | /api/todos | Create todo `{title}` |
| PATCH | /api/todos/:id/toggle | Toggle done |
| DELETE | /api/todos/:id | Delete todo |
| GET | /api/notes | List all notes |
| POST | /api/notes | Create note `{title,body,tags}` |
| PUT | /api/notes/:id | Update note |
| DELETE | /api/notes/:id | Delete note |
| GET | /api/stats | Counts + uptime |
