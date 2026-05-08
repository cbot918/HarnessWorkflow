package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"cyfeed/internal/store"
)

// PostHandler holds the stores needed for post operations.
type PostHandler struct {
	PostStore    *store.PostStore
	SessionStore *store.SessionStore
	UserStore    *store.UserStore
}

// postResponse builds the safe post payload.
func postResponse(p store.Post) map[string]interface{} {
	return map[string]interface{}{
		"id":          p.ID,
		"author_id":   p.AuthorID,
		"author_name": p.AuthorName,
		"body":        p.Body,
		"created_at":  p.CreatedAt,
	}
}

// resolveSession reads the session_id cookie and returns the authenticated user.
// Returns (user, true) on success, or writes a 401 and returns (_, false).
func (h *PostHandler) resolveSession(w http.ResponseWriter, r *http.Request) (store.User, bool) {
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

// SearchPosts handles GET /search.
// Query param: q — case-insensitive substring match against Body and AuthorName.
// If q is omitted, all posts are returned. No auth required.
func (h *PostHandler) SearchPosts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	all := h.PostStore.List()

	resp := make([]map[string]interface{}, 0, len(all))
	for _, p := range all {
		if q == "" ||
			strings.Contains(strings.ToLower(p.Body), strings.ToLower(q)) ||
			strings.Contains(strings.ToLower(p.AuthorName), strings.ToLower(q)) {
			resp = append(resp, postResponse(p))
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

// CreatePost handles POST /posts.
// Body: {"body":"..."}
// Returns 201 + post JSON. Requires valid session_id cookie.
func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	u, ok := h.resolveSession(w, r)
	if !ok {
		return
	}

	var body struct {
		Body string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if body.Body == "" {
		writeError(w, http.StatusBadRequest, "body is required")
		return
	}
	if len(body.Body) > 280 {
		writeError(w, http.StatusBadRequest, "body exceeds 280 characters")
		return
	}

	post, err := h.PostStore.Create(u.ID, u.DisplayName, body.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, postResponse(post))
}

// ListPosts handles GET /posts.
// Returns 200 + JSON array of all posts. No auth required.
func (h *PostHandler) ListPosts(w http.ResponseWriter, r *http.Request) {
	posts := h.PostStore.List()

	resp := make([]map[string]interface{}, 0, len(posts))
	for _, p := range posts {
		resp = append(resp, postResponse(p))
	}

	writeJSON(w, http.StatusOK, resp)
}

// GetPost handles GET /posts/{id}.
// Returns 200 + post JSON or 404. No auth required.
func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	post, ok := h.PostStore.GetByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, "post not found")
		return
	}

	writeJSON(w, http.StatusOK, postResponse(post))
}

// DeletePost handles DELETE /posts/{id}.
// Returns 204 on success. Requires valid session_id cookie.
// Returns 403 if the requester is not the post author, 404 if not found.
func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	u, ok := h.resolveSession(w, r)
	if !ok {
		return
	}

	id := chi.URLParam(r, "id")

	err := h.PostStore.Delete(id, u.ID)
	if err != nil {
		if errors.Is(err, store.ErrForbidden) {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "post not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not delete post")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
