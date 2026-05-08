# Auth Plan — produced by PM subagent

**Feature:** User Authentication — Registration and Login (email/password)
**Dispatched by:** Orchestrator (Step 2 learning session)

---

## Task Breakdown: User Authentication — Registration and Login

### T1 — User store with bcrypt password hashing
- **Role:** Engineer
- **Description:** Create the user store that holds registered users in memory. Each user has an ID (UUID), display name, email, and bcrypt-hashed password. Implement methods: `Create(displayName, email, password string) (User, error)` (hashes password before storing), `GetByEmail(email string) (User, error)`, and `GetByID(id string) (User, error)`. Duplicate email must return an error.
- **Acceptance Criteria:**
  - [ ] `User` struct has fields: `ID string`, `DisplayName string`, `Email string`, `PasswordHash string`
  - [ ] `Create` stores bcrypt hash, not plaintext password
  - [ ] `Create` returns error if email already exists
  - [ ] `GetByEmail` returns correct user or error if not found
  - [ ] `GetByID` returns correct user or error if not found
  - [ ] All methods are safe for concurrent use (RWMutex guarded)
  - [ ] Unit tests cover: successful create, duplicate email, get by email hit/miss, get by ID hit/miss
- **Files to create/modify:** `internal/store/user_store.go`, `internal/store/user_store_test.go`
- **Depends on:** none
- **Complexity:** M

---

### T2 — Session store
- **Role:** Engineer
- **Description:** Create the session store that holds active sessions in memory. Each session has a session ID (UUID), user ID, and creation timestamp. Implement methods: `Create(userID string) (Session, error)`, `Get(sessionID string) (Session, error)`, and `Delete(sessionID string) error`.
- **Acceptance Criteria:**
  - [ ] `Session` struct has fields: `ID string`, `UserID string`, `CreatedAt time.Time`
  - [ ] `Create` generates a new UUID as the session ID
  - [ ] `Get` returns error if session ID does not exist
  - [ ] `Delete` removes the session; subsequent `Get` returns error
  - [ ] All methods are safe for concurrent use (RWMutex guarded)
  - [ ] Unit tests cover: create then get, get miss, delete then get miss
- **Files to create/modify:** `internal/store/session_store.go`, `internal/store/session_store_test.go`
- **Depends on:** none
- **Complexity:** S

---

### T3 — Auth handlers (register, login, logout)
- **Role:** Engineer
- **Description:** Implement three HTTP handlers using the user store (T1) and session store (T2). `POST /auth/register` accepts `{display_name, email, password}`, creates the user, creates a session, and sets a `session_id` cookie. `POST /auth/login` accepts `{email, password}`, verifies bcrypt password, creates a session, and sets the cookie. `POST /auth/logout` reads the `session_id` cookie, deletes the session, and clears the cookie. All responses are JSON.
- **Acceptance Criteria:**
  - [ ] `POST /auth/register` with valid body returns 201 and sets `session_id` cookie
  - [ ] `POST /auth/register` with duplicate email returns 409
  - [ ] `POST /auth/register` with missing fields returns 400
  - [ ] `POST /auth/login` with correct credentials returns 200 and sets `session_id` cookie
  - [ ] `POST /auth/login` with wrong password returns 401
  - [ ] `POST /auth/login` with unknown email returns 401
  - [ ] `POST /auth/logout` with valid cookie returns 200 and clears cookie; session is deleted from store
  - [ ] `POST /auth/logout` with missing cookie returns 400
  - [ ] Passwords are never included in any JSON response
  - [ ] Unit tests use `httptest.NewRecorder` and cover all cases above
- **Files to create/modify:** `internal/handler/auth_handler.go`, `internal/handler/auth_handler_test.go`
- **Depends on:** T1, T2
- **Complexity:** L

---

