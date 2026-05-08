package store_test

import (
	"errors"
	"testing"

	"cyfeed/internal/store"
)

func TestCreate_Success(t *testing.T) {
	s := store.NewUserStore()
	user, err := s.Create("Alice", "alice@example.com", "secret123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.ID == "" {
		t.Error("expected non-empty ID")
	}
	if user.DisplayName != "Alice" {
		t.Errorf("expected DisplayName Alice, got %s", user.DisplayName)
	}
	if user.Email != "alice@example.com" {
		t.Errorf("expected Email alice@example.com, got %s", user.Email)
	}
	if user.PasswordHash == "" {
		t.Error("expected non-empty PasswordHash")
	}
	if user.PasswordHash == "secret123" {
		t.Error("PasswordHash must not be the plaintext password")
	}
}

func TestCreate_DuplicateEmail(t *testing.T) {
	s := store.NewUserStore()
	_, err := s.Create("Alice", "alice@example.com", "secret123")
	if err != nil {
		t.Fatalf("first Create failed: %v", err)
	}
	_, err = s.Create("Alice2", "alice@example.com", "other")
	if err == nil {
		t.Fatal("expected error for duplicate email, got nil")
	}
}

func TestGetByEmail_Hit(t *testing.T) {
	s := store.NewUserStore()
	created, _ := s.Create("Bob", "bob@example.com", "pass")
	got, err := s.GetByEmail("bob@example.com")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("ID mismatch: want %s, got %s", created.ID, got.ID)
	}
}

func TestGetByEmail_Miss(t *testing.T) {
	s := store.NewUserStore()
	_, err := s.GetByEmail("nobody@example.com")
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestGetByID_Hit(t *testing.T) {
	s := store.NewUserStore()
	created, _ := s.Create("Carol", "carol@example.com", "pass")
	got, err := s.GetByID(created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Email != created.Email {
		t.Errorf("Email mismatch: want %s, got %s", created.Email, got.Email)
	}
}

func TestGetByID_Miss(t *testing.T) {
	s := store.NewUserStore()
	_, err := s.GetByID("nonexistent-id")
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestCheckPassword_Correct(t *testing.T) {
	s := store.NewUserStore()
	user, _ := s.Create("Dave", "dave@example.com", "mypassword")
	if !s.CheckPassword(user, "mypassword") {
		t.Error("expected CheckPassword to return true for correct password")
	}
}

func TestCheckPassword_Wrong(t *testing.T) {
	s := store.NewUserStore()
	user, _ := s.Create("Eve", "eve@example.com", "mypassword")
	if s.CheckPassword(user, "wrongpassword") {
		t.Error("expected CheckPassword to return false for wrong password")
	}
}
