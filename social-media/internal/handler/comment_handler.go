package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"cyfeed/internal/store"
)

// CommentHandler holds the stores needed for comment operations.
type CommentHandler struct {
	CommentStore      *store.CommentStore
	SessionStore      *store.SessionStore
	UserStore         *store.UserStore
	NotificationStore *store.NotificationStore
	PostStore         *store.PostStore
}

// resolveSession reads the session_id cookie and returns the authenticated user.
// Returns (user, true) on success, or writes a 401 and returns (_, false).
func (h *CommentHandler) resolveSession(w http.ResponseWriter, r *http.Request) (store.User, bool) {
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

// commentResponse builds the safe comment payload.
func commentResponse(c store.Comment) map[string]interface{} {
	return map[string]interface{}{
		"id":         c.ID,
		"post_id":    c.PostID,
		"user_id":    c.UserID,
		"body":       c.Body,
		"created_at": c.CreatedAt,
	}
}

// AddComment handles POST /posts/{postID}/comments.
// Body: {"body":"..."}
// Returns 201 + comment JSON. Requires valid session_id cookie.
// Returns 400 if body is empty or exceeds 280 characters, 401 if no session.
func (h *CommentHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	u, ok := h.resolveSession(w, r)
	if !ok {
		return
	}

	postID := chi.URLParam(r, "postID")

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

	comment, err := h.CommentStore.Add(store.Comment{
		PostID: postID,
		UserID: u.ID,
		Body:   body.Body,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Dispatch a notification to the post author if the commenter is a different user.
	if h.PostStore != nil && h.NotificationStore != nil {
		if post, ok := h.PostStore.GetByID(postID); ok && post.AuthorID != u.ID {
			_ = h.NotificationStore.CreateNotification(store.Notification{
				UserID:  post.AuthorID,
				ActorID: u.ID,
				PostID:  postID,
				Message: u.DisplayName + " commented on your post",
			})
		}
	}

	writeJSON(w, http.StatusCreated, commentResponse(comment))
}

// ListComments handles GET /posts/{postID}/comments.
// Returns 200 + JSON array of all comments for the given post. No auth required.
func (h *CommentHandler) ListComments(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "postID")

	comments := h.CommentStore.ListByPost(postID)

	resp := make([]map[string]interface{}, 0, len(comments))
	for _, c := range comments {
		resp = append(resp, commentResponse(c))
	}

	writeJSON(w, http.StatusOK, resp)
}

// DeleteComment handles DELETE /posts/{postID}/comments/{commentID}.
// Returns 204 on success. Requires valid session_id cookie.
// Returns 401 if no session, 403 if ErrForbidden, 404 if ErrNotFound.
func (h *CommentHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	u, ok := h.resolveSession(w, r)
	if !ok {
		return
	}

	commentID := chi.URLParam(r, "commentID")

	err := h.CommentStore.Delete(commentID, u.ID)
	if err != nil {
		if errors.Is(err, store.ErrForbidden) {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "comment not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not delete comment")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
