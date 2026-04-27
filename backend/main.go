package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"zorbox-backend/handlers"
)

func main() {
	// Get working directory
	wd, err := os.Getwd()
	if err != nil {
		log.Fatal("Failed to get working directory:", err)
	}

	// Setup storage directory
	storageDir := filepath.Join(wd, "storage")
	if err := os.MkdirAll(storageDir, 0755); err != nil {
		log.Fatal("Failed to create storage directory:", err)
	}

	// Create upload handler
	uploadHandler := handlers.NewUploadHandler(storageDir)

	// Setup routes
	mux := http.NewServeMux()

	// File upload endpoint
	mux.Handle("/api/upload", uploadHandler)

	// Health check endpoint
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Serve uploaded files
	mux.Handle("/api/files/", http.StripPrefix("/api/files/",
		http.FileServer(http.Dir(storageDir))))

	// Setup CORS middleware
	handler := withCORS(mux)

	// Start server
	port := ":8080"
	fmt.Printf("🚀 Zorbox Backend Server starting on port %s\n", port)
	fmt.Printf("📁 Storage directory: %s\n", storageDir)
	fmt.Println("📡 API Endpoints:")
	fmt.Println("  POST /api/upload     - Upload files")
	fmt.Println("  GET  /api/health     - Health check")
	fmt.Println("  GET  /api/files/{id} - Access uploaded files")

	if err := http.ListenAndServe(port, handler); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

// withCORS adds CORS headers to allow frontend access
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow requests from frontend
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		// Handle preflight requests
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
