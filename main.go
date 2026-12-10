package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/nitai-b/chirpy/internal/database"

	_ "github.com/lib/pq"
)

type apiConfig struct {
	fileServerHits atomic.Int32
	dbQueries      *database.Queries
	platform       string
}

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("cannot get env variables: %v", err)
	}

	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("db connection error: %v", err)
	}
	dbQueries := database.New(db)

	mux := http.NewServeMux()

	httpServer := http.Server{
		Handler: mux,
		Addr:    "localhost:8080",
	}

	var cfg apiConfig
	cfg.dbQueries = dbQueries
	cfg.platform = os.Getenv("PLATFORM")

	mux.Handle("/app/", cfg.middlewareMetricsInc(http.StripPrefix("/app/", http.FileServer(http.Dir("public")))))

	mux.HandleFunc("GET /api/healthz", handlerHealth)
	mux.HandleFunc("POST /api/users", cfg.handlerUsers)
	mux.HandleFunc("GET /api/chirps", cfg.handlerGetAllChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", cfg.handlerGetChirp)
	mux.HandleFunc("POST /api/chirps", cfg.handlerChirps)

	mux.HandleFunc("POST /admin/reset", cfg.handlerResetMetrics)
	mux.HandleFunc("GET /admin/metrics", cfg.handlerMetrics)

	err = httpServer.ListenAndServe()
	if err != nil {
		log.Fatalf("server error: %v", err)
	}
}
