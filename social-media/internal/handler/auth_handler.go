package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"cyfeed/internal/store"
)

// AuthHandler holds the stores needed for auth operations.
type AuthHandler struct {
	UserStore    *store.UserStore
	SessionStore *store.SessionStore
}

// writeJSON encodes v as JSON and writes it with the given status code.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeError writes a JSON error response.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// userResponse builds the safe user payload (no password hash).
func userResponse(u store.User) map[string]string {
	return map[string]string{
		"id":           u.ID,
		"display_name": u.DisplayName,
		"email":        u.Email,
	}
}

// setSessionCookie attaches an HttpOnly session_id cookie to the response.
func setSessionCookie(w http.ResponseWriter, sessionID string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		HttpOnly: true,
		Path:     "/",
	})
}

// expireSessionCookie sends a cookie that instructs the browser to delete it.
func expireSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		HttpOnly: true,
		Path:     "/",
		MaxAge:   -1,
	})
}

// Register handles POST /auth/register.
// Body: {"display_name","email","password"}
// Returns 201 + {"id","display_name","email"} and sets session_id cookie.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DisplayName string `json:"display_name"`
		Email       string `json:"email"`
		Password    string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if body.Email == "" {
		writeError(w, http.StatusBadRequest, "email is required")
		return
	}
	if body.Password == "" {
		writeError(w, http.StatusBadRequest, "password is required")
		return
	}

	u, err := h.UserStore.Create(body.DisplayName, body.Email, body.Password)
	if err != nil {
		if errors.Is(err, store.ErrDuplicateEmail) {
			writeError(w, http.StatusConflict, "email already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not create user")
		return
	}

	session, err := h.SessionStore.Create(u.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}

	setSessionCookie(w, session.ID)
	writeJSON(w, http.StatusCreated, userResponse(u))
}

// Login handles POST /auth/login.
// Body: {"email","password"}
// Returns 200 + {"id","display_name","email"} and sets session_id cookie.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	u, err := h.UserStore.GetByEmail(body.Email)
	if err != nil {
		// Don't distinguish between unknown email and wrong password
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	if !h.UserStore.CheckPassword(u, body.Password) {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	session, err := h.SessionStore.Create(u.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}

	setSessionCookie(w, session.ID)
	writeJSON(w, http.StatusOK, userResponse(u))
}

// Logout handles POST /auth/logout.
// Reads session_id cookie, deletes session, expires cookie.
// Returns 200 + {"message":"logged out"}.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing session_id cookie")
		return
	}

	// Delete the session (ignore not-found; just best-effort)
	h.SessionStore.Delete(cookie.Value) //nolint:errcheck

	expireSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}
