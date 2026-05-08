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

// setupProfileHandler creates fresh stores and a ProfileHandler for testing.
func setupProfileHandler(t *testing.T) (*ProfileHandler, *store.ProfileStore, *store.SessionStore, *store.UserStore) {
	t.Helper()
	ps := store.NewProfileStore()
	ss := store.NewSessionStore()
	us := store.NewUserStore()
	h := &ProfileHandler{
		ProfileStore: ps,
		SessionStore: ss,
		UserStore:    us,
	}
	return h, ps, ss, us
}

// withChiUserID sets the "userID" Chi URL parameter on the request context.
func withChiUserID(r *http.Request, userID string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("userID", userID)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

// --- GET /users/{userID}/profile ---

func TestGetProfile_NoProfileStored(t *testing.T) {
	h, _, _, _ := setupProfileHandler(t)

	r := httptest.NewRequest(http.MethodGet, "/users/unknown-user/profile", nil)
	r = withChiUserID(r, "unknown-user")
	w := httptest.NewRecorder()

	h.GetProfile(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	// Zero-value profile should still have user_id field
	if resp["user_id"] == nil {
		t.Error("expected user_id in response")
	}
}

func TestGetProfile_WithStoredProfile(t *testing.T) {
	h, ps, ss, us := setupProfileHandler(t)
	u, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")
	ps.Upsert(u.ID, "My bio", "https://alice.example.com")

	r := httptest.NewRequest(http.MethodGet, "/users/"+u.ID+"/profile", nil)
	r = withChiUserID(r, u.ID)
	w := httptest.NewRecorder()

	h.GetProfile(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if resp["bio"] != "My bio" {
		t.Errorf("expected bio 'My bio', got %v", resp["bio"])
	}
	if resp["website"] != "https://alice.example.com" {
		t.Errorf("expected website 'https://alice.example.com', got %v", resp["website"])
	}
}

func TestGetProfile_NoAuthRequired(t *testing.T) {
	h, _, _, _ := setupProfileHandler(t)

	// No cookie — should still return 200
	r := httptest.NewRequest(http.MethodGet, "/users/any-user/profile", nil)
	r = withChiUserID(r, "any-user")
	w := httptest.NewRecorder()

	h.GetProfile(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 without auth, got %d", w.Code)
	}
}

// --- PUT /users/{userID}/profile ---

func TestUpdateProfile_Success(t *testing.T) {
	h, _, ss, us := setupProfileHandler(t)
	u, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	body := `{"bio":"Updated bio","website":"https://new.example.com"}`
	r := httptest.NewRequest(http.MethodPut, "/users/"+u.ID+"/profile", bytes.NewBufferString(body))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	r = withChiUserID(r, u.ID)
	w := httptest.NewRecorder()

	h.UpdateProfile(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if resp["bio"] != "Updated bio" {
		t.Errorf("expected bio 'Updated bio', got %v", resp["bio"])
	}
	if resp["website"] != "https://new.example.com" {
		t.Errorf("expected website 'https://new.example.com', got %v", resp["website"])
	}
}

func TestUpdateProfile_NoSession(t *testing.T) {
	h, _, _, us := setupProfileHandler(t)
	u, err := us.Create("Alice", "alice@example.com", "password123")
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	body := `{"bio":"bio","website":""}`
	r := httptest.NewRequest(http.MethodPut, "/users/"+u.ID+"/profile", bytes.NewBufferString(body))
	r = withChiUserID(r, u.ID)
	w := httptest.NewRecorder()

	h.UpdateProfile(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestUpdateProfile_InvalidSession(t *testing.T) {
	h, _, _, us := setupProfileHandler(t)
	u, err := us.Create("Alice", "alice@example.com", "password123")
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	body := `{"bio":"bio","website":""}`
	r := httptest.NewRequest(http.MethodPut, "/users/"+u.ID+"/profile", bytes.NewBufferString(body))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: "bogus-session-id"})
	r = withChiUserID(r, u.ID)
	w := httptest.NewRecorder()

	h.UpdateProfile(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestUpdateProfile_Forbidden(t *testing.T) {
	h, _, ss, us := setupProfileHandler(t)
	alice, _ := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")
	_, bobSessID := createTestUser(t, us, ss, "Bob", "bob@example.com", "password456")

	body := `{"bio":"Bob trying to edit Alice","website":""}`
	r := httptest.NewRequest(http.MethodPut, "/users/"+alice.ID+"/profile", bytes.NewBufferString(body))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: bobSessID})
	r = withChiUserID(r, alice.ID)
	w := httptest.NewRecorder()

	h.UpdateProfile(w, r)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestUpdateProfile_BioTooLong(t *testing.T) {
	h, _, ss, us := setupProfileHandler(t)
	u, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	longBio := strings.Repeat("a", 201)
	payload, _ := json.Marshal(map[string]string{"bio": longBio, "website": ""})

	r := httptest.NewRequest(http.MethodPut, "/users/"+u.ID+"/profile", bytes.NewBuffer(payload))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	r = withChiUserID(r, u.ID)
	w := httptest.NewRecorder()

	h.UpdateProfile(w, r)

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestUpdateProfile_WebsiteTooLong(t *testing.T) {
	h, _, ss, us := setupProfileHandler(t)
	u, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	longWebsite := strings.Repeat("x", 101)
	payload, _ := json.Marshal(map[string]string{"bio": "", "website": longWebsite})

	r := httptest.NewRequest(http.MethodPut, "/users/"+u.ID+"/profile", bytes.NewBuffer(payload))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	r = withChiUserID(r, u.ID)
	w := httptest.NewRecorder()

	h.UpdateProfile(w, r)

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestUpdateProfile_MalformedJSON(t *testing.T) {
	h, _, ss, us := setupProfileHandler(t)
	u, sessID := createTestUser(t, us, ss, "Alice", "alice@example.com", "password123")

	r := httptest.NewRequest(http.MethodPut, "/users/"+u.ID+"/profile", bytes.NewBufferString(`{not valid json`))
	r.AddCookie(&http.Cookie{Name: "session_id", Value: sessID})
	r = withChiUserID(r, u.ID)
	w := httptest.NewRecorder()

	h.UpdateProfile(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d; body: %s", w.Code, w.Body.String())
	}
}
