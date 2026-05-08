package store

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ErrForbidden is returned when a user attempts an action they are not permitted to perform.
var ErrForbidden = errors.New("forbidden")

// Post represents a social media post authored by a user.
type Post struct {
	ID         string
	AuthorID   string
	AuthorName string
	Body       string
	CreatedAt  time.Time
}

// PostStore holds posts in memory.
type PostStore struct {
	mu   sync.RWMutex
	byID map[string]Post
}

// NewPostStore returns an initialized, empty PostStore.
func NewPostStore() *PostStore {
	return &PostStore{
		byID: make(map[string]Post),
	}
}

// Create stores a new post with the given author and body.
// Returns an error if body exceeds 280 characters.
func (s *PostStore) Create(authorID, authorName, body string) (Post, error) {
	if len(body) > 280 {
		return Post{}, errors.New("body exceeds 280 characters")
	}

	p := Post{
		ID:         uuid.NewString(),
		AuthorID:   authorID,
		AuthorName: authorName,
		Body:       body,
		CreatedAt:  time.Now(),
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.byID[p.ID] = p
	return p, nil
}

// GetByID returns the post with the given ID.
// The bool is false if no such post exists.
func (s *PostStore) GetByID(id string) (Post, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.byID[id]
	return p, ok
}

// List returns all posts sorted newest-first by CreatedAt.
func (s *PostStore) List() []Post {
	s.mu.RLock()
	defer s.mu.RUnlock()

	posts := make([]Post, 0, len(s.byID))
	for _, p := range s.byID {
		posts = append(posts, p)
	}

	sort.Slice(posts, func(i, j int) bool {
		return posts[i].CreatedAt.After(posts[j].CreatedAt)
	})

	return posts
}

// Delete removes the post with the given ID.
// Returns ErrNotFound if the post does not exist.
// Returns ErrForbidden if requesterID does not match the post's AuthorID.
func (s *PostStore) Delete(id, requesterID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.byID[id]
	if !ok {
		return ErrNotFound
	}
	if p.AuthorID != requesterID {
		return ErrForbidden
	}

	delete(s.byID, id)
	return nil
}
