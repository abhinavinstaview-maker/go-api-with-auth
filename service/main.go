package main

import (
	"log"
	"net/http"

	"go-api-service/handlers"
)

func main() {

	userStore := handlers.NewUserStore()
	authStore := handlers.NewAuthStore()

	userHandler := handlers.NewHandler(userStore)

	mux := http.NewServeMux()

	mux.HandleFunc("/login", authStore.Login)
	mux.HandleFunc("/refresh", authStore.Refresh)

	protected := handlers.AuthMiddleware(authStore, userHandler)

	mux.Handle("/users", protected)
	mux.Handle("/users/", protected)

	log.Println("Server running on :8081")

	http.ListenAndServe(":8081", mux)
}
