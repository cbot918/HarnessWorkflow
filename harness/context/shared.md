# Shared Context Block — CyFeed Project

This block appears at the TOP of every subagent prompt, unchanged across all dispatches.
When used via the Anthropic API, mark this block with `cache_control: {"type": "ephemeral"}`
so it is cached after the first subagent and reused by all subsequent dispatches in the same session.

---

## Project: CyFeed Social Media App

**Module:** `cyfeed`
**Language:** Go 1.25 + Vue 3 (Vite 5)
**Router:** `github.com/go-chi/chi/v5`
**Port:** `:8090`

## Directory Layout

```
social-media/
  cmd/server/main.go          ← entry point; instantiates stores, calls server.New(...)
  internal/
    server/
      server.go               ← Server struct (holds all store fields); New(...) accepts them
      routes.go               ← all route registration; instantiates handler structs inline
    handler/
      health.go               ← GET /health
      auth_handler.go         ← AuthHandler{Register, Login, Logout}
      post_handler.go         ← PostHandler{CreatePost, ListPosts, GetPost, DeletePost}
      comment_handler.go      ← CommentHandler{AddComment, ListComments, DeleteComment}
    store/
      user_store.go           ← UserStore; ErrNotFound, ErrDuplicateEmail
      session_store.go        ← SessionStore
      post_store.go           ← PostStore; ErrForbidden
      comment.go              ← CommentStore
  frontend/src/
    App.vue
    components/
      CommentSection.vue
```

## Coding Patterns

### Store pattern
```go
type FooStore struct {
    mu    sync.RWMutex
    byID  map[string]Foo
}
func NewFooStore() *FooStore { return &FooStore{byID: make(map[string]Foo)} }
// Write methods: mu.Lock() / defer mu.Unlock()
// Read methods:  mu.RLock() / defer mu.RUnlock()
```

### Handler pattern
```go
type FooHandler struct {
    FooStore     *store.FooStore
    SessionStore *store.SessionStore
    UserStore    *store.UserStore
}
func (h *FooHandler) Create(w http.ResponseWriter, r *http.Request) { ... }
```

### Session resolution (copy this exactly)
```go
cookie, err := r.Cookie("session_id")
if err != nil { http.Error(w, `{"error":"unauthorized"}`, 401); return }
sess, err := h.SessionStore.Get(cookie.Value)
if err != nil { http.Error(w, `{"error":"unauthorized"}`, 401); return }
user, err := h.UserStore.GetByID(sess.UserID)
if err != nil { http.Error(w, `{"error":"unauthorized"}`, 401); return }
```

### JSON response helpers (use these, don't re-invent)
```go
func jsonOK(w http.ResponseWriter, code int, v any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(code)
    json.NewEncoder(w).Encode(v)
}
func jsonErr(w http.ResponseWriter, code int, msg string) {
    jsonOK(w, code, map[string]string{"error": msg})
}
```

### Chi URL params in tests
```go
rctx := chi.NewRouteContext()
rctx.URLParams.Add("id", "some-id")
r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
```

### Wiring a new feature (checklist)
1. `internal/store/foo_store.go` — new store
2. `internal/handler/foo_handler.go` — new handler struct
3. `internal/server/server.go` — add `fooStore *store.FooStore` field; add param to `New(...)`
4. `internal/server/routes.go` — instantiate handler, register routes
5. `cmd/server/main.go` — `store.NewFooStore()`, pass to `server.New(...)`

## Sentinel Errors (already declared — reuse, do not redeclare)
- `store.ErrNotFound` — declared in `user_store.go`
- `store.ErrDuplicateEmail` — declared in `user_store.go`
- `store.ErrForbidden` — declared in `post_store.go`

## Test Commands
```bash
go test ./...          # run all tests (from social-media/)
go build ./...         # verify compilation
npm run build          # verify frontend (from social-media/frontend/)
```
