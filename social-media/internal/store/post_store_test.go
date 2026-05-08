package store

import (
	"strings"
	"testing"
	"time"
)

func TestPostStore_CreateSuccess(t *testing.T) {
	ps := NewPostStore()
	post, err := ps.Create("author-1", "Alice", "Hello world")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if post.ID == "" {
		t.Error("expected non-empty ID")
	}
	if post.AuthorID != "author-1" {
		t.Errorf("expected AuthorID %q, got %q", "author-1", post.AuthorID)
	}
	if post.AuthorName != "Alice" {
		t.Errorf("expected AuthorName %q, got %q", "Alice", post.AuthorName)
	}
	if post.Body != "Hello world" {
		t.Errorf("expected Body %q, got %q", "Hello world", post.Body)
	}
	if post.CreatedAt.IsZero() {
		t.Error("expected non-zero CreatedAt")
	}
}

func TestPostStore_CreateBodyTooLong(t *testing.T) {
	ps := NewPostStore()
	longBody := strings.Repeat("x", 281)
	_, err := ps.Create("author-1", "Alice", longBody)
	if err == nil {
		t.Fatal("expected error for body > 280 chars, got nil")
	}
}

func TestPostStore_CreateBodyExactly280(t *testing.T) {
	ps := NewPostStore()
	body := strings.Repeat("x", 280)
	_, err := ps.Create("author-1", "Alice", body)
	if err != nil {
		t.Fatalf("expected no error for body of exactly 280 chars, got %v", err)
	}
}

func TestPostStore_GetByIDFound(t *testing.T) {
	ps := NewPostStore()
	created, _ := ps.Create("author-1", "Alice", "Test post")
	got, ok := ps.GetByID(created.ID)
	if !ok {
		t.Fatal("expected ok=true, got false")
	}
	if got.ID != created.ID {
		t.Errorf("expected ID %q, got %q", created.ID, got.ID)
	}
}

func TestPostStore_GetByIDNotFound(t *testing.T) {
	ps := NewPostStore()
	_, ok := ps.GetByID("nonexistent-id")
	if ok {
		t.Error("expected ok=false for nonexistent ID, got true")
	}
}

func TestPostStore_ListOrdering(t *testing.T) {
	ps := NewPostStore()
	first, _ := ps.Create("author-1", "Alice", "First post")
	// Sleep briefly to ensure different CreatedAt timestamps
	time.Sleep(2 * time.Millisecond)
	second, _ := ps.Create("author-2", "Bob", "Second post")

	posts := ps.List()
	if len(posts) != 2 {
		t.Fatalf("expected 2 posts, got %d", len(posts))
	}
	// Newest first: second post should be at index 0
	if posts[0].ID != second.ID {
		t.Errorf("expected newest post first, got %q at index 0", posts[0].ID)
	}
	if posts[1].ID != first.ID {
		t.Errorf("expected oldest post second, got %q at index 1", posts[1].ID)
	}
}

func TestPostStore_DeleteSuccess(t *testing.T) {
	ps := NewPostStore()
	post, _ := ps.Create("author-1", "Alice", "To be deleted")
	err := ps.Delete(post.ID, "author-1")
	if err != nil {
		t.Fatalf("expected no error on delete, got %v", err)
	}
	_, ok := ps.GetByID(post.ID)
	if ok {
		t.Error("expected post to be gone after delete")
	}
}

func TestPostStore_DeleteWrongAuthor(t *testing.T) {
	ps := NewPostStore()
	post, _ := ps.Create("author-1", "Alice", "My post")
	err := ps.Delete(post.ID, "author-2")
	if err != ErrForbidden {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
}

func TestPostStore_DeleteNotFound(t *testing.T) {
	ps := NewPostStore()
	err := ps.Delete("nonexistent-id", "author-1")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
