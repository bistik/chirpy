package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
)

func (cfg *apiConfig) handlerUsers(w http.ResponseWriter, req *http.Request) {
	type user struct {
		Email string `json:"email"`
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
	createdUser, err := cfg.dbQueries.CreateUser(context.Background(), u.Email)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot save user to database", err)
		return
	}

	respondWithJSON(w, http.StatusCreated, User{
		ID:        createdUser.ID,
		CreatedAt: createdUser.CreatedAt,
		UpdatedAt: createdUser.UpdatedAt,
		Email:     createdUser.Email,
	})
}