### T4 — Session middleware for protected routes
- **Role:** Engineer
- **Description:** Implement a Chi-compatible middleware function `RequireAuth` that reads the `session_id` cookie, validates it against the session store, and stores the user ID in the request context. If the cookie is missing or session is invalid, respond 401 and abort the chain.
- **Acceptance Criteria:**
  - [ ] Missing cookie yields 401 JSON response and does not call next handler
  - [ ] Invalid (unknown) session ID yields 401 JSON response and does not call next handler
  - [ ] Valid session stores user ID in `context.WithValue` under an exported key
  - [ ] Next handler can retrieve user ID from context using the exported key
  - [ ] Unit tests cover: missing cookie, invalid session, valid session (next handler called with correct context value)
- **Files to create/modify:** `internal/handler/middleware.go`, `internal/handler/middleware_test.go`
- **Depends on:** T2
- **Complexity:** S

---

### T5 — Wire auth routes into Chi router
- **Role:** Engineer
- **Description:** Register the three auth routes and apply `RequireAuth` middleware. Instantiate `UserStore` and `SessionStore` in the server setup and inject them into handlers and middleware.
- **Acceptance Criteria:**
  - [ ] `POST /auth/register` is reachable and returns 201 for valid input
  - [ ] `POST /auth/login` is reachable and returns 200 for valid credentials
  - [ ] `POST /auth/logout` is reachable and returns 200 for a valid session cookie
  - [ ] Protected route groups use `RequireAuth`; unauthed requests return 401
  - [ ] Server starts without errors on `:8090`
- **Files to create/modify:** `internal/server/routes.go`, `cmd/server/main.go`
- **Depends on:** T3, T4
- **Complexity:** S

---

### T6 — Frontend auth composable
- **Role:** Engineer
- **Description:** Create a Vue composable `useAuth` (or Pinia store) that exposes `register`, `login`, and `logout` methods calling the backend. Store reactive `currentUser` (id, displayName, email) and `isAuthenticated`.
- **Acceptance Criteria:**
  - [ ] `register` posts to `/auth/register` and populates `currentUser` on success
  - [ ] `login` posts to `/auth/login` and populates `currentUser` on success
  - [ ] `logout` posts to `/auth/logout` and clears `currentUser`
  - [ ] `isAuthenticated` computed returns true iff `currentUser` is non-null
  - [ ] All requests include `credentials: 'include'`
  - [ ] Errors surface as a reactive `error` string
- **Files to create/modify:** `frontend/src/composables/useAuth.js`, `frontend/src/api/auth.js`
- **Depends on:** none (parallel-safe with backend tasks)
- **Complexity:** M

---

### T7 — Frontend register, login, logout UI
- **Role:** Engineer
- **Description:** Build `RegisterView.vue`, `LoginView.vue`, `LogoutButton.vue`. Add Vue Router with navigation guards so unauthenticated users are redirected to `/login`.
- **Acceptance Criteria:**
  - [ ] Register form submits display name, email, password; redirects to `/` on success; shows error on failure
  - [ ] Login form submits email and password; redirects to `/` on success; shows error on failure
  - [ ] `LogoutButton` calls logout and redirects to `/login`
  - [ ] Navigation guard redirects unauthenticated users to `/login`
  - [ ] Routes `/register` and `/login` are accessible without authentication
- **Files to create/modify:** `frontend/src/views/RegisterView.vue`, `frontend/src/views/LoginView.vue`, `frontend/src/components/LogoutButton.vue`, `frontend/src/router/index.js`
- **Depends on:** T6
- **Complexity:** L

---

## Dependency Graph

```
T1 (User store) ──┐
                  ├──► T3 (Auth handlers) ──┐
T2 (Session store)┤                         ├──► T5 (Wire routes)
                  └──► T4 (Middleware) ─────┘

T6 (Frontend auth) ──► T7 (Frontend UI)

Parallel groups:
  Level 0 (no deps): T1, T2, T6
  Level 1 (needs level 0): T3, T4
  Level 2 (needs level 1): T5, T7
```
