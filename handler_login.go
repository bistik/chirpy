package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/bistik/chirpy/internal/auth"
	"github.com/bistik/chirpy/internal/database"
)

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, req *http.Request) {
	type parameters struct {
		Email            string `json:"email"`
		Password         string `json:"password"`
		ExpiresInSeconds int    `json:"expires_in_seconds"`
	}

	params := parameters{ExpiresInSeconds: 3600}
	dat, err := io.ReadAll(req.Body)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error reading request body", err)
		return
	}
	err = json.Unmarshal(dat, &params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error unmarshaling request body", err)
		return
	}
	u, err := cfg.dbQueries.GetUserByEmail(context.Background(), params.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithJSON(w, http.StatusUnauthorized, errorMessage{Error: "Invalid email/password"})
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Error unmarshaling request body", err)
		return
	}
	if u == (database.User{}) {
		respondWithJSON(w, http.StatusUnauthorized, errorMessage{Error: "Invalid email/password"})
		return
	}
	ok, err := auth.CheckPasswordHash(params.Password, u.HashedPassword)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err)
		return
	}
	if !ok {
		respondWithJSON(w, http.StatusUnauthorized, errorMessage{Error: "Invalid email/password"})
		return
	}
	token, err := auth.MakeJWT(u.ID, cfg.secret, time.Duration(params.ExpiresInSeconds)*time.Second)
	refreshToken := auth.MakeRefreshToken()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err)
		return
	}
	_, err = cfg.dbQueries.CreateRefreshToken(context.Background(), database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    u.ID,
		ExpiresAt: time.Now().UTC().Add(60 * 24 * time.Hour),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err)
		return
	}
	respondWithJSON(w, http.StatusOK, Token{
		ID:           u.ID,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
		Email:        u.Email,
		IsChirpyRed:  u.IsChirpyRed,
		Token:        token,
		RefreshToken: refreshToken,
	})
}
