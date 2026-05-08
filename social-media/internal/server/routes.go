package server

import (
	"cyfeed/internal/handler"
)

func (s *Server) routes() {
	s.router.Get("/health", handler.Health)

	ph := &handler.PostHandler{
		PostStore:    s.postStore,
		SessionStore: s.sessionStore,
		UserStore:    s.userStore,
	}

	s.router.Post("/posts", ph.CreatePost)
	s.router.Get("/posts", ph.ListPosts)
	s.router.Get("/posts/{id}", ph.GetPost)
	s.router.Delete("/posts/{id}", ph.DeletePost)
	s.router.Get("/search", ph.SearchPosts)

	ch := &handler.CommentHandler{
		CommentStore:      s.commentStore,
		SessionStore:      s.sessionStore,
		UserStore:         s.userStore,
		NotificationStore: s.notificationStore,
		PostStore:         s.postStore,
	}

	s.router.Post("/posts/{postID}/comments", ch.AddComment)
	s.router.Get("/posts/{postID}/comments", ch.ListComments)
	s.router.Delete("/posts/{postID}/comments/{commentID}", ch.DeleteComment)

	prh := &handler.ProfileHandler{
		ProfileStore: s.profileStore,
		SessionStore: s.sessionStore,
		UserStore:    s.userStore,
	}

	s.router.Get("/users/{userID}/profile", prh.GetProfile)
	s.router.Put("/users/{userID}/profile", prh.UpdateProfile)

	nh := &handler.NotificationHandler{
		NotificationStore: s.notificationStore,
		SessionStore:      s.sessionStore,
		UserStore:         s.userStore,
	}

	s.router.Get("/notifications", nh.ListNotifications)
	s.router.Post("/notifications/read-all", nh.MarkAllRead)
}
