package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/bistik/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerRefreshToken(w http.ResponseWriter, req *http.Request) {
	type JWT struct {
		Token string `json:"token"`
	}
	refreshToken, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot retrieve bearer token", err)
		return
	}
	rt, err := cfg.dbQueries.GetRefreshToken(context.Background(), refreshToken)
	if err != nil && errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized), err)
		return
	}
	if rt.ExpiresAt.Before(time.Now().UTC()) {
		respondWithError(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized), err)
		return
	}
	if rt.RevokedAt.Valid {
		respondWithError(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized), errors.New("Refresh Token is already revoked"))
		return
	}
	jwt, err := auth.MakeJWT(rt.UserID, cfg.secret, time.Duration(3600)*time.Second)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized), errors.New("Refresh Token is already revoked"))
		return
	}
	respondWithJSON(w, http.StatusOK, JWT{Token: jwt})
}
