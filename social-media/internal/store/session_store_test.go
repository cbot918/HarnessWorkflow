package store

import (
	"errors"
	"testing"
)

func TestSessionStore_CreateThenGet(t *testing.T) {
	s := NewSessionStore()
	userID := "user-abc"

	session, err := s.Create(userID)
	if err != nil {
		t.Fatalf("Create returned unexpected error: %v", err)
	}
	if session.ID == "" {
		t.Fatal("expected non-empty session ID")
	}
	if session.UserID != userID {
		t.Fatalf("expected UserID %q, got %q", userID, session.UserID)
	}
	if session.CreatedAt.IsZero() {
		t.Fatal("expected non-zero CreatedAt")
	}

	got, err := s.Get(session.ID)
	if err != nil {
		t.Fatalf("Get returned unexpected error: %v", err)
	}
	if got.ID != session.ID {
		t.Fatalf("expected ID %q, got %q", session.ID, got.ID)
	}
	if got.UserID != session.UserID {
		t.Fatalf("expected UserID %q, got %q", session.UserID, got.UserID)
	}
	if !got.CreatedAt.Equal(session.CreatedAt) {
		t.Fatalf("expected CreatedAt %v, got %v", session.CreatedAt, got.CreatedAt)
	}
}

func TestSessionStore_GetMiss(t *testing.T) {
	s := NewSessionStore()

	_, err := s.Get("nonexistent-session-id")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestSessionStore_DeleteThenGetMiss(t *testing.T) {
	s := NewSessionStore()

	session, err := s.Create("user-xyz")
	if err != nil {
		t.Fatalf("Create returned unexpected error: %v", err)
	}

	err = s.Delete(session.ID)
	if err != nil {
		t.Fatalf("Delete returned unexpected error: %v", err)
	}

	_, err = s.Get(session.ID)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestSessionStore_DeleteMiss(t *testing.T) {
	s := NewSessionStore()

	err := s.Delete("nonexistent-session-id")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound when deleting nonexistent session, got %v", err)
	}
}

func TestSessionStore_CreateMultiple(t *testing.T) {
	s := NewSessionStore()

	s1, err := s.Create("user-1")
	if err != nil {
		t.Fatalf("Create s1 error: %v", err)
	}
	s2, err := s.Create("user-2")
	if err != nil {
		t.Fatalf("Create s2 error: %v", err)
	}

	if s1.ID == s2.ID {
		t.Fatal("expected unique session IDs for different sessions")
	}

	got1, err := s.Get(s1.ID)
	if err != nil || got1.UserID != "user-1" {
		t.Fatalf("unexpected result for s1: session=%v err=%v", got1, err)
	}
	got2, err := s.Get(s2.ID)
	if err != nil || got2.UserID != "user-2" {
		t.Fatalf("unexpected result for s2: session=%v err=%v", got2, err)
	}
}
