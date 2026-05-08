package store

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// Session represents an active user session.
type Session struct {
	ID        string
	UserID    string
	CreatedAt time.Time
}

// SessionStore holds active sessions in memory.
type SessionStore struct {
	mu      sync.RWMutex
	byID    map[string]Session
}

// NewSessionStore returns an initialized, empty SessionStore.
func NewSessionStore() *SessionStore {
	return &SessionStore{
		byID: make(map[string]Session),
	}
}

// Create generates a new session for the given userID and stores it.
func (s *SessionStore) Create(userID string) (Session, error) {
	session := Session{
		ID:        uuid.NewString(),
		UserID:    userID,
		CreatedAt: time.Now(),
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.byID[session.ID] = session
	return session, nil
}

// Get returns the session with the given ID, or ErrNotFound.
func (s *SessionStore) Get(sessionID string) (Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, ok := s.byID[sessionID]
	if !ok {
		return Session{}, ErrNotFound
	}
	return session, nil
}

// Delete removes the session with the given ID. Returns ErrNotFound if it does not exist.
func (s *SessionStore) Delete(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.byID[sessionID]; !ok {
		return ErrNotFound
	}
	delete(s.byID, sessionID)
	return nil
}
