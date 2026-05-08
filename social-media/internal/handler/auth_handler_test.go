package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"cyfeed/internal/store"
)

func newAuthHandler() *AuthHandler {
	return &AuthHandler{
		UserStore:    store.NewUserStore(),
		SessionStore: store.NewSessionStore(),
	}
}

// ---- helpers ----

func doRequest(t *testing.T, handler http.HandlerFunc, method, path string, body interface{}, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	handler(w, req)
	return w
}

func getSessionCookie(t *testing.T, rr *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rr.Result().Cookies() {
		if c.Name == "session_id" {
			return c
		}
	}
	return nil
}

// ---- Register ----

func TestRegister_Success(t *testing.T) {
	h := newAuthHandler()
	rr := doRequest(t, h.Register, http.MethodPost, "/auth/register", map[string]string{
		"display_name": "Alice",
		"email":        "alice@example.com",
		"password":     "secret123",
	})

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rr.Code)
	}

	var resp map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if resp["id"] == "" {
		t.Error("expected non-empty id")
	}
	if resp["display_name"] != "Alice" {
		t.Errorf("expected display_name=Alice, got %q", resp["display_name"])
	}
	if resp["email"] != "alice@example.com" {
		t.Errorf("expected email=alice@example.com, got %q", resp["email"])
	}
	if _, hasHash := resp["password_hash"]; hasHash {
		t.Error("password_hash must not appear in response")
	}

	cookie := getSessionCookie(t, rr)
	if cookie == nil {
		t.Fatal("expected session_id cookie to be set")
	}
	if !cookie.HttpOnly {
		t.Error("session_id cookie must be HttpOnly")
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	h := newAuthHandler()
	body := map[string]string{
		"display_name": "Alice",
		"email":        "alice@example.com",
		"password":     "secret123",
	}
	doRequest(t, h.Register, http.MethodPost, "/auth/register", body)
	rr := doRequest(t, h.Register, http.MethodPost, "/auth/register", body)

	if rr.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rr.Code)
	}
}

func TestRegister_MissingEmail(t *testing.T) {
	h := newAuthHandler()
	rr := doRequest(t, h.Register, http.MethodPost, "/auth/register", map[string]string{
		"display_name": "Alice",
		"password":     "secret123",
	})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestRegister_MissingPassword(t *testing.T) {
	h := newAuthHandler()
	rr := doRequest(t, h.Register, http.MethodPost, "/auth/register", map[string]string{
		"display_name": "Alice",
		"email":        "alice@example.com",
	})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

// ---- Login ----

func TestLogin_Success(t *testing.T) {
	h := newAuthHandler()

	// pre-register
	doRequest(t, h.Register, http.MethodPost, "/auth/register", map[string]string{
		"display_name": "Bob",
		"email":        "bob@example.com",
		"password":     "pass456",
	})

	rr := doRequest(t, h.Login, http.MethodPost, "/auth/login", map[string]string{
		"email":    "bob@example.com",
		"password": "pass456",
	})

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["id"] == "" {
		t.Error("expected non-empty id")
	}
	if _, hasHash := resp["password_hash"]; hasHash {
		t.Error("password_hash must not appear in response")
	}

	cookie := getSessionCookie(t, rr)
	if cookie == nil {
		t.Fatal("expected session_id cookie to be set")
	}
	if !cookie.HttpOnly {
		t.Error("session_id cookie must be HttpOnly")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	h := newAuthHandler()
	doRequest(t, h.Register, http.MethodPost, "/auth/register", map[string]string{
		"display_name": "Bob",
		"email":        "bob@example.com",
		"password":     "pass456",
	})

	rr := doRequest(t, h.Login, http.MethodPost, "/auth/login", map[string]string{
		"email":    "bob@example.com",
		"password": "wrongpassword",
	})

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
}

func TestLogin_UnknownEmail(t *testing.T) {
	h := newAuthHandler()
	rr := doRequest(t, h.Login, http.MethodPost, "/auth/login", map[string]string{
		"email":    "nobody@example.com",
		"password": "whatever",
	})

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
}

// ---- Logout ----

func TestLogout_Success(t *testing.T) {
	h := newAuthHandler()

	// register to get a session cookie
	rr := doRequest(t, h.Register, http.MethodPost, "/auth/register", map[string]string{
		"display_name": "Carol",
		"email":        "carol@example.com",
		"password":     "pw789",
	})
	cookie := getSessionCookie(t, rr)
	if cookie == nil {
		t.Fatal("setup: expected session cookie after register")
	}

	sessionID := cookie.Value

	rr2 := doRequest(t, h.Logout, http.MethodPost, "/auth/logout", nil, cookie)
	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr2.Code)
	}

	var resp map[string]string
	if err := json.NewDecoder(rr2.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["message"] != "logged out" {
		t.Errorf("expected message=logged out, got %q", resp["message"])
	}

	// cookie should be expired
	logoutCookie := getSessionCookie(t, rr2)
	if logoutCookie == nil {
		t.Fatal("expected session_id cookie in logout response")
	}
	if logoutCookie.MaxAge != -1 {
		t.Errorf("expected MaxAge=-1 to expire cookie, got %d", logoutCookie.MaxAge)
	}

	// session should be deleted from store
	_, err := h.SessionStore.Get(sessionID)
	if err == nil {
		t.Error("expected session to be deleted from store after logout")
	}
}

func TestLogout_MissingCookie(t *testing.T) {
	h := newAuthHandler()
	rr := doRequest(t, h.Logout, http.MethodPost, "/auth/logout", nil)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}
