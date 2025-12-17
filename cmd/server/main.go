package main

import (
	"log"
	"net/http"

	"apikey-vault-go/internal/config"
	"apikey-vault-go/internal/database"
	"apikey-vault-go/internal/handlers"
	"apikey-vault-go/internal/middleware"

	"github.com/gorilla/mux"
)

func main() {
	config.Load()
	database.Connect(config.Get("MONGO_URI"))

	r := mux.NewRouter()
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	r.HandleFunc("/auth/signup", handlers.Signup).Methods("POST")
	r.HandleFunc("/auth/login", handlers.Login).Methods("POST")

	jwtMiddleware := middleware.JWTAuth(config.Get("JWT_SECRET"))
	api := r.PathPrefix("/").Subrouter()
	api.Use(jwtMiddleware)

	api.HandleFunc("/projects", handlers.CreateProject).Methods("POST")
	api.HandleFunc("/projects", handlers.ListProjects).Methods("GET")
	api.HandleFunc("/projects/{projectId}/apikeys/{keyName}/decrypt",handlers.DecryptAPIKey).Methods("GET")
	api.HandleFunc("/projects/{projectId}/apikeys",handlers.AddAPIKey).Methods("POST")
	api.HandleFunc("/projects/{projectId}/apikeys/{keyName}",handlers.DeleteAPIKey).Methods("DELETE")
	api.HandleFunc("/projects/{projectId}",handlers.DeleteProject).Methods("DELETE")


	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", r)
}
