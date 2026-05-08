package main

import (
	"log"
	"net/http"

	"cyfeed/internal/server"
	"cyfeed/internal/store"
)

func main() {
	sessionStore := store.NewSessionStore()
	userStore := store.NewUserStore()
	postStore := store.NewPostStore()
	commentStore := store.NewCommentStore()
	profileStore := store.NewProfileStore()
	notificationStore := store.NewNotificationStore()

	s := server.New(sessionStore, userStore, postStore, commentStore, profileStore, notificationStore)
	addr := ":8090"
	log.Println("CyFeed listening on", addr)
	if err := http.ListenAndServe(addr, s); err != nil {
		log.Fatal(err)
	}
}
