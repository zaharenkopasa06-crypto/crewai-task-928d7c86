package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/gorilla/mux"
	"example.com/project/controllers"
	"example.com/project/middlewares"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize the router
	router := mux.NewRouter()

	// Authentication routes
	authRouter := router.PathPrefix("/api/v1/auth").Subrouter()
	authRouter.HandleFunc("/register", controllers.Register).Methods("POST")
	authRouter.HandleFunc("/login", controllers.Login).Methods("POST")
	authRouter.Use(middlewares.LoggingMiddleware)

	// Protected routes
	protectedRouter := router.PathPrefix("/api/v1/protected").Subrouter()
	protectedRouter.Use(middlewares.AuthMiddleware)
	protectedRouter.HandleFunc("/data", controllers.ProtectedData).Methods("GET")

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}