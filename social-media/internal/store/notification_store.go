package store

import (
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Notification represents a notification sent to a user about an action.
type Notification struct {
	ID        string
	UserID    string
	ActorID   string
	PostID    string
	Message   string
	Read      bool
	CreatedAt time.Time
}

// NotificationStore holds notifications in memory.
type NotificationStore struct {
	mu   sync.RWMutex
	byID map[string]Notification
}

// NewNotificationStore returns an initialized, empty NotificationStore.
func NewNotificationStore() *NotificationStore {
	return &NotificationStore{
		byID: make(map[string]Notification),
	}
}

// CreateNotification stores a new notification. It generates a UUID for the ID
// and sets CreatedAt to the current time.
func (s *NotificationStore) CreateNotification(n Notification) error {
	n.ID = uuid.NewString()
	n.CreatedAt = time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()

	s.byID[n.ID] = n
	return nil
}

// ListUnread returns all unread notifications for the given userID, sorted
// newest-first. Returns ErrNotFound if no unread notifications exist.
func (s *NotificationStore) ListUnread(userID string) ([]Notification, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []Notification
	for _, n := range s.byID {
		if n.UserID == userID && !n.Read {
			result = append(result, n)
		}
	}

	if len(result) == 0 {
		return nil, ErrNotFound
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})

	return result, nil
}

// MarkAllRead sets Read=true on all unread notifications for the given userID.
func (s *NotificationStore) MarkAllRead(userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for id, n := range s.byID {
		if n.UserID == userID && !n.Read {
			n.Read = true
			s.byID[id] = n
		}
	}

	return nil
}
