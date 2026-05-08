package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"cyfeed/internal/store"
)

// setupCommentHandler creates fresh stores and a CommentHandler for testing.
func setupCommentHandler(t *testing.T) (*CommentHandler, *store.CommentStore, *store.SessionStore, *store.UserStore) {
	t.Helper()
	cs := store.NewCommentStore()
	ss := store.NewSessionStore()
	us := store.NewUserStore()
	ns := store.NewNotificationStore()
	ps := store.NewPostStore()
	h := &CommentHandler{
		CommentStore:      cs,
		SessionStore:      ss,
		UserStore:         us,
		NotificationStore: ns,
		PostStore:         ps,
	}
	return h, cs, ss, us
}

// setupCommentHandlerFull returns all stores including NotificationStore and PostStore.
func setupCommentHandlerFull(t *testing.T) (*CommentHandler, *store.CommentStore, *store.SessionStore, *store.UserStore, *store.NotificationStore, *store.PostStore) {
	t.Helper()
	cs := store.NewCommentStore()
	ss := store.NewSessionStore()
	us := store.NewUserStore()
	ns := store.NewNotificationStore()
	ps := store.NewPostStore()
	h := &CommentHandler{
		CommentStore:      cs,
		SessionStore:      ss,
		UserStore:         us,
		NotificationStore: ns,
		PostStore:         ps,
	}
	return h, cs, ss, us, ns, ps
}

