package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"cyfeed/internal/store"
)

// setupPostHandler creates fresh stores and a PostHandler for testing.
func setupPostHandler(t *testing.T) (*PostHandler, *store.PostStore, *store.SessionStore, *store.UserStore) {
	t.Helper()
	ps := store.NewPostStore()
	ss := store.NewSessionStore()
	us := store.NewUserStore()
	h := &PostHandler{
		PostStore:    ps,
		SessionStore: ss,
		UserStore:    us,
	}
	return h, ps, ss, us
}

// createTestUser creates a user and session, returning the user and session ID.
func createTestUser(t *testing.T, us *store.UserStore, ss *store.SessionStore, displayName, email, password string) (store.User, string) {
	t.Helper()
	u, err := us.Create(displayName, email, password)
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	sess, err := ss.Create(u.ID)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}
	return u, sess.ID
}

func withChiID(r *http.Request, id string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

// --- POST /posts ---

func TestCreatePost_Success(t *testing.T) {
	h, _, ss, us := setupPostHandler(t)
	u, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")
	_ = u

	body := `{"body":"Hello world"}`
	r := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewBufferString(body))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	w := httptest.NewRecorder()

	h.CreatePost(w, r)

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
	if resp["body"] != "Hello world" {
		t.Errorf("expected body 'Hello world', got %v", resp["body"])
	}
	if resp["author_name"] != "Alice" {
		t.Errorf("expected author_name 'Alice', got %v", resp["author_name"])
	}
	// Must not expose PasswordHash or any credential fields
	if resp["password_hash"] != nil {
		t.Error("response must not include password_hash")
	}
}

