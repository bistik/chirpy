package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bistik/chirpy/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerDeleteChirp(w http.ResponseWriter, req *http.Request) {
	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized), err)
		return
	}
	userId, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized), err)
		return
	}
	chirpId, err := uuid.Parse(req.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, http.StatusNotFound, http.StatusText(http.StatusNotFound), err)
		return
	}
	chirp, err := cfg.dbQueries.GetChirp(context.Background(), chirpId)
	if err != nil {
		respondWithError(w, http.StatusNotFound, http.StatusText(http.StatusNotFound), err)
		return
	}

	if chirp.UserID != userId {
		respondWithError(w, http.StatusForbidden, http.StatusText(http.StatusForbidden), err)
		return
	}

	affectedRows, err := cfg.dbQueries.DeleteChirp(context.Background(), chirp.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err)
		return
	}
	if affectedRows == 0 {
		respondWithError(
			w, http.StatusNotFound,
			http.StatusText(http.StatusNotFound),
			fmt.Errorf("Chirp not found %v", chirp.ID),
		)
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}
