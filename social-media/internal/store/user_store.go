package store

import (
	"errors"
	"sync"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// ErrNotFound is returned when a requested resource does not exist.
var ErrNotFound = errors.New("not found")

// ErrDuplicateEmail is returned when a user with the given email already exists.
var ErrDuplicateEmail = errors.New("email already exists")

// User represents a registered user in the system.
type User struct {
	ID           string
	DisplayName  string
	Email        string
	PasswordHash string
}

// UserStore holds registered users in memory.
type UserStore struct {
	mu       sync.RWMutex
	byID     map[string]User
	byEmail  map[string]string // email -> ID
}

// NewUserStore returns an initialized, empty UserStore.
func NewUserStore() *UserStore {
	return &UserStore{
		byID:    make(map[string]User),
		byEmail: make(map[string]string),
	}
}

// Create hashes the password with bcrypt (cost 12) and stores the user.
// Returns ErrDuplicateEmail if the email is already registered.
func (s *UserStore) Create(displayName, email, password string) (User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return User{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.byEmail[email]; exists {
		return User{}, ErrDuplicateEmail
	}

	u := User{
		ID:           uuid.NewString(),
		DisplayName:  displayName,
		Email:        email,
		PasswordHash: string(hash),
	}
	s.byID[u.ID] = u
	s.byEmail[email] = u.ID
	return u, nil
}

// GetByEmail returns the user with the given email, or ErrNotFound.
func (s *UserStore) GetByEmail(email string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	id, ok := s.byEmail[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return s.byID[id], nil
}

// GetByID returns the user with the given ID, or ErrNotFound.
func (s *UserStore) GetByID(id string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.byID[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

// CheckPassword returns true if the plaintext password matches the stored hash.
func (s *UserStore) CheckPassword(user User, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	return err == nil
}
