package main

import (
	"log"
	"net/http"
	"shipping-service/internal/config"
	"shipping-service/internal/handlers"
	"shipping-service/internal/services"

	"github.com/gorilla/mux"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize pack calculator with default pack sizes
	calculator, err := services.NewPackCalculator(cfg.PackSizes)
	if err != nil {
		log.Fatalf("Failed to initialize pack calculator: %v", err)
	}

	// Initialize handlers
	packHandler := handlers.NewPackHandler(calculator)

	// Setup router
	router := mux.NewRouter()

	// API routes
	api := router.PathPrefix("/api").Subrouter()
	api.HandleFunc("/calculate", packHandler.CalculatePacks).Methods("POST")
	api.HandleFunc("/calculate", packHandler.CalculatePacksQuery).Methods("GET")
	api.HandleFunc("/packs", packHandler.GetPackSizes).Methods("GET")
	api.HandleFunc("/packs", packHandler.UpdatePackSizes).Methods("PUT")

	// Serve static files (UI)
	router.PathPrefix("/").Handler(http.FileServer(http.Dir("./web/")))

	// Add CORS headers for API endpoints
	router.Use(corsMiddleware)

	// Start server
	addr := ":" + cfg.Port
	log.Printf("Server starting on %s", addr)
	log.Printf("Default pack sizes: %v", cfg.PackSizes)
	log.Fatal(http.ListenAndServe(addr, router))
}

// corsMiddleware adds CORS headers to responses
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// for preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
