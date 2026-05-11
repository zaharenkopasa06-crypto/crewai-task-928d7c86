package routes

import (
	"net/http"
	"github.com/gorilla/mux"
	"backend/controllers"
)

func RegisterAuthRoutes(router *mux.Router) {
	authRouter := router.PathPrefix("/auth").Subrouter()
	authRouter.HandleFunc("/login", controllers.Login).Methods("POST")
	authRouter.HandleFunc("/register", controllers.Register).Methods("POST")
	authRouter.HandleFunc("/logout", controllers.Logout).Methods("POST")
}