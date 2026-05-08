package store

import (
	"errors"
	"sync"
)

// Profile represents a user's public profile information.
type Profile struct {
	UserID  string
	Bio     string
	Website string
}

// ProfileStore holds profiles in memory, keyed by UserID.
type ProfileStore struct {
	mu      sync.RWMutex
	byUser  map[string]Profile
}

// NewProfileStore returns an initialized, empty ProfileStore.
func NewProfileStore() *ProfileStore {
	return &ProfileStore{
		byUser: make(map[string]Profile),
	}
}

// GetByUserID returns the Profile for the given userID.
// Returns a zero-value Profile{} if no profile exists for that user.
func (s *ProfileStore) GetByUserID(userID string) Profile {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.byUser[userID]
}

// Upsert stores or updates the profile for the given userID.
// Returns an error if bio exceeds 200 characters or website exceeds 100 characters.
func (s *ProfileStore) Upsert(userID, bio, website string) (Profile, error) {
	if len(bio) > 200 {
		return Profile{}, errors.New("bio exceeds 200 characters")
	}
	if len(website) > 100 {
		return Profile{}, errors.New("website exceeds 100 characters")
	}

	p := Profile{
		UserID:  userID,
		Bio:     bio,
		Website: website,
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.byUser[userID] = p
	return p, nil
}
