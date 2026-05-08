package store

import (
	"strings"
	"testing"
	"time"
)

func TestCommentStore_Add_Success(t *testing.T) {
	s := NewCommentStore()
	c := Comment{
		PostID: "post-1",
		UserID: "user-1",
		Body:   "Hello, world!",
	}

	got, err := s.Add(c)
	if err != nil {
		t.Fatalf("Add() unexpected error: %v", err)
	}
	if got.ID == "" {
		t.Error("Add() expected non-empty ID")
	}
	if got.PostID != c.PostID {
		t.Errorf("Add() PostID = %q, want %q", got.PostID, c.PostID)
	}
	if got.UserID != c.UserID {
		t.Errorf("Add() UserID = %q, want %q", got.UserID, c.UserID)
	}
	if got.Body != c.Body {
		t.Errorf("Add() Body = %q, want %q", got.Body, c.Body)
	}
	if got.CreatedAt.IsZero() {
		t.Error("Add() expected non-zero CreatedAt")
	}
}

func TestCommentStore_Add_BodyTooLong(t *testing.T) {
	s := NewCommentStore()
	c := Comment{
		PostID: "post-1",
		UserID: "user-1",
		Body:   strings.Repeat("x", 281),
	}

	_, err := s.Add(c)
	if err == nil {
		t.Fatal("Add() expected error for body > 280 chars, got nil")
	}
}

func TestCommentStore_Add_BodyExactly280(t *testing.T) {
	s := NewCommentStore()
	c := Comment{
		PostID: "post-1",
		UserID: "user-1",
		Body:   strings.Repeat("x", 280),
	}

	_, err := s.Add(c)
	if err != nil {
		t.Fatalf("Add() unexpected error for body of exactly 280 chars: %v", err)
	}
}

func TestCommentStore_ListByPost_NewestFirst(t *testing.T) {
	s := NewCommentStore()

	c1, err := s.Add(Comment{PostID: "post-1", UserID: "user-1", Body: "first"})
	if err != nil {
		t.Fatalf("Add() error: %v", err)
	}
	// Ensure second comment has a later timestamp by sleeping a tiny bit.
	// Instead, we directly manipulate the store for determinism.
	// Actually just add two and verify ordering by CreatedAt.
	time.Sleep(2 * time.Millisecond)
	c2, err := s.Add(Comment{PostID: "post-1", UserID: "user-2", Body: "second"})
	if err != nil {
		t.Fatalf("Add() error: %v", err)
	}

	// Add a comment for a different post — should not appear.
	_, err = s.Add(Comment{PostID: "post-2", UserID: "user-1", Body: "other post"})
	if err != nil {
		t.Fatalf("Add() error: %v", err)
	}

	comments := s.ListByPost("post-1")
	if len(comments) != 2 {
		t.Fatalf("ListByPost() returned %d comments, want 2", len(comments))
	}
	// Newest first: c2 should be at index 0.
	if comments[0].ID != c2.ID {
		t.Errorf("ListByPost()[0].ID = %q, want %q (newest)", comments[0].ID, c2.ID)
	}
	if comments[1].ID != c1.ID {
		t.Errorf("ListByPost()[1].ID = %q, want %q (oldest)", comments[1].ID, c1.ID)
	}
}

func TestCommentStore_ListByPost_Empty(t *testing.T) {
	s := NewCommentStore()
	comments := s.ListByPost("nonexistent-post")
	if len(comments) != 0 {
		t.Errorf("ListByPost() returned %d comments, want 0", len(comments))
	}
}

func TestCommentStore_Delete_Success(t *testing.T) {
	s := NewCommentStore()
	c, err := s.Add(Comment{PostID: "post-1", UserID: "user-1", Body: "hello"})
	if err != nil {
		t.Fatalf("Add() error: %v", err)
	}

	err = s.Delete(c.ID, "user-1")
	if err != nil {
		t.Fatalf("Delete() unexpected error: %v", err)
	}

	comments := s.ListByPost("post-1")
	if len(comments) != 0 {
		t.Errorf("ListByPost() after Delete returned %d comments, want 0", len(comments))
	}
}

func TestCommentStore_Delete_NotFound(t *testing.T) {
	s := NewCommentStore()

	err := s.Delete("nonexistent-id", "user-1")
	if err != ErrNotFound {
		t.Errorf("Delete() error = %v, want ErrNotFound", err)
	}
}

func TestCommentStore_Delete_WrongUser(t *testing.T) {
	s := NewCommentStore()
	c, err := s.Add(Comment{PostID: "post-1", UserID: "user-1", Body: "hello"})
	if err != nil {
		t.Fatalf("Add() error: %v", err)
	}

	err = s.Delete(c.ID, "user-2")
	if err != ErrForbidden {
		t.Errorf("Delete() error = %v, want ErrForbidden", err)
	}
}
