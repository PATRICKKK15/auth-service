package main

import (
	"log"
	"net/http"

	"github.com/PATRICKKK15/auth-service/handlers"
	"github.com/PATRICKKK15/auth-service/middleware"
	"github.com/PATRICKKK15/auth-service/store"
)

func main() {
	s := store.New()

	mux := http.NewServeMux()
	mux.HandleFunc("/register", handlers.Register(s))
	mux.HandleFunc("/login", handlers.Login(s))
	mux.HandleFunc("/verify", handlers.Verify(s))
	mux.HandleFunc("/health", handlers.Health)

	log.Println("auth-service listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", middleware.JSON(mux)))
}
