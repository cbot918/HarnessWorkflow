package store

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Comment represents a user comment on a post.
type Comment struct {
	ID        string
	PostID    string
	UserID    string
	Body      string
	CreatedAt time.Time
}

// CommentStore holds comments in memory.
type CommentStore struct {
	mu   sync.RWMutex
	byID map[string]Comment
}

// NewCommentStore returns an initialized, empty CommentStore.
func NewCommentStore() *CommentStore {
	return &CommentStore{
		byID: make(map[string]Comment),
	}
}

// Add stores a new comment. It generates a UUID for the ID and sets CreatedAt.
// Returns an error if Body exceeds 280 characters.
func (s *CommentStore) Add(comment Comment) (Comment, error) {
	if len(comment.Body) > 280 {
		return Comment{}, errors.New("body exceeds 280 characters")
	}

	comment.ID = uuid.NewString()
	comment.CreatedAt = time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()

	s.byID[comment.ID] = comment
	return comment, nil
}

// ListByPost returns all comments for the given postID, sorted newest-first.
func (s *CommentStore) ListByPost(postID string) []Comment {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []Comment
	for _, c := range s.byID {
		if c.PostID == postID {
			result = append(result, c)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})

	return result
}

// Delete removes the comment with the given commentID.
// Returns ErrNotFound if the comment does not exist.
// Returns ErrForbidden if userID does not match the comment's UserID.
func (s *CommentStore) Delete(commentID, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	c, ok := s.byID[commentID]
	if !ok {
		return ErrNotFound
	}
	if c.UserID != userID {
		return ErrForbidden
	}

	delete(s.byID, commentID)
	return nil
}
