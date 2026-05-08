# Comments Plan — produced by PM subagent

**Feature:** Comments — Add, list, delete comments on posts
**Dispatched by:** Orchestrator v2 (Step 6 — parallel pipeline)

---

### T1 — Implement CommentStore
- **Role:** Engineer
- **Description:** Create in-memory `CommentStore` following `sync.RWMutex` + map pattern. `Comment` struct: `ID`, `PostID`, `UserID`, `Body` (string), `CreatedAt` (time.Time). Methods: `Add(comment Comment) (Comment, error)` (rejects body >280 chars), `ListByPost(postID string) []Comment` (newest-first), `Delete(commentID, userID string) error` (ErrNotFound or ErrForbidden).
- **Acceptance Criteria:**
  - [ ] `Comment` struct has fields `ID`, `PostID`, `UserID`, `Body`, `CreatedAt`
  - [ ] `Add` rejects body >280 chars with non-nil error
  - [ ] `ListByPost` returns comments in descending `CreatedAt` order
  - [ ] `Delete` errors when userID does not own the comment
  - [ ] `Delete` errors when commentID does not exist
  - [ ] All methods safe for concurrent use (RWMutex)
  - [ ] Tests: Add success, body too long, ListByPost ordering, Delete success, Delete wrong user, Delete not found
- **Files to create/modify:** `internal/store/comment.go`, `internal/store/comment_test.go`
- **Depends on:** none
- **Complexity:** S

---

### T2 — Build CommentSection.vue static component
- **Role:** Engineer
- **Description:** Create static Vue 3 SFC `CommentSection.vue`. Render at least two hardcoded placeholder comments and a `<textarea>` input. No API calls. Pure UI structure.
- **Acceptance Criteria:**
  - [ ] `frontend/src/components/CommentSection.vue` exists and is valid Vue 3 SFC syntax
  - [ ] At least two hardcoded placeholder comments rendered in template
  - [ ] `<textarea>` element present
  - [ ] No fetch/axios/HTTP calls in component
  - [ ] `npm run build` succeeds
- **Files to create/modify:** `frontend/src/components/CommentSection.vue`
- **Depends on:** none
- **Complexity:** XS

---

### T3 — Implement CommentHandler
- **Role:** Engineer
- **Description:** `CommentHandler` struct holding `*store.CommentStore` and `*store.SessionStore`. Three methods: `AddComment` (POST, auth required, 201), `ListComments` (GET, public, 200), `DeleteComment` (DELETE, auth required, 204/403/404).
- **Acceptance Criteria:**
  - [ ] `AddComment` returns 401 without valid session
  - [ ] `AddComment` returns 400 if body >280 chars
  - [ ] `AddComment` returns 201 with created comment JSON on success
  - [ ] `ListComments` returns 200 with JSON array (no auth required)
  - [ ] `DeleteComment` returns 403 when user doesn't own comment
  - [ ] `DeleteComment` returns 404 when comment not found
  - [ ] `DeleteComment` returns 204 on success
  - [ ] Tests with httptest cover all status-code cases
- **Files to create/modify:** `internal/handler/comment_handler.go`, `internal/handler/comment_handler_test.go`
- **Depends on:** T1
- **Complexity:** M

---

### T4 — Wire comment routes into server
- **Role:** Engineer
- **Description:** Add `CommentStore` field to `Server` struct, update `New(...)`, register 3 comment routes in `routes.go`, instantiate `CommentStore` in `main.go`.
- **Acceptance Criteria:**
  - [ ] `server.go` has CommentStore field; `New(...)` accepts it
  - [ ] Routes registered: `POST /posts/{postID}/comments`, `GET /posts/{postID}/comments`, `DELETE /posts/{postID}/comments/{commentID}`
  - [ ] `go build ./...` succeeds
  - [ ] `GET /posts/any/comments` returns 200
- **Files to create/modify:** `internal/server/server.go`, `internal/server/routes.go`, `cmd/server/main.go`
- **Depends on:** T3
- **Complexity:** S

---

## Dependency Graph

```
Level 0 (PARALLEL): T1 (CommentStore) + T2 (CommentSection.vue)
Level 1 (sequential): T3 (CommentHandler — needs T1)
Level 2 (sequential): T4 (Wire routes — needs T3)
```
