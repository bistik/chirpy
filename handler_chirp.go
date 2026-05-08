package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/bistik/chirpy/internal/database"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerChirp(w http.ResponseWriter, req *http.Request) {
	type chirpReq struct {
		Body   string    `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}
	cr := chirpReq{}
	dat, err := io.ReadAll(req.Body)
	if err != nil {
		log.Fatalf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "Cannot read request body")
		return
	}
	err = json.Unmarshal(dat, &cr)
	if err != nil {
		log.Fatalf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "Cannot unmarshal request body")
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
		UserID: cr.UserID,
	})
	if err != nil {
		log.Fatalf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "Cannot save chirp")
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
