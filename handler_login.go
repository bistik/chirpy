package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/bistik/chirpy/internal/auth"
	"github.com/bistik/chirpy/internal/database"
)

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, req *http.Request) {
	type login struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	creds := login{}
	dat, err := io.ReadAll(req.Body)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error reading request body", err)
		return
	}
	err = json.Unmarshal(dat, &creds)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error unmarshaling request body", err)
		return
	}
	u, err := cfg.dbQueries.GetUserByEmail(context.Background(), creds.Email)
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
	ok, err := auth.CheckPasswordHash(creds.Password, u.HashedPassword)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err)
		return
	}
	if !ok {
		respondWithJSON(w, http.StatusUnauthorized, errorMessage{Error: "Invalid email/password"})
		return
	}
	respondWithJSON(w, http.StatusOK, User{
		ID:        u.ID,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
		Email:     u.Email,
	})
}
