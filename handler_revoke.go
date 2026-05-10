package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/bistik/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, req *http.Request) {
	refreshToken, err := auth.GetBearerToken(req.Header)
	log.Printf("RT %v\n", refreshToken)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot retrieve bearer token", err)
	}
	rt, err := cfg.dbQueries.GetRefreshToken(context.Background(), refreshToken)
	if err != nil && errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized), err)
		return
	}
	err = cfg.dbQueries.UpdateRevoke(context.Background(), rt.Token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, http.StatusText(http.StatusInternalServerError), err)
	}
	respondWithJSON(w, http.StatusNoContent, nil)
}
