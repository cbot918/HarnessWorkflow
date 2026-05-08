# Profiles Plan — produced by PM subagent (orchestrator-corrected)

**Feature:** User Profiles — bio, website, GET/PUT endpoints
**Dispatched by:** Orchestrator v2 (Step 7 — cost control focus)
**Orchestrator note:** PM used `int64` for UserID; corrected to `string` (project uses UUID strings). T2 Vitest setup dropped; `npm run build` is sufficient verification.

---

### T1 — ProfileStore
- **Role:** Engineer
- **Description:** `Profile` struct (`UserID string`, `Bio string` max 200 chars, `Website string` max 100 chars). `ProfileStore`: `sync.RWMutex` + `map[string]Profile`. Methods: `GetByUserID(userID string) Profile` (returns zero-value Profile if none exists — never errors), `Upsert(userID, bio, website string) (Profile, error)` (validates lengths).
- **Acceptance Criteria:**
  - [ ] `Profile` has `UserID string`, `Bio string`, `Website string`
  - [ ] `GetByUserID` returns zero-value `Profile{}` (not an error) when no profile exists
  - [ ] `Upsert` persists and returns the updated profile
  - [ ] `Upsert` errors if bio > 200 chars
  - [ ] `Upsert` errors if website > 100 chars
  - [ ] All methods concurrent-safe (RWMutex)
  - [ ] Tests: get non-existent returns empty, upsert creates, upsert updates, bio too long, website too long
- **Files to create/modify:** `internal/store/profile_store.go`, `internal/store/profile_store_test.go`
- **Depends on:** none
- **Complexity:** S

---

### T2 — ProfilePage.vue static component
- **Role:** Engineer
- **Description:** Static Vue 3 SFC in `frontend/src/components/ProfilePage.vue`. Shows: placeholder avatar (div or img), bio placeholder text, website anchor tag (`href="#"`), non-functional Edit button. No API calls. Pure template + scoped styles.
- **Acceptance Criteria:**
  - [ ] File exists and is valid Vue 3 SFC (`<script setup>`, `<template>`, `<style scoped>`)
  - [ ] Bio text element present
  - [ ] `<a>` anchor tag present
  - [ ] `<button>` with text "Edit" present
  - [ ] No fetch/axios/HTTP calls
  - [ ] `npm run build` succeeds from `frontend/`
- **Files to create/modify:** `frontend/src/components/ProfilePage.vue`
- **Depends on:** none
- **Complexity:** XS

---

### T3 — ProfileHandler
- **Role:** Engineer
- **Description:** `ProfileHandler` struct holding `*store.ProfileStore`, `*store.SessionStore`, `*store.UserStore`. Two methods:
  - `GetProfile` (`GET /users/{userID}/profile`) — public. Read `userID` via `chi.URLParam`. Call `ProfileStore.GetByUserID`. Return 200 + profile JSON always (never 404).
  - `UpdateProfile` (`PUT /users/{userID}/profile`) — auth required. Resolve session (cookie → session → user). Return 403 if `user.ID != urlUserID`. Decode `{"bio":"...","website":"..."}`. Call `ProfileStore.Upsert`. Return 200 + updated profile; 422 if validation error; 400 if malformed JSON.
- **Acceptance Criteria:**
  - [ ] `GET /users/{userID}/profile` → 200 with JSON for any userID (empty bio/website if no profile)
  - [ ] `PUT /users/{userID}/profile` → 200 with updated profile when auth user matches userID
  - [ ] `PUT /users/{userID}/profile` → 401 if no/invalid session
  - [ ] `PUT /users/{userID}/profile` → 403 if auth user ≠ userID param
  - [ ] `PUT /users/{userID}/profile` → 422 if bio or website too long
  - [ ] `PUT /users/{userID}/profile` → 400 if malformed JSON
  - [ ] Tests use httptest and cover all status-code cases
- **Files to create/modify:** `internal/handler/profile_handler.go`, `internal/handler/profile_handler_test.go`
- **Depends on:** T1
- **Complexity:** M

---

### T4 — Wire profile routes
- **Role:** Engineer
- **Description:** Add `profileStore *store.ProfileStore` to `Server` struct + `New(...)`. Register routes in `routes.go`. Instantiate in `main.go`.
- **Acceptance Criteria:**
  - [ ] `server.New(...)` compiles with ProfileStore param
  - [ ] `GET /users/{userID}/profile` returns 200 without auth
  - [ ] `PUT /users/{userID}/profile` returns 401 without auth cookie
  - [ ] `go build ./...` succeeds; `go test ./...` all pass
- **Files to create/modify:** `internal/server/server.go`, `internal/server/routes.go`, `cmd/server/main.go`
- **Depends on:** T3
- **Complexity:** S

---

## Dependency Graph
```
Level 0 (PARALLEL): T1 (ProfileStore) + T2 (ProfilePage.vue)
Level 1 (sequential): T3 (ProfileHandler — needs T1)
Level 2 (sequential): T4 (Wire routes — needs T3)
```
