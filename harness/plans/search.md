# Search Plan — produced by PM subagent

**Feature:** Search Posts — GET /search?q=<query>
**Dispatched by:** Orchestrator v2 (Step 9 — 5-role pipeline)

---

### T1 — Add Search Posts Handler and Route
- **Role:** Engineer
- **Description:** Add `SearchPosts` method to `PostHandler`. Reads `q` query param, calls `PostStore.List()`, filters in-memory (case-insensitive contains on Body or AuthorName). Empty/missing `q` returns all posts. Register `GET /search` in `routes.go` — public, no auth.
- **Acceptance Criteria:**
  - [ ] `GET /search?q=hello` → 200, only posts matching "hello" (case-insensitive) in body or author name
  - [ ] `GET /search?q=HELLO` → case-insensitive match
  - [ ] `GET /search` (no q) → 200, all posts
  - [ ] `GET /search?q=nomatch` → 200, `[]` (not null)
  - [ ] Response shape: `id`, `author_id`, `author_name`, `body`, `created_at`
  - [ ] No auth required; no 401 for unauthenticated callers
- **Files to create/modify:** `internal/handler/post_handler.go`, `internal/server/routes.go`
- **Depends on:** none
- **Complexity:** S

---

## Pipeline for this feature: PM → Engineer → QA → Reviewer → Deployer
