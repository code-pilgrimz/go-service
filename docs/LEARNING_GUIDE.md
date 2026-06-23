# Learning guide — explain go-service cold

Study order: `cmd/server/main.go` → `internal/server/server.go` →
`internal/user/handler.go` → `internal/user/service.go` →
`internal/store/store.go` → `internal/user/model.go`.

## Trace a request

> "What happens on `POST /api/users`?"

```
1. gin matches the route registered in user.Handler.Register → user.Handler.create
2. c.ShouldBindJSON(&m) decodes the body into a User; bad JSON → 400
3. handler calls h.svc.Create(m) — handler holds no logic
4. service calls its store.Create(m); the store locks the mutex, assigns the next
   id, stores the row, unlocks, returns (id, row)
5. service sets v.ID = id and returns it
6. handler writes 201 + the JSON of the created user
```

## Questions you must answer

**Q: Why one package per resource instead of folders by layer?**
- It's the idiomatic Go style: high cohesion, low coupling. Everything about
  `user` is in `internal/user`, so a change is local. Go also enforces it — the
  package boundary is a real compile-time wall, not a convention.

**Q: Explain `Store[T any]`.**
- A generic container: `T` is the row type. `store.New[User]()` gives a store of
  users. It holds `map[int]T` + a `seq` counter + a `sync.Mutex`. Generics mean I
  write the CRUD once and every service reuses it type-safely — no `interface{}`,
  no casting.

**Q: Why the mutex? Walk me through the concurrency.**
- Gin handles each request on its own goroutine. They share one `*Store`. Without
  the lock, two concurrent `Create`s could read the same `seq` or corrupt the map
  (Go maps aren't safe for concurrent writes — it panics). `mu.Lock()/defer
  Unlock()` makes each operation atomic.

**Q: What does `defer` do here?**
- `defer s.mu.Unlock()` runs when the function returns, no matter which path — so
  the lock is always released even if the body grows an early `return` later.
  Standard Go idiom for paired acquire/release.

**Q: How is the server assembled?**
- `server.New()` builds the `gin.Engine`, adds `/health`, makes an `/api` group,
  and calls each package's `NewHandler().Register(api)`. `main` loads config and
  calls `r.Run(":"+port)`. Adding a resource = new package + one `Register` line.

**Q: How would you make it persistent?**
- Define a `Repository` interface with the same `List/Create/...` methods, give the
  service that interface instead of a concrete `*Store`, and provide a Postgres
  implementation (`database/sql` or `pgx`). The service code doesn't change — that's
  the point of depending on the interface.

## Extend it live

> "Add `GET /api/users/{id}`."
1. `store.go`: add `func (s *Store[T]) Get(id int) (T, bool)` (lock, look up).
2. `service.go`: add `func (svc *Service) Get(id int) (User, bool)`.
3. `handler.go`: add `g.GET("/:id", h.get)`; parse `c.Param("id")` with
   `strconv.Atoi`, 404 if not found, else 200.
4. `service_test.go`: add a create-then-get assertion.

## Name the weaknesses
- In-memory only (no persistence) — the headline gap.
- Only list/create are wired up.
- No input validation beyond JSON binding; no auth.
- `List` order is non-deterministic (map iteration).
- No graceful shutdown (`http.Server` + `signal.NotifyContext`) yet.

## Two-minute pitch
> "go-service is a Gin HTTP service organised by feature package. Each resource is
> its own package with a model, a thin handler, and a service. The services share a
> generic, mutex-guarded in-memory store written once with Go generics. It's
> stateless and concurrency-safe; to productionise it I'd put a `Repository`
> interface in front of the store and back it with Postgres without touching the
> services."

You also get a credibility bonus here: being able to explain Go **generics** and
**goroutine-safe shared state** is exactly what a Go interviewer probes for.
