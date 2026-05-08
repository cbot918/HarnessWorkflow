package store

import (
	"strings"
	"testing"
)

func TestProfileStore_GetByUserID_NonExistent(t *testing.T) {
	s := NewProfileStore()
	got := s.GetByUserID("nonexistent-user")
	if got != (Profile{}) {
		t.Errorf("expected zero Profile{}, got %+v", got)
	}
}

func TestProfileStore_Upsert_Creates(t *testing.T) {
	s := NewProfileStore()
	p, err := s.Upsert("user-1", "Hello world", "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.UserID != "user-1" {
		t.Errorf("expected UserID=user-1, got %q", p.UserID)
	}
	if p.Bio != "Hello world" {
		t.Errorf("expected Bio='Hello world', got %q", p.Bio)
	}
	if p.Website != "https://example.com" {
		t.Errorf("expected Website='https://example.com', got %q", p.Website)
	}

	// Verify GetByUserID returns the same profile
	got := s.GetByUserID("user-1")
	if got != p {
		t.Errorf("GetByUserID returned %+v, want %+v", got, p)
	}
}

func TestProfileStore_Upsert_UpdatesExisting(t *testing.T) {
	s := NewProfileStore()

	_, err := s.Upsert("user-2", "First bio", "https://first.com")
	if err != nil {
		t.Fatalf("unexpected error on first upsert: %v", err)
	}

	updated, err := s.Upsert("user-2", "Updated bio", "https://updated.com")
	if err != nil {
		t.Fatalf("unexpected error on second upsert: %v", err)
	}
	if updated.Bio != "Updated bio" {
		t.Errorf("expected Bio='Updated bio', got %q", updated.Bio)
	}
	if updated.Website != "https://updated.com" {
		t.Errorf("expected Website='https://updated.com', got %q", updated.Website)
	}

	got := s.GetByUserID("user-2")
	if got.Bio != "Updated bio" {
		t.Errorf("GetByUserID after update: expected Bio='Updated bio', got %q", got.Bio)
	}
}

func TestProfileStore_Upsert_BioTooLong(t *testing.T) {
	s := NewProfileStore()
	longBio := strings.Repeat("x", 201)
	_, err := s.Upsert("user-3", longBio, "https://example.com")
	if err == nil {
		t.Fatal("expected error for bio exceeding 200 characters, got nil")
	}
}

func TestProfileStore_Upsert_WebsiteTooLong(t *testing.T) {
	s := NewProfileStore()
	longWebsite := "https://" + strings.Repeat("x", 100)
	_, err := s.Upsert("user-4", "Short bio", longWebsite)
	if err == nil {
		t.Fatal("expected error for website exceeding 100 characters, got nil")
	}
}

func TestProfileStore_Upsert_MaxLengthBoundary(t *testing.T) {
	s := NewProfileStore()

	// Exactly 200 chars for bio — should pass
	bio200 := strings.Repeat("b", 200)
	_, err := s.Upsert("user-5", bio200, "https://ok.com")
	if err != nil {
		t.Errorf("expected no error for bio of exactly 200 chars, got: %v", err)
	}

	// Exactly 100 chars for website — should pass
	website100 := strings.Repeat("w", 100)
	_, err = s.Upsert("user-6", "Fine bio", website100)
	if err != nil {
		t.Errorf("expected no error for website of exactly 100 chars, got: %v", err)
	}
}
