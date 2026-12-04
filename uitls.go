package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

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