// withChiPostID injects postID into chi route context.
func withChiPostID(r *http.Request, postID string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("postID", postID)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

// withChiPostAndCommentID injects postID and commentID into chi route context.
func withChiPostAndCommentID(r *http.Request, postID, commentID string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("postID", postID)
	rctx.URLParams.Add("commentID", commentID)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

// --- AddComment ---

func TestAddComment_NoSession(t *testing.T) {
	h, _, _, _ := setupCommentHandler(t)

	body := `{"body":"Hello"}`
	r := httptest.NewRequest(http.MethodPost, "/posts/p1/comments", bytes.NewBufferString(body))
	r = withChiPostID(r, "p1")
	w := httptest.NewRecorder()

	h.AddComment(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestAddComment_InvalidSession(t *testing.T) {
	h, _, _, _ := setupCommentHandler(t)

	body := `{"body":"Hello"}`
	r := httptest.NewRequest(http.MethodPost, "/posts/p1/comments", bytes.NewBufferString(body))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: "bad-session"})
	r = withChiPostID(r, "p1")
	w := httptest.NewRecorder()

	h.AddComment(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestAddComment_EmptyBody(t *testing.T) {
	h, _, ss, us := setupCommentHandler(t)
	_, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	payload := `{"body":""}`
	r := httptest.NewRequest(http.MethodPost, "/posts/p1/comments", bytes.NewBufferString(payload))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	r = withChiPostID(r, "p1")
	w := httptest.NewRecorder()

	h.AddComment(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestAddComment_BodyTooLong(t *testing.T) {
	h, _, ss, us := setupCommentHandler(t)
	_, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	longBody := strings.Repeat("a", 281)
	payload, _ := json.Marshal(map[string]string{"body": longBody})

	r := httptest.NewRequest(http.MethodPost, "/posts/p1/comments", bytes.NewBuffer(payload))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	r = withChiPostID(r, "p1")
	w := httptest.NewRecorder()

	h.AddComment(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestAddComment_Success(t *testing.T) {
	h, _, ss, us := setupCommentHandler(t)
	u, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")
	_ = u

	payload := `{"body":"Great post!"}`
	r := httptest.NewRequest(http.MethodPost, "/posts/p1/comments", bytes.NewBufferString(payload))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	r = withChiPostID(r, "p1")
	w := httptest.NewRecorder()

	h.AddComment(w, r)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d; body: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if resp["id"] == nil || resp["id"] == "" {
		t.Error("expected id in response")
	}
	if resp["body"] != "Great post!" {
		t.Errorf("expected body 'Great post!', got %v", resp["body"])
	}
	if resp["post_id"] != "p1" {
		t.Errorf("expected post_id 'p1', got %v", resp["post_id"])
	}
	if resp["user_id"] != u.ID {
		t.Errorf("expected user_id %s, got %v", u.ID, resp["user_id"])
	}
}

// --- ListComments ---

func TestListComments_NoAuthRequired(t *testing.T) {
	h, _, _, _ := setupCommentHandler(t)

	// No cookie — should still return 200
	r := httptest.NewRequest(http.MethodGet, "/posts/p1/comments", nil)
	r = withChiPostID(r, "p1")
	w := httptest.NewRecorder()

	h.ListComments(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 without auth, got %d", w.Code)
	}
}

func TestListComments_EmptyArray(t *testing.T) {
	h, _, _, _ := setupCommentHandler(t)

	r := httptest.NewRequest(http.MethodGet, "/posts/p1/comments", nil)
	r = withChiPostID(r, "p1")
	w := httptest.NewRecorder()

	h.ListComments(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp []interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if resp == nil {
		t.Error("expected [] not null")
	}
	if len(resp) != 0 {
		t.Errorf("expected 0 comments, got %d", len(resp))
	}
}

func TestListComments_WithComments(t *testing.T) {
	h, cs, ss, us := setupCommentHandler(t)
	u, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	cs.Add(store.Comment{PostID: "p1", UserID: u.ID, Body: "First comment"})
	cs.Add(store.Comment{PostID: "p1", UserID: u.ID, Body: "Second comment"})
	// Add a comment for a different post to ensure filtering works
	cs.Add(store.Comment{PostID: "p2", UserID: u.ID, Body: "Other post comment"})

	r := httptest.NewRequest(http.MethodGet, "/posts/p1/comments", nil)
	r = withChiPostID(r, "p1")
	w := httptest.NewRecorder()

	h.ListComments(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp []interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(resp) != 2 {
		t.Errorf("expected 2 comments for p1, got %d", len(resp))
	}
}

// --- DeleteComment ---

func TestDeleteComment_NoSession(t *testing.T) {
	h, cs, ss, us := setupCommentHandler(t)
	u, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	comment, _ := cs.Add(store.Comment{PostID: "p1", UserID: u.ID, Body: "Delete me"})

	r := httptest.NewRequest(http.MethodDelete, "/posts/p1/comments/"+comment.ID, nil)
	r = withChiPostAndCommentID(r, "p1", comment.ID)
	w := httptest.NewRecorder()

	h.DeleteComment(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestDeleteComment_Forbidden(t *testing.T) {
	h, cs, ss, us := setupCommentHandler(t)
	// Alice creates the comment
	alice, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")
	comment, _ := cs.Add(store.Comment{PostID: "p1", UserID: alice.ID, Body: "Alice's comment"})

	// Bob tries to delete it
	_, bobSessID := createTestUser(t, us, ss, "Bob", "bob@example.com", "password456")

	r := httptest.NewRequest(http.MethodDelete, "/posts/p1/comments/"+comment.ID, nil)
	r.AddCookie(&http.Cookie{Name: "session_id", Value: bobSessID})
	r = withChiPostAndCommentID(r, "p1", comment.ID)
	w := httptest.NewRecorder()

	h.DeleteComment(w, r)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestDeleteComment_NotFound(t *testing.T) {
	h, _, ss, us := setupCommentHandler(t)
	_, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	r := httptest.NewRequest(http.MethodDelete, "/posts/p1/comments/nonexistent", nil)
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	r = withChiPostAndCommentID(r, "p1", "nonexistent")
	w := httptest.NewRecorder()

	h.DeleteComment(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestDeleteComment_Success(t *testing.T) {
	h, cs, ss, us := setupCommentHandler(t)
	u, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	comment, _ := cs.Add(store.Comment{PostID: "p1", UserID: u.ID, Body: "Delete me"})

	r := httptest.NewRequest(http.MethodDelete, "/posts/p1/comments/"+comment.ID, nil)
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	r = withChiPostAndCommentID(r, "p1", comment.ID)
	w := httptest.NewRecorder()

	h.DeleteComment(w, r)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d; body: %s", w.Code, w.Body.String())
	}
}

// --- Notification dispatch ---

// TestAddComment_NotifiesPostAuthor verifies that a notification is created for
// the post author when someone else comments.
func TestAddComment_NotifiesPostAuthor(t *testing.T) {
	h, _, ss, us, ns, ps := setupCommentHandlerFull(t)

	// Alice is the post author.
	alice, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")
	post, _ := ps.Create(alice.ID, alice.DisplayName, "Alice's post")

	// Bob comments on Alice's post.
	bob, bobSessID := createTestUser(t, us, ss, "Bob", "bob@example.com", "password456")

	payload := `{"body":"Nice post!"}`
	r := httptest.NewRequest(http.MethodPost, "/posts/"+post.ID+"/comments", bytes.NewBufferString(payload))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: bobSessID})
	r = withChiPostID(r, post.ID)
	w := httptest.NewRecorder()

	h.AddComment(w, r)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d; body: %s", w.Code, w.Body.String())
	}

	// Alice should have one unread notification.
	notifs, err := ns.ListUnread(alice.ID)
	if err != nil {
		t.Fatalf("expected a notification for Alice, got error: %v", err)
	}
	if len(notifs) != 1 {
		t.Fatalf("expected 1 notification, got %d", len(notifs))
	}
	wantMsg := bob.DisplayName + " commented on your post"
	if notifs[0].Message != wantMsg {
		t.Errorf("expected message %q, got %q", wantMsg, notifs[0].Message)
	}
	if notifs[0].UserID != alice.ID {
		t.Errorf("expected notification UserID %s, got %s", alice.ID, notifs[0].UserID)
	}
	if notifs[0].ActorID != bob.ID {
		t.Errorf("expected notification ActorID %s, got %s", bob.ID, notifs[0].ActorID)
	}
}

// TestAddComment_NoNotificationForSelfComment verifies that no notification is
// created when the commenter is the same user as the post author.
func TestAddComment_NoNotificationForSelfComment(t *testing.T) {
	h, _, ss, us, ns, ps := setupCommentHandlerFull(t)

	// Alice authors the post and also comments on it.
	alice, aliceSessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")
	post, _ := ps.Create(alice.ID, alice.DisplayName, "Alice's post")

	payload := `{"body":"I love my own post!"}`
	r := httptest.NewRequest(http.MethodPost, "/posts/"+post.ID+"/comments", bytes.NewBufferString(payload))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: aliceSessID})
	r = withChiPostID(r, post.ID)
	w := httptest.NewRecorder()

	h.AddComment(w, r)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d; body: %s", w.Code, w.Body.String())
	}

	// No notification should have been created for Alice.
	_, err := ns.ListUnread(alice.ID)
	if err == nil {
		t.Error("expected no notification for self-comment, but one was found")
	}
}
