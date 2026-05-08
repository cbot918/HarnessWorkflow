# CLAUDE.md — CyFeed Social Media App

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Backend
go build ./...          # compile all packages
go test ./...           # run all tests
go run ./cmd/server     # run server on :8090

# Frontend (from frontend/)
npm install
npm run dev             # dev server (Vite 5, requires Node 20.18+)
npm run build           # production build to frontend/dist/
```

## Architecture

**Backend** — Go + Chi router. Pattern: `cmd/server/main.go` starts the server; `internal/server/` wires routes; `internal/handler/` holds HTTP handlers; `internal/store/` holds in-memory stores (mutex-guarded maps).

**Frontend** — Vue 3 + Vite 5 (NOT Vite 6 — Node 20.18 constraint). Lives in `frontend/`.

**Request flow:** HTTP request → Chi router (`server/routes.go`) → handler function (`handler/*.go`) → store (`store/*.go`)

## Patterns

- Stores: `sync.RWMutex` + `map[string]T`. Each store is a struct with methods; no global state.
- Handlers: plain functions `func(w http.ResponseWriter, r *http.Request)`. JSON in/out. No framework magic.
- Tests: TDD — write the test file first, then implement. Run `go test ./...` before marking a task done.
- Port: backend on `:8090` (8080 is occupied by CurlPro).
