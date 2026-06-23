# go-service

A small **Go + Gin** HTTP service organised by **feature package**. Each resource
is a self-contained package under `internal/`, and shared plumbing (a generic,
concurrency-safe in-memory store) lives in `internal/store`.

## Architecture at a glance

```
cmd/server/main.go            config.Load() → server.New() → r.Run(:PORT)
        │
        ▼
internal/server/server.go     builds the gin.Engine, mounts /health and the /api group,
        │                     and registers every feature package's handler
        ▼
internal/<resource>/          one package per resource, each with:
   ├─ model.go                the struct + json tags
   ├─ handler.go              gin routes (thin: bind JSON, call service, write JSON)
   ├─ service.go              business logic; owns a *store.Store[Model]
   └─ service_test.go         table-ish unit test
        │
        ▼
internal/store/store.go       generic Store[T] guarded by a sync.Mutex (thread-safe)
```

Resources: `user · organization · project · task · comment · tag · invoice ·
payment · notification · webhook · api_key · audit_log`.

## Why it's shaped this way

- **Package-per-feature, not layer-per-folder.** Everything about `user` lives in
  `internal/user`. You change one feature by touching one directory. This is the
  idiomatic Go answer to "where does this code go?".
- **Generics for the store.** `Store[T any]` is written once and reused by every
  service (`store.New[User]()`), so there's no copy-pasted CRUD map per resource.
- **`sync.Mutex` around the map.** Gin serves each request on its own goroutine, so
  the shared store must be safe for concurrent access — every `List`/`Create` takes
  the lock.
- **Handlers stay thin.** Bind the body, call the service, translate to a status
  code. No business logic in the HTTP layer.

## Run it

```bash
go run ./cmd/server          # listens on :8080 (PORT env overrides)
go test ./...                # unit tests
docker build -t go-service . # distroless final image
```

## API

```
GET  /health
GET  /api/users
POST /api/users      {"email":"a@b.c","full_name":"Ada", ...}
# …same GET/POST pair for every resource
```

## Honest limitations (next steps)

- **In-memory store** — data is lost on restart; the real version swaps `store`
  for a Postgres-backed repository behind the same method set.
- Only `GET`(list) and `POST`(create) are wired; `Get/Update/Delete` are the
  obvious next routes.
- No auth/validation middleware yet; `gin` makes both a small addition.
- `List` returns map-iteration order (unordered) — fine for a demo, not for a UI.

## Layout

```
cmd/server/        entrypoint
internal/
  config/          env-driven settings
  server/          gin engine + route registration
  store/           generic concurrency-safe store
  <resource>/      model + handler + service + test
```
