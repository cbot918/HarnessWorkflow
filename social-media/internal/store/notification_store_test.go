package store

import (
	"errors"
	"testing"
	"time"
)

func TestNotificationStore_CreateAndListUnread(t *testing.T) {
	s := NewNotificationStore()

	n := Notification{
		UserID:  "user-1",
		ActorID: "user-2",
		PostID:  "post-1",
		Message: "user-2 liked your post",
	}

	err := s.CreateNotification(n)
	if err != nil {
		t.Fatalf("CreateNotification() unexpected error: %v", err)
	}

	results, err := s.ListUnread("user-1")
	if err != nil {
		t.Fatalf("ListUnread() unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("ListUnread() returned %d notifications, want 1", len(results))
	}

	got := results[0]
	if got.ID == "" {
		t.Error("CreateNotification() expected non-empty ID")
	}
	if got.CreatedAt.IsZero() {
		t.Error("CreateNotification() expected non-zero CreatedAt")
	}
	if got.UserID != n.UserID {
		t.Errorf("UserID = %q, want %q", got.UserID, n.UserID)
	}
	if got.ActorID != n.ActorID {
		t.Errorf("ActorID = %q, want %q", got.ActorID, n.ActorID)
	}
	if got.PostID != n.PostID {
		t.Errorf("PostID = %q, want %q", got.PostID, n.PostID)
	}
	if got.Message != n.Message {
		t.Errorf("Message = %q, want %q", got.Message, n.Message)
	}
	if got.Read {
		t.Error("CreateNotification() expected Read=false")
	}
}

func TestNotificationStore_ListUnread_Empty(t *testing.T) {
	s := NewNotificationStore()

	_, err := s.ListUnread("user-1")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("ListUnread() error = %v, want ErrNotFound", err)
	}
}

func TestNotificationStore_ListUnread_NewestFirst(t *testing.T) {
	s := NewNotificationStore()

	err := s.CreateNotification(Notification{
		UserID:  "user-1",
		ActorID: "user-2",
		PostID:  "post-1",
		Message: "first",
	})
	if err != nil {
		t.Fatalf("CreateNotification() error: %v", err)
	}

	time.Sleep(2 * time.Millisecond)

	err = s.CreateNotification(Notification{
		UserID:  "user-1",
		ActorID: "user-3",
		PostID:  "post-2",
		Message: "second",
	})
	if err != nil {
		t.Fatalf("CreateNotification() error: %v", err)
	}

	results, err := s.ListUnread("user-1")
	if err != nil {
		t.Fatalf("ListUnread() unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("ListUnread() returned %d notifications, want 2", len(results))
	}
	// Newest first: "second" should be at index 0.
	if results[0].Message != "second" {
		t.Errorf("ListUnread()[0].Message = %q, want %q", results[0].Message, "second")
	}
	if results[1].Message != "first" {
		t.Errorf("ListUnread()[1].Message = %q, want %q", results[1].Message, "first")
	}
}

func TestNotificationStore_ListUnread_OnlyForUser(t *testing.T) {
	s := NewNotificationStore()

	// Notification for user-1.
	err := s.CreateNotification(Notification{
		UserID:  "user-1",
		ActorID: "user-2",
		PostID:  "post-1",
		Message: "for user-1",
	})
	if err != nil {
		t.Fatalf("CreateNotification() error: %v", err)
	}

	// Notification for a different user.
	err = s.CreateNotification(Notification{
		UserID:  "user-2",
		ActorID: "user-1",
		PostID:  "post-1",
		Message: "for user-2",
	})
	if err != nil {
		t.Fatalf("CreateNotification() error: %v", err)
	}

	results, err := s.ListUnread("user-1")
	if err != nil {
		t.Fatalf("ListUnread() unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("ListUnread() returned %d notifications for user-1, want 1", len(results))
	}
	if results[0].Message != "for user-1" {
		t.Errorf("ListUnread()[0].Message = %q, want %q", results[0].Message, "for user-1")
	}
}

func TestNotificationStore_MarkAllRead(t *testing.T) {
	s := NewNotificationStore()

	// Create two notifications for user-1.
	for i := 0; i < 2; i++ {
		err := s.CreateNotification(Notification{
			UserID:  "user-1",
			ActorID: "user-2",
			PostID:  "post-1",
			Message: "notification",
		})
		if err != nil {
			t.Fatalf("CreateNotification() error: %v", err)
		}
	}

	// Verify they appear as unread.
	results, err := s.ListUnread("user-1")
	if err != nil {
		t.Fatalf("ListUnread() before MarkAllRead unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("ListUnread() returned %d notifications, want 2", len(results))
	}

	// Mark all read.
	err = s.MarkAllRead("user-1")
	if err != nil {
		t.Fatalf("MarkAllRead() unexpected error: %v", err)
	}

	// Subsequent ListUnread should return ErrNotFound.
	_, err = s.ListUnread("user-1")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("ListUnread() after MarkAllRead error = %v, want ErrNotFound", err)
	}
}

func TestNotificationStore_MarkAllRead_DoesNotAffectOtherUsers(t *testing.T) {
	s := NewNotificationStore()

	err := s.CreateNotification(Notification{
		UserID:  "user-1",
		ActorID: "user-2",
		PostID:  "post-1",
		Message: "for user-1",
	})
	if err != nil {
		t.Fatalf("CreateNotification() error: %v", err)
	}

	err = s.CreateNotification(Notification{
		UserID:  "user-2",
		ActorID: "user-1",
		PostID:  "post-1",
		Message: "for user-2",
	})
	if err != nil {
		t.Fatalf("CreateNotification() error: %v", err)
	}

	// Mark all read for user-1 only.
	err = s.MarkAllRead("user-1")
	if err != nil {
		t.Fatalf("MarkAllRead() unexpected error: %v", err)
	}

	// user-2's notification should still be unread.
	results, err := s.ListUnread("user-2")
	if err != nil {
		t.Fatalf("ListUnread() for user-2 unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("ListUnread() for user-2 returned %d notifications, want 1", len(results))
	}
}
