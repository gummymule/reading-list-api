package main

import (
	"log"
	"net/http"
	"os"

	"reading-list-api/internal/book"
	"reading-list-api/internal/database"
	"reading-list-api/internal/goal"
	"reading-list-api/internal/user"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := database.New(databaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	userRepo := user.NewRepository(db)
	userHandler := user.NewHandler(userRepo)

	bookRepo := book.NewRepository(db)
	bookHandler := book.NewHandler(bookRepo)

	goalRepo := goal.NewRepository(db)
	goalHandler := goal.NewHandler(goalRepo, func(userID string) int {
		return bookRepo.CountByStatus(userID, book.StatusRead)
	})

	mux := http.NewServeMux()
	userHandler.RegisterRoutes(mux)
	bookHandler.RegisterRoutes(mux)
	goalHandler.RegisterRoutes(mux)

	corsHandler := withCORS(mux, getEnv("CORS_ORIGIN", "http://localhost:3000"))

	port := getEnv("PORT", "8080")
	log.Printf("Server is running on port %s", port)
	if err := http.ListenAndServe(":"+port, corsHandler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func withCORS(next http.Handler, allowedOrigin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, QUERY, OPTIONS")
		w.Header().Set("Access-Control-Max-Age", "600")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
