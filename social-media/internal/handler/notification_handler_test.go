package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cyfeed/internal/store"
)

// setupNotificationHandler creates fresh stores and a NotificationHandler for testing.
func setupNotificationHandler(t *testing.T) (*NotificationHandler, *store.NotificationStore, *store.SessionStore, *store.UserStore) {
	t.Helper()
	ns := store.NewNotificationStore()
	ss := store.NewSessionStore()
	us := store.NewUserStore()
	h := &NotificationHandler{
		NotificationStore: ns,
		SessionStore:      ss,
		UserStore:         us,
	}
	return h, ns, ss, us
}

// --- GET /notifications ---

func TestListNotifications_WithNotifications(t *testing.T) {
	h, ns, ss, us := setupNotificationHandler(t)
	u, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	// Create two notifications for the user
	if err := ns.CreateNotification(store.Notification{
		UserID:  u.ID,
		ActorID: "actor-1",
		PostID:  "post-1",
		Message: "Alice got a like",
	}); err != nil {
		t.Fatalf("failed to create notification: %v", err)
	}
	// Small delay so CreatedAt differs and ordering is deterministic
	time.Sleep(2 * time.Millisecond)
	if err := ns.CreateNotification(store.Notification{
		UserID:  u.ID,
		ActorID: "actor-2",
		PostID:  "post-2",
		Message: "Alice got a comment",
	}); err != nil {
		t.Fatalf("failed to create notification: %v", err)
	}

	r := httptest.NewRequest(http.MethodGet, "/notifications", nil)
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	w := httptest.NewRecorder()

	h.ListNotifications(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", w.Code, w.Body.String())
	}

	var resp []map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if len(resp) != 2 {
		t.Fatalf("expected 2 notifications, got %d", len(resp))
	}

	// Newest-first: second notification should be first in the list
	if resp[0]["Message"] != "Alice got a comment" && resp[0]["message"] != "Alice got a comment" {
		// Try to verify ordering via the Message field regardless of case
		msg0, _ := resp[0]["Message"].(string)
		msg0alt, _ := resp[0]["message"].(string)
		if msg0 != "Alice got a comment" && msg0alt != "Alice got a comment" {
			t.Errorf("expected newest notification first, got message: %v / %v", msg0, msg0alt)
		}
	}
}

func TestListNotifications_NoUnread_ReturnsEmptyArray(t *testing.T) {
	h, _, ss, us := setupNotificationHandler(t)
	_, sessID := createTestUser(t, us, ss, "Bob", "bob@example.com", "password123")

	r := httptest.NewRequest(http.MethodGet, "/notifications", nil)
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	w := httptest.NewRecorder()

	h.ListNotifications(w, r)

	// Must be 200, NOT 404
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", w.Code, w.Body.String())
	}

	var resp []interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if len(resp) != 0 {
		t.Errorf("expected empty array, got %d items", len(resp))
	}
}

func TestListNotifications_Unauthenticated(t *testing.T) {
	h, _, _, _ := setupNotificationHandler(t)

	r := httptest.NewRequest(http.MethodGet, "/notifications", nil)
	w := httptest.NewRecorder()

	h.ListNotifications(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestListNotifications_InvalidSession(t *testing.T) {
	h, _, _, _ := setupNotificationHandler(t)

	r := httptest.NewRequest(http.MethodGet, "/notifications", nil)
	r.AddCookie(&http.Cookie{Name: "session_id", Value: "bogus-session"})
	w := httptest.NewRecorder()

	h.ListNotifications(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

// --- POST /notifications/read-all ---

func TestMarkAllRead_Success(t *testing.T) {
	h, ns, ss, us := setupNotificationHandler(t)
	u, sessID := createTestUser(t, us, ss, "Carol", "carol@example.com", "password123")

	// Create an unread notification
	if err := ns.CreateNotification(store.Notification{
		UserID:  u.ID,
		ActorID: "actor-1",
		PostID:  "post-1",
		Message: "Carol got a like",
	}); err != nil {
		t.Fatalf("failed to create notification: %v", err)
	}

	r := httptest.NewRequest(http.MethodPost, "/notifications/read-all", nil)
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	w := httptest.NewRecorder()

	h.MarkAllRead(w, r)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d; body: %s", w.Code, w.Body.String())
	}

	// Verify notifications are now read (ListUnread should return ErrNotFound / empty)
	listReq := httptest.NewRequest(http.MethodGet, "/notifications", nil)
	listReq.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	listW := httptest.NewRecorder()

	h.ListNotifications(listW, listReq)

	if listW.Code != http.StatusOK {
		t.Fatalf("expected 200 after mark-all-read, got %d", listW.Code)
	}

	var resp []interface{}
	if err := json.NewDecoder(listW.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(resp) != 0 {
		t.Errorf("expected empty array after mark-all-read, got %d items", len(resp))
	}
}

func TestMarkAllRead_Unauthenticated(t *testing.T) {
	h, _, _, _ := setupNotificationHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/notifications/read-all", nil)
	w := httptest.NewRecorder()

	h.MarkAllRead(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestMarkAllRead_InvalidSession(t *testing.T) {
	h, _, _, _ := setupNotificationHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/notifications/read-all", nil)
	r.AddCookie(&http.Cookie{Name: "session_id", Value: "bogus-session"})
	w := httptest.NewRecorder()

	h.MarkAllRead(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}
