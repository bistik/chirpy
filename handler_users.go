package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/bistik/chirpy/internal/auth"
	"github.com/bistik/chirpy/internal/database"
)

func (cfg *apiConfig) handlerUsers(w http.ResponseWriter, req *http.Request) {
	type user struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	u := user{}
	dat, err := io.ReadAll(req.Body)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot read request body", err)
		return
	}
	err = json.Unmarshal(dat, &u)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot unmarshal request body", err)
		return
	}
	if validateRequestBody(w, u.Email, u.Password) == false {
		return
	}
	hashedPass, err := auth.HashPassword(u.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot hash password", err)
		return
	}
	createdUser, err := cfg.dbQueries.CreateUser(context.Background(), database.CreateUserParams{
		Email:          u.Email,
		HashedPassword: hashedPass,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot save user to database", err)
		return
	}

	respondWithJSON(w, http.StatusCreated, User{
		ID:          createdUser.ID,
		CreatedAt:   createdUser.CreatedAt,
		UpdatedAt:   createdUser.UpdatedAt,
		Email:       createdUser.Email,
		IsChirpyRed: createdUser.IsChirpyRed,
	})
}

func validateRequestBody(w http.ResponseWriter, email, password string) bool {
	if password == "" {
		respondWithJSON(w, http.StatusBadRequest, errorMessage{Error: "Missing password"})
		return false
	}
	if email == "" {
		respondWithJSON(w, http.StatusBadRequest, errorMessage{Error: "Missing email"})
		return false
	}
	return true
}
