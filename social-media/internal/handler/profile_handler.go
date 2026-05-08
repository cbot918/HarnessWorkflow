package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"cyfeed/internal/store"
)

// ProfileHandler holds the stores needed for profile operations.
type ProfileHandler struct {
	ProfileStore *store.ProfileStore
	SessionStore *store.SessionStore
	UserStore    *store.UserStore
}

// profileResponse builds the JSON-safe profile payload.
func profileResponse(p store.Profile) map[string]interface{} {
	return map[string]interface{}{
		"user_id": p.UserID,
		"bio":     p.Bio,
		"website": p.Website,
	}
}

// resolveSession reads the session_id cookie and returns the authenticated user.
// Returns (user, true) on success, or writes a 401 and returns (_, false).
func (h *ProfileHandler) resolveSession(w http.ResponseWriter, r *http.Request) (store.User, bool) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return store.User{}, false
	}

	sess, err := h.SessionStore.Get(cookie.Value)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid or expired session")
		return store.User{}, false
	}

	u, err := h.UserStore.GetByID(sess.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "user not found")
		return store.User{}, false
	}

	return u, true
}

// GetProfile handles GET /users/{userID}/profile.
// Public — no auth required. Returns 200 + profile JSON.
// Returns a zero-value profile (with the requested userID) if none is stored.
func (h *ProfileHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")

	profile := h.ProfileStore.GetByUserID(userID)
	// Ensure the userID is populated even for a zero-value profile.
	if profile.UserID == "" {
		profile.UserID = userID
	}

	writeJSON(w, http.StatusOK, profileResponse(profile))
}

// UpdateProfile handles PUT /users/{userID}/profile.
// Requires a valid session. The authenticated user must match the userID param.
// Body: {"bio":"...","website":"..."}
// Returns 200 + updated profile, 400 on malformed JSON, 401 on missing/invalid
// session, 403 on ownership mismatch, 422 on validation error.
func (h *ProfileHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	user, ok := h.resolveSession(w, r)
	if !ok {
		return
	}

	userID := chi.URLParam(r, "userID")
	if user.ID != userID {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	var body struct {
		Bio     string `json:"bio"`
		Website string `json:"website"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	profile, err := h.ProfileStore.Upsert(userID, body.Bio, body.Website)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, profileResponse(profile))
}
