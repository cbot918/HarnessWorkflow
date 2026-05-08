package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"cyfeed/internal/store"
)

type Server struct {
	router            *chi.Mux
	sessionStore      *store.SessionStore
	userStore         *store.UserStore
	postStore         *store.PostStore
	commentStore      *store.CommentStore
	profileStore      *store.ProfileStore
	notificationStore *store.NotificationStore
}

func New(sessionStore *store.SessionStore, userStore *store.UserStore, postStore *store.PostStore, commentStore *store.CommentStore, profileStore *store.ProfileStore, notificationStore *store.NotificationStore) *Server {
	s := &Server{
		router:            chi.NewRouter(),
		sessionStore:      sessionStore,
		userStore:         userStore,
		postStore:         postStore,
		commentStore:      commentStore,
		profileStore:      profileStore,
		notificationStore: notificationStore,
	}
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}
