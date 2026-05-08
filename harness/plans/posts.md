# Posts Plan — produced by PM subagent

**Feature:** Posts — Create, List, View, Delete
**Dispatched by:** Orchestrator v1 (Step 5 — sequential pipeline)

---

## Task Breakdown: Posts — Create, List, View, Delete

### T1 — Define Post model and PostStore
- **Role:** Engineer
- **Description:** Create the `Post` struct and an in-memory `PostStore` with methods to create, get by ID, list all, and delete a post. Follow the `UserStore` pattern: `sync.RWMutex` + `map[string]Post`.
- **Acceptance Criteria:**
  - [ ] `Post` struct has fields: `ID string`, `AuthorID string`, `AuthorName string`, `Body string`, `CreatedAt time.Time`
  - [ ] `PostStore.Create(authorID, authorName, body string) (Post, error)` returns error if body exceeds 280 characters
  - [ ] `PostStore.GetByID(id string) (Post, bool)` returns false if not found
  - [ ] `PostStore.List() []Post` returns all posts sorted newest-first
  - [ ] `PostStore.Delete(id, requesterID string) error` returns error if not found or requesterID does not match AuthorID
  - [ ] All methods are safe for concurrent use
  - [ ] Unit tests cover: create success, body-too-long error, get found/not-found, list ordering, delete success, delete wrong author
- **Files to create/modify:** `internal/store/post_store.go`, `internal/store/post_store_test.go`
- **Depends on:** none
- **Complexity:** M

---

### T2 — Implement PostHandler HTTP methods
- **Role:** Engineer
- **Description:** Create a `PostHandler` struct holding `*PostStore` and `*SessionStore`. Implement: `CreatePost`, `ListPosts`, `GetPost`, `DeletePost` as methods.
- **Acceptance Criteria:**
  - [ ] `POST /posts` — reads `body` from JSON, resolves session cookie → AuthorID/AuthorName, calls `PostStore.Create`, returns 201 with created post JSON; 400 if body missing or >280 chars; 401 if no valid session
  - [ ] `GET /posts` — calls `PostStore.List`, returns 200 with JSON array (empty array not null when no posts); no auth required
  - [ ] `GET /posts/{id}` — returns 200 with post JSON or 404; no auth required
  - [ ] `DELETE /posts/{id}` — resolves session, calls `PostStore.Delete`, returns 204; 401 if no session; 403 if wrong author; 404 if not found
  - [ ] Tests using `httptest` cover all status-code cases above
- **Files to create/modify:** `internal/handler/post_handler.go`, `internal/handler/post_handler_test.go`
- **Depends on:** T1
- **Complexity:** L

---

### T3 — Wire PostHandler routes and inject dependencies
- **Role:** Engineer
- **Description:** Instantiate `PostStore` and `PostHandler` in `main.go`, register four post routes in `routes.go`.
- **Acceptance Criteria:**
  - [ ] `PostStore` instantiated in `cmd/server/main.go` and passed to `PostHandler`
  - [ ] `routes.go` registers: `POST /posts`, `GET /posts`, `GET /posts/{id}`, `DELETE /posts/{id}`
  - [ ] Server starts without errors
  - [ ] `GET /posts` returns `200 []`; `POST /posts` without cookie returns `401`
- **Files to create/modify:** `cmd/server/main.go`, `internal/server/routes.go`
- **Depends on:** T2
- **Complexity:** XS

---

## Dependency Graph

```
T1 (PostStore) ──► T2 (PostHandler) ──► T3 (Wire routes)

Sequential — no parallelism possible in this feature.
(All tasks depend on the previous one.)
```
