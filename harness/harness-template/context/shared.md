# Shared Context Block — {{PROJECT_NAME}}
#
# PURPOSE: This file is injected at the top of EVERY subagent prompt (PM, Engineer, QA, Reviewer, Deployer).
# It must be byte-for-byte identical in each prompt so the Anthropic API can cache it.
# Do NOT customize it per role — one canonical version only.
#
# HOW TO FILL IN:
# Replace every {{PLACEHOLDER}} below with your project's actual content.
# Delete the comment lines (lines starting with #) when done.
# Keep this file under ~3,000 tokens — every byte here is paid on every subagent dispatch.

---

# Shared Context — {{PROJECT_NAME}}

## Tech Stack

**{{TECH_STACK}}**
# Examples:
#   Go 1.22 + Chi v5 router + Vue 3 + Vite
#   Python 3.12 + FastAPI + React 18 + Vite
#   Node 20 + Express + Next.js 14

## Project Root

`{{PROJECT_ROOT}}`
# Absolute path to the project directory, e.g. /home/user/projects/myapp

## Directory Layout

```
{{DIRECTORY_LAYOUT}}
```
# Paste the key directories and files only — not a full `tree` dump.
# Engineers need to know where to create files. Include:
#   - Source entry point (e.g. cmd/server/main.go or src/main.ts)
#   - Store / model layer directory
#   - Handler / controller / route directory
#   - Test file locations
#   - Frontend source (if applicable)
# Example (Go):
#   cmd/server/main.go       — entry point; instantiates stores + server
#   internal/store/          — data layer (one file per entity)
#   internal/handler/        — HTTP handlers (one file per domain)
#   internal/server/server.go — Server struct
#   internal/server/routes.go — route registration

## Store / Model Pattern

```{{STORE_LANGUAGE}}
{{STORE_PATTERN}}
```
# Paste a minimal skeleton of your data store pattern.
# Include: the struct definition, the constructor, and one example method.
# Why: Engineers must follow this pattern exactly. Without it they invent their own.
#
# Example (Go):
#   type WidgetStore struct {
#       mu    sync.RWMutex
#       byID  map[string]Widget
#   }
#   func NewWidgetStore() *WidgetStore {
#       return &WidgetStore{byID: make(map[string]Widget)}
#   }
#   func (s *WidgetStore) GetByID(id string) (Widget, error) {
#       s.mu.RLock()
#       defer s.mu.RUnlock()
#       w, ok := s.byID[id]
#       if !ok { return Widget{}, ErrNotFound }
#       return w, nil
#   }

## Handler / Controller Pattern

```{{HANDLER_LANGUAGE}}
{{HANDLER_PATTERN}}
```
# Paste a minimal skeleton of your HTTP handler / controller pattern.
# Include: the struct definition with its dependencies, and one example method signature.
# Why: Engineers must know whether handlers are free functions or struct methods,
#      what dependencies are injected, and how errors are returned.
#
# Example (Go + Chi):
#   type WidgetHandler struct {
#       store *store.WidgetStore
#   }
#   func (h *WidgetHandler) Create(w http.ResponseWriter, r *http.Request) {
#       // decode → validate → store → respond
#   }

## Session / Auth Resolution

```{{SESSION_LANGUAGE}}
{{SESSION_PATTERN}}
```
# Paste the EXACT snippet Engineers must copy-paste for resolving the current user from a request.
# This is the most common source of drift between handlers — make it a copy-paste, not a paraphrase.
#
# Example (Go, cookie session):
#   cookie, err := r.Cookie("session_id")
#   if err != nil { http.Error(w, "unauthorized", 401); return }
#   sess, err := h.sessions.Get(cookie.Value)
#   if err != nil { http.Error(w, "unauthorized", 401); return }
#   userID := sess.UserID

## Sentinel Errors

```
{{SENTINEL_ERRORS}}
```
# List the sentinel errors your project defines and how to check them.
# Why: Engineers must use errors.Is (Go) or equivalent — not string comparison or ==.
#
# Example:
#   store.ErrNotFound      — entity does not exist → respond 404
#   store.ErrDuplicate     — unique constraint violation → respond 409
#   store.ErrForbidden     — caller does not own the resource → respond 403
#   Check with: errors.Is(err, store.ErrNotFound)

## Test Commands

```
{{TEST_COMMANDS}}
```
# The exact commands Engineers and QA must run to verify their work.
# Include per-package commands if tests are slow to run globally.
#
# Example:
#   Run all tests:        go test ./...
#   Run handler tests:    go test ./internal/handler/...
#   Run store tests:      go test ./internal/store/...
#   Run with race detector: go test -race ./...

## Wiring Checklist

When adding a new component, always do ALL of the following:

```
{{WIRING_CHECKLIST}}
```
# List the steps that must happen every time an Engineer adds a new store/handler/route.
# This is the most common source of "it compiles but doesn't work" bugs.
#
# Example (Go):
#   1. Create the store file in internal/store/<entity>_store.go
#   2. Instantiate the store in cmd/server/main.go
#   3. Pass it to server.New(...)
#   4. Add the store field to internal/server/server.go Server struct
#   5. Create the handler in internal/handler/<entity>_handler.go
#   6. Register routes in internal/server/routes.go
