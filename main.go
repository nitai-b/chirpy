package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
)

func main() {
	mux := http.NewServeMux()

	httpServer := http.Server{
		Handler: mux,
		Addr:    ":8080",
	}

	var cfg apiConfig

	mux.Handle("/app/", cfg.middlewareMetricsInc(http.StripPrefix("/app/", http.FileServer(http.Dir(".")))))

	mux.HandleFunc("GET /api/healthz", handlerHealth)
	mux.HandleFunc("POST /api/validate_chirp", handlerChirp)

	mux.HandleFunc("POST /admin/reset", cfg.handlerResetMetrics)
	mux.HandleFunc("GET /admin/metrics", cfg.handlerMetrics)

	err := httpServer.ListenAndServe()
	if err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func handlerChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 500, "Error Decoding parameters")
		return
	}

	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
	} else {
		type ValidChirp struct {
			Body string `json:"cleaned_body"`
		}
		validChirp := ValidChirp{
			Body: filterDumbWords(params.Body),
		}
		respondWithJSON(w, 200, validChirp)
	}
}

func filterDumbWords(original string) string {
	dumbWords := []string{"kerfuffle", "sharbert", "fornax"}
	orgWords := strings.Split(original, " ")

	for i, oWord := range orgWords {
		for _, dw := range dumbWords {
			if strings.EqualFold(oWord, dw) {
				orgWords[i] = "****"
			}
		}
	}
	return strings.Join(orgWords, " ")
}

func respondWithJSON(w http.ResponseWriter, code int, payload any) {
	dat, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, err = w.Write(dat)
	if err != nil {
		fmt.Printf("error writing data to response: %s", err)
	}
}

func respondWithError(w http.ResponseWriter, code int, msg string) {
	type returnVals struct {
		Error string `json:"error"`
	}
	respBody := returnVals{
		Error: msg,
	}
	dat, err := json.Marshal(respBody)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, err = w.Write(dat)
	if err != nil {
		fmt.Printf("error writing data to response: %s", err)
	}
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
	w.WriteHeader(http.StatusOK)

	cfg.fileServerHits.Store(0)

	_, err := w.Write([]byte("Hits: " + strconv.Itoa(int(cfg.fileServerHits.Load()))))
	if err != nil {
		fmt.Printf("error: %v", err)
	}
}

type apiConfig struct {
	fileServerHits atomic.Int32
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileServerHits.Add(1)
		next.ServeHTTP(w, r)
	})
}
