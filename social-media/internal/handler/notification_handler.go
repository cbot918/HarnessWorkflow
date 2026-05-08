package handler

import (
	"errors"
	"net/http"

	"cyfeed/internal/store"
)

// NotificationHandler holds the stores needed for notification operations.
type NotificationHandler struct {
	NotificationStore *store.NotificationStore
	SessionStore      *store.SessionStore
	UserStore         *store.UserStore
}

// resolveSession reads the session_id cookie and returns the authenticated user.
// Returns (user, true) on success, or writes a 401 and returns (_, false).
func (h *NotificationHandler) resolveSession(w http.ResponseWriter, r *http.Request) (store.User, bool) {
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

// ListNotifications handles GET /notifications.
// Auth required. Returns 200 + JSON array of unread notifications (newest-first).
// Returns 200 + empty array if no unread notifications exist.
func (h *NotificationHandler) ListNotifications(w http.ResponseWriter, r *http.Request) {
	user, ok := h.resolveSession(w, r)
	if !ok {
		return
	}

	notifications, err := h.NotificationStore.ListUnread(user.ID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeJSON(w, http.StatusOK, []store.Notification{})
			return
		}
		writeError(w, http.StatusInternalServerError, "could not list notifications")
		return
	}

	writeJSON(w, http.StatusOK, notifications)
}

// MarkAllRead handles POST /notifications/read-all.
// Auth required. Marks all unread notifications for the user as read.
// Returns 204 on success.
func (h *NotificationHandler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	user, ok := h.resolveSession(w, r)
	if !ok {
		return
	}

	if err := h.NotificationStore.MarkAllRead(user.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not mark notifications as read")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
