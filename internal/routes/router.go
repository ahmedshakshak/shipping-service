package routes

import (
	"net/http"
	"shipping-service/internal/handlers"
	"shipping-service/internal/middleware"

	"github.com/gorilla/mux"
)

// SetupRouter configures and returns a new router with all routes and middleware
func SetupRouter(packHandler *handlers.PackHandler) *mux.Router {
	router := mux.NewRouter()

	// Apply global middleware
	router.Use(middleware.Logging)
	router.Use(middleware.CORS)

	// API routes
	api := router.PathPrefix("/api").Subrouter()
	setupAPIRoutes(api, packHandler)

	// Serve static files (UI)
	router.PathPrefix("/").Handler(http.FileServer(http.Dir("./web/")))

	return router
}

// setupAPIRoutes configures all API endpoints
func setupAPIRoutes(api *mux.Router, packHandler *handlers.PackHandler) {
	// Pack calculation endpoints
	api.HandleFunc("/calculate", packHandler.CalculatePacks).Methods("POST")
	api.HandleFunc("/calculate", packHandler.CalculatePacksQuery).Methods("GET")

	// Pack configuration endpoints
	api.HandleFunc("/packs", packHandler.GetPackSizes).Methods("GET")
	api.HandleFunc("/packs", packHandler.UpdatePackSizes).Methods("PUT")
}