func TestCreatePost_MissingSessionCookie(t *testing.T) {
	h, _, _, _ := setupPostHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewBufferString(`{"body":"hi"}`))
	w := httptest.NewRecorder()

	h.CreatePost(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestCreatePost_InvalidSession(t *testing.T) {
	h, _, _, _ := setupPostHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewBufferString(`{"body":"hi"}`))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: "nonexistent-session"})
	w := httptest.NewRecorder()

	h.CreatePost(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestCreatePost_MissingBody(t *testing.T) {
	h, _, ss, us := setupPostHandler(t)
	_, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	r := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewBufferString(`{}`))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	w := httptest.NewRecorder()

	h.CreatePost(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCreatePost_EmptyBody(t *testing.T) {
	h, _, ss, us := setupPostHandler(t)
	_, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	r := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewBufferString(`{"body":""}`))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	w := httptest.NewRecorder()

	h.CreatePost(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCreatePost_BodyTooLong(t *testing.T) {
	h, _, ss, us := setupPostHandler(t)
	_, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	longBody := make([]byte, 281)
	for i := range longBody {
		longBody[i] = 'a'
	}
	payload, _ := json.Marshal(map[string]string{"body": string(longBody)})

	r := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewBuffer(payload))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	w := httptest.NewRecorder()

	h.CreatePost(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// --- GET /posts ---

func TestListPosts_Empty(t *testing.T) {
	h, _, _, _ := setupPostHandler(t)

	r := httptest.NewRequest(http.MethodGet, "/posts", nil)
	w := httptest.NewRecorder()

	h.ListPosts(w, r)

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
		t.Errorf("expected 0 posts, got %d", len(resp))
	}
}

func TestListPosts_WithPosts(t *testing.T) {
	h, ps, ss, us := setupPostHandler(t)
	u, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	ps.Create(u.ID, u.DisplayName, "First post")
	ps.Create(u.ID, u.DisplayName, "Second post")

	r := httptest.NewRequest(http.MethodGet, "/posts", nil)
	w := httptest.NewRecorder()

	h.ListPosts(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp []interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(resp) != 2 {
		t.Errorf("expected 2 posts, got %d", len(resp))
	}
}

func TestListPosts_NoAuthRequired(t *testing.T) {
	h, _, _, _ := setupPostHandler(t)

	// No cookie — should still return 200
	r := httptest.NewRequest(http.MethodGet, "/posts", nil)
	w := httptest.NewRecorder()

	h.ListPosts(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 without auth, got %d", w.Code)
	}
}

// --- GET /posts/{id} ---

func TestGetPost_Found(t *testing.T) {
	h, ps, ss, us := setupPostHandler(t)
	u, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	post, _ := ps.Create(u.ID, u.DisplayName, "Test post")

	r := httptest.NewRequest(http.MethodGet, "/posts/"+post.ID, nil)
	r = withChiID(r, post.ID)
	w := httptest.NewRecorder()

	h.GetPost(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if resp["id"] != post.ID {
		t.Errorf("expected id %s, got %v", post.ID, resp["id"])
	}
}

func TestGetPost_NotFound(t *testing.T) {
	h, _, _, _ := setupPostHandler(t)

	r := httptest.NewRequest(http.MethodGet, "/posts/nonexistent", nil)
	r = withChiID(r, "nonexistent")
	w := httptest.NewRecorder()

	h.GetPost(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestGetPost_NoAuthRequired(t *testing.T) {
	h, ps, ss, us := setupPostHandler(t)
	u, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")
	post, _ := ps.Create(u.ID, u.DisplayName, "Test post")

	// No cookie — should still return 200
	r := httptest.NewRequest(http.MethodGet, "/posts/"+post.ID, nil)
	r = withChiID(r, post.ID)
	w := httptest.NewRecorder()

	h.GetPost(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 without auth, got %d", w.Code)
	}
}

// --- DELETE /posts/{id} ---

func TestDeletePost_Success(t *testing.T) {
	h, ps, ss, us := setupPostHandler(t)
	u, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	post, _ := ps.Create(u.ID, u.DisplayName, "Delete me")

	r := httptest.NewRequest(http.MethodDelete, "/posts/"+post.ID, nil)
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	r = withChiID(r, post.ID)
	w := httptest.NewRecorder()

	h.DeletePost(w, r)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestDeletePost_MissingSession(t *testing.T) {
	h, ps, ss, us := setupPostHandler(t)
	u, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")
	post, _ := ps.Create(u.ID, u.DisplayName, "Delete me")

	r := httptest.NewRequest(http.MethodDelete, "/posts/"+post.ID, nil)
	r = withChiID(r, post.ID)
	w := httptest.NewRecorder()

	h.DeletePost(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestDeletePost_Forbidden(t *testing.T) {
	h, ps, ss, us := setupPostHandler(t)
	// Alice creates the post
	alice, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")
	post, _ := ps.Create(alice.ID, alice.DisplayName, "Alice's post")

	// Bob tries to delete it
	_, bobSessID := createTestUser(t, us, ss, "Bob", "bob@example.com", "password456")

	r := httptest.NewRequest(http.MethodDelete, "/posts/"+post.ID, nil)
	r.AddCookie(&http.Cookie{Name: "session_id", Value: bobSessID})
	r = withChiID(r, post.ID)
	w := httptest.NewRecorder()

	h.DeletePost(w, r)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestDeletePost_NotFound(t *testing.T) {
	h, _, ss, us := setupPostHandler(t)
	_, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	r := httptest.NewRequest(http.MethodDelete, "/posts/nonexistent", nil)
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	r = withChiID(r, "nonexistent")
	w := httptest.NewRecorder()

	h.DeletePost(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// --- GET /search ---

func TestSearchPosts_MatchBody(t *testing.T) {
	h, ps, ss, us := setupPostHandler(t)
	u, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	ps.Create(u.ID, u.DisplayName, "Hello world")
	ps.Create(u.ID, u.DisplayName, "Goodbye world")

	r := httptest.NewRequest(http.MethodGet, "/search?q=hello", nil)
	w := httptest.NewRecorder()

	h.SearchPosts(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", w.Code, w.Body.String())
	}

	var resp []map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(resp) != 1 {
		t.Fatalf("expected 1 match, got %d", len(resp))
	}
	if resp[0]["body"] != "Hello world" {
		t.Errorf("expected 'Hello world', got %v", resp[0]["body"])
	}
}

func TestSearchPosts_CaseInsensitive(t *testing.T) {
	h, ps, ss, us := setupPostHandler(t)
	u, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	ps.Create(u.ID, u.DisplayName, "Hello world")
	ps.Create(u.ID, u.DisplayName, "Goodbye world")

	r := httptest.NewRequest(http.MethodGet, "/search?q=HELLO", nil)
	w := httptest.NewRecorder()

	h.SearchPosts(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", w.Code, w.Body.String())
	}

	var resp []map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(resp) != 1 {
		t.Fatalf("expected 1 match for HELLO (case-insensitive), got %d", len(resp))
	}
}

func TestSearchPosts_NoQuery_ReturnsAll(t *testing.T) {
	h, ps, ss, us := setupPostHandler(t)
	u, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	ps.Create(u.ID, u.DisplayName, "First post")
	ps.Create(u.ID, u.DisplayName, "Second post")

	r := httptest.NewRequest(http.MethodGet, "/search", nil)
	w := httptest.NewRecorder()

	h.SearchPosts(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp []map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(resp) != 2 {
		t.Errorf("expected 2 posts with no q, got %d", len(resp))
	}
}

func TestSearchPosts_NoMatch_ReturnsEmptySlice(t *testing.T) {
	h, ps, ss, us := setupPostHandler(t)
	u, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	ps.Create(u.ID, u.DisplayName, "Hello world")

	r := httptest.NewRequest(http.MethodGet, "/search?q=nomatch", nil)
	w := httptest.NewRecorder()

	h.SearchPosts(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp []map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if resp == nil {
		t.Error("expected [] not null")
	}
	if len(resp) != 0 {
		t.Errorf("expected 0 matches, got %d", len(resp))
	}
}

func TestSearchPosts_MatchAuthorName(t *testing.T) {
	h, ps, ss, us := setupPostHandler(t)
	alice, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")
	bob, _ := createTestUser(t, us, ss, "Bob", "bob@example.com", "password456")

	ps.Create(alice.ID, alice.DisplayName, "Post by Alice")
	ps.Create(bob.ID, bob.DisplayName, "Post by Bob")

	r := httptest.NewRequest(http.MethodGet, "/search?q=alice", nil)
	w := httptest.NewRecorder()

	h.SearchPosts(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp []map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(resp) != 1 {
		t.Fatalf("expected 1 match for author 'alice', got %d", len(resp))
	}
	if resp[0]["author_name"] != "Alice" {
		t.Errorf("expected author_name 'Alice', got %v", resp[0]["author_name"])
	}
}

func TestSearchPosts_ResponseShape(t *testing.T) {
	h, ps, ss, us := setupPostHandler(t)
	u, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	ps.Create(u.ID, u.DisplayName, "Hello world")

	r := httptest.NewRequest(http.MethodGet, "/search?q=hello", nil)
	w := httptest.NewRecorder()

	h.SearchPosts(w, r)

	var resp []map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp) == 0 {
		t.Fatal("expected at least one result")
	}
	post := resp[0]
	for _, key := range []string{"id", "author_id", "author_name", "body", "created_at"} {
		if _, ok := post[key]; !ok {
			t.Errorf("response missing field %q", key)
		}
	}
}

func TestSearchPosts_NoAuthRequired(t *testing.T) {
	h, _, _, _ := setupPostHandler(t)

	// No cookie — should still return 200
	r := httptest.NewRequest(http.MethodGet, "/search", nil)
	w := httptest.NewRecorder()

	h.SearchPosts(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 without auth, got %d", w.Code)
	}
}
