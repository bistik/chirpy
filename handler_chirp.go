package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/bistik/chirpy/internal/auth"
	"github.com/bistik/chirpy/internal/database"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerCreateChirp(w http.ResponseWriter, req *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}
	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithJSON(w, http.StatusUnauthorized, errorMessage{Error: http.StatusText(http.StatusUnauthorized)})
		return
	}
	userID, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		respondWithJSON(w, http.StatusUnauthorized, errorMessage{Error: http.StatusText(http.StatusUnauthorized)})
		return
	}
	cr := parameters{}
	dat, err := io.ReadAll(req.Body)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot read request body", err)
		return
	}
	err = json.Unmarshal(dat, &cr)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot unmarshal request body", err)
		return
	}
	if len(cr.Body) > chirpLength {
		respondWithJSON(w, http.StatusBadRequest, errorMessage{Error: "Chirp is too long"})
		return
	} else {
		cr.Body = cleanProfanity(cr.Body)
	}
	chirpCreated, err := cfg.dbQueries.CreateChirp(context.Background(), database.CreateChirpParams{
		Body:   cr.Body,
		UserID: userID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot save chirp", err)
		return
	}
	respondWithJSON(w, http.StatusCreated, Chirp{
		ID:        chirpCreated.ID,
		CreatedAt: chirpCreated.CreatedAt,
		UpdatedAt: chirpCreated.UpdatedAt,
		Body:      chirpCreated.Body,
		UserID:    chirpCreated.UserID,
	})
}

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, req *http.Request) {
	chirpId, err := uuid.Parse(req.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err)
		return
	}
	chirp, err := cfg.dbQueries.GetChirp(context.Background(), chirpId)

	if chirp == (database.Chirp{}) {
		log.Printf("Chirp not found: %v", chirpId)
		respondWithJSON(w, http.StatusNotFound, http.StatusText(http.StatusNotFound))
		return
	}
	respondWithJSON(w, http.StatusOK, Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	})
}
