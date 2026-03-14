# 🏆 Capstone — URL Shortener API

**Day 2 · 1.5 hours · Everything. All of it.**

A production-structured REST API. Shorten URLs, redirect, track clicks,
log every request, handle errors cleanly. Four files, zero dependencies.

## Endpoints
| Method | Path | Description |
|--------|------|-------------|
| POST | /api/shorten | Create a short link |
| GET | /api/links | List all links |
| GET | /api/links/{code} | Get one link |
| DELETE | /api/links/{code} | Delete a link |
| GET | /r/{code} | Redirect to original URL |
| GET | /health | Health check |

## How to run (solution)
```bash
cd solution
go run .

# In another terminal:
curl -X POST localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://go.dev"}'

curl localhost:8080/api/links
```

## Files
| File | Responsibility |
|------|---------------|
| store.go | Data layer — Link struct, Store with RWMutex |
| handlers.go | HTTP handlers — one function per endpoint |
| middleware.go | Logging + CORS middleware |
| main.go | Wiring — routes, middleware chain, server start |

## Concepts practiced
- Struct methods with pointer receivers
- sync.RWMutex (RLock for reads, Lock for writes)
- JSON encoding with struct tags
- Go 1.22 routing with PathValue()
- Middleware pattern: func(http.Handler) http.Handler
- Dependency injection via Handler struct
- Sentinel errors with errors.Is()
- HTTP redirects and status codes
