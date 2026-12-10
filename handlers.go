package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/nitai-b/chirpy/internal/database"
)

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	chirpID := r.PathValue("chirpID")

	chirpIDDB, err := uuid.Parse(chirpID)
	if err != nil {
		log.Printf("unrecognizable ID: %s", err)
		respondWithError(w, 500, fmt.Sprintf("Error: %s", err))
	}

	chirp, err := cfg.dbQueries.GetChirp(r.Context(), chirpIDDB)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Chirp not found")
		return
	}
	if err != nil {
		log.Printf("Error fetching chirp: %s", err)
		respondWithError(w, 500, fmt.Sprintf("Error: %s", err))
		return
	}

	type ChirpResponse struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    string    `json:"user_id"`
	}

	chirpResponse := ChirpResponse{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID.String(),
	}

	respondWithJSON(w, 200, chirpResponse)
}

func (cfg *apiConfig) handlerGetAllChirps(w http.ResponseWriter, r *http.Request) {
	chrips, err := cfg.dbQueries.GetChirps(r.Context())
	if err != nil {
		log.Printf("Error fetching chirp: %s", err)
		respondWithError(w, 500, fmt.Sprintf("Error: %s", err))
		return
	}

	type ChirpResponse struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    string    `json:"user_id"`
	}

	var chirpsResponse []ChirpResponse
	for _, chrip := range chrips {
		chirpResponse := ChirpResponse{
			ID:        chrip.ID,
			CreatedAt: chrip.CreatedAt,
			UpdatedAt: chrip.UpdatedAt,
			Body:      chrip.Body,
			UserID:    chrip.UserID.String(),
		}
		chirpsResponse = append(chirpsResponse, chirpResponse)
	}

	respondWithJSON(w, 200, chirpsResponse)
}

func (cfg *apiConfig) handlerChirps(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body   string    `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 500, "Error decoding parameters")
		return
	}

	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	type ValidChirp struct {
		Body string `json:"cleaned_body"`
	}
	validChirp := ValidChirp{
		Body: filterDumbWords(params.Body),
	}

	chripParams := database.CreateChirpParams{
		Body:   validChirp.Body,
		UserID: params.UserID,
	}

	dbChirp, err := cfg.dbQueries.CreateChirp(r.Context(), chripParams)
	if err != nil {
		log.Printf("Error creating chirp: %s", err)
		respondWithError(w, 500, fmt.Sprintf("Error: %s", err))
		return
	}

	type ResponseChrip struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    string    `json:"user_id"`
	}

	responseChrip := ResponseChrip{
		ID:        dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body:      dbChirp.Body,
		UserID:    dbChirp.UserID.String(),
	}

	respondWithJSON(w, 201, responseChrip)
}

func (cfg *apiConfig) handlerUsers(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Error decoding parameters")
		return
	}

	dbUser, err := cfg.dbQueries.CreateUser(r.Context(), params.Email)
	if err != nil {
		log.Printf("Error creating user: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Error creating user")
		return
	}

	jsonUser := User{
		ID:        uuid.UUID(dbUser.ID),
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Email:     dbUser.Email,
	}

	respondWithJSON(w, http.StatusCreated, jsonUser)
}

func handlerHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	_, err := w.Write([]byte("OK"))
	if err != nil {
		fmt.Printf("error: %v", err)
	}
}

func (cfg *apiConfig) handlerMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	html := fmt.Sprintf(`<html> <body> <h1>Welcome, Chirpy Admin</h1> <p>Chirpy has been visited %d times!</p> </body> </html>`, int(cfg.fileServerHits.Load()))

	_, err := w.Write([]byte(html))
	if err != nil {
		fmt.Printf("error: %v", err)
	}
}

func (cfg *apiConfig) handlerResetMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	// also deleting users
	if cfg.platform == "dev" {
		err := cfg.dbQueries.DeleteAllUsers(r.Context())
		if err != nil {
			fmt.Printf("error: %v", err)
			respondWithError(w, http.StatusInternalServerError, "can't delete users")
			return
		}

		cfg.fileServerHits.Store(0)
		_, err = w.Write([]byte("Hits: " + strconv.Itoa(int(cfg.fileServerHits.Load()))))
		if err != nil {
			fmt.Printf("error: %v", err)
		}
	} else {
		w.WriteHeader(http.StatusForbidden)
	}
}
