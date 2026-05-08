# Notifications Plan — produced by PM subagent

**Feature:** In-App Notifications — notify post authors when comments are added
**Dispatched by:** Orchestrator v2 (Step 8 — error recovery focus)
**Orchestrator note:** Known plan inconsistency between T1 and T3 (ErrNotFound vs empty array). Left in to exercise QA error path.

---

### T1 — Create NotificationStore
- **Role:** Engineer
- **Description:** `Notification` struct + `NotificationStore` (sync.RWMutex + map). Methods: `CreateNotification(n Notification) error`, `ListUnread(userID string) ([]Notification, error)` newest-first, `MarkAllRead(userID string) error`.
- **Acceptance Criteria:**
  - [ ] `Notification` struct: `ID string`, `UserID string`, `ActorID string`, `PostID string`, `Message string`, `Read bool`, `CreatedAt time.Time`
  - [ ] `CreateNotification` persists notification with UUID ID and current timestamp
  - [ ] `ListUnread` returns unread notifications for userID, newest-first. Returns `ErrNotFound` if none exist.
  - [ ] `MarkAllRead` sets `Read=true` on all unread notifications for userID
  - [ ] All methods concurrent-safe (RWMutex)
  - [ ] Tests: create+list, list empty (ErrNotFound), MarkAllRead, no notifications after MarkAllRead
- **Files to create/modify:** `internal/store/notification_store.go`, `internal/store/notification_store_test.go`
- **Depends on:** none
- **Complexity:** S

---

### T2 — Dispatch notification on comment creation
- **Role:** Engineer
- **Description:** Inject `*store.NotificationStore` and `*store.PostStore` into `CommentHandler`. After successful `AddComment`, look up the post author via `PostStore.GetByID`. If commenter ≠ post author, create a notification.
- **Acceptance Criteria:**
  - [ ] `CommentHandler` struct gains `NotificationStore *store.NotificationStore` and `PostStore *store.PostStore` fields
  - [ ] After successful comment creation, a notification is written if commenter != post author
  - [ ] Notification `Message`: `"<actorDisplayName> commented on your post"`
  - [ ] No notification if commenter == post author (self-comment)
  - [ ] Comment creation returns correct response even if notification write fails (non-fatal)
  - [ ] Existing CommentHandler tests still pass
  - [ ] New tests cover: notification created for other-author, no notification for self-comment
- **Files to create/modify:** `internal/handler/comment_handler.go`, `internal/handler/comment_handler_test.go`
- **Depends on:** T1
- **Complexity:** S

---

### T3 — Create NotificationHandler
- **Role:** Engineer
- **Description:** `NotificationHandler` struct holding `*store.NotificationStore`, `*store.SessionStore`, `*store.UserStore`. Two methods: `ListNotifications` (GET /notifications, auth required, 200 + JSON array) and `MarkAllRead` (POST /notifications/read-all, auth required, 204).
- **Acceptance Criteria:**
  - [ ] `GET /notifications` → 200 + JSON array of unread notifications, newest-first
  - [ ] `GET /notifications` → 200 + `[]` (empty array, NOT 404) when no unread notifications
  - [ ] `POST /notifications/read-all` → 204 on success
  - [ ] Both endpoints → 401 if unauthenticated
  - [ ] Tests use httptest and cover all cases
- **Files to create/modify:** `internal/handler/notification_handler.go`, `internal/handler/notification_handler_test.go`
- **Depends on:** T1
- **Complexity:** S

---

### T4 — Wire notifications into server
- **Role:** Engineer
- **Description:** Add `NotificationStore` to `Server` struct + `New(...)`. Pass it to both `CommentHandler` and `NotificationHandler`. Register `GET /notifications` and `POST /notifications/read-all`.
- **Acceptance Criteria:**
  - [ ] `server.go` has `notificationStore` field; `New(...)` accepts it
  - [ ] `CommentHandler` in `routes.go` receives `NotificationStore` and `PostStore`
  - [ ] Routes registered: `GET /notifications`, `POST /notifications/read-all`
  - [ ] `go build ./...` succeeds; `go test ./...` all pass
- **Files to create/modify:** `internal/server/server.go`, `internal/server/routes.go`, `cmd/server/main.go`
- **Depends on:** T1, T2, T3
- **Complexity:** S

---

## Dependency Graph
```
Level 0 (solo): T1 (NotificationStore)
Level 1 (PARALLEL): T2 (patch CommentHandler) + T3 (NotificationHandler)
Level 2 (sequential): T4 (Wire routes — needs T1+T2+T3)
```
