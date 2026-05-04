package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
)

func handlerHealth(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(http.StatusText(http.StatusOK)))
}

func (cfg *apiConfig) handlerMetrics(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	hits := fmt.Sprintf(`<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, cfg.fileServerHits.Load())
	w.Write([]byte(hits))
}

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	cfg.fileServerHits.Store(0)
	hits := fmt.Sprintf("Hits: %d", cfg.fileServerHits.Load())
	w.Write([]byte(hits))
}

func handlerValidateChirp(w http.ResponseWriter, req *http.Request) {
	chirp := chirp{}
	dat, err := io.ReadAll(req.Body)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot read request body")
	}
	err = json.Unmarshal(dat, &chirp)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot unmarshal request body")
	}
	if len(chirp.Body) > chirpLength {
		respondWithJSON(w, http.StatusBadRequest, errorMessage{Error: "Chirp is too long"})
	} else {
		respondWithJSON(w, http.StatusOK, CleanChirp{Body: cleanProfanity(chirp.Body)})
	}
}

func respondWithError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	error := errorMessage{Error: msg}

	dat, err := json.Marshal(error)
	if err != nil {
		dat, _ = json.Marshal(errorMessage{Error: "Something went wrong"})
	}
	w.Write(dat)
}

func respondWithJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	dat, err := json.Marshal(payload)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
	}
	w.Write(dat)
}

func cleanProfanity(body string) string {
	blacklist := []string{"kerfuffle", "sharbert", "fornax"}
	words := strings.Fields(body)
	cleaned := []string{}
	for _, word := range words {
		if slices.Contains(blacklist, strings.ToLower(word)) {
			cleaned = append(cleaned, "****")
			continue
		}
		cleaned = append(cleaned, word)
	}
	return strings.Join(cleaned, " ")
}
