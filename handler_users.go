package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
)

func (cfg *apiConfig) handlerUsers(w http.ResponseWriter, req *http.Request) {
	type user struct {
		Email string `json:"email"`
	}

	u := user{}
	dat, err := io.ReadAll(req.Body)
	if err != nil {
		log.Fatalf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "Cannot read request body")
		return
	}
	err = json.Unmarshal(dat, &u)
	if err != nil {
		log.Fatalf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "Cannot unmarshal request body")
		return
	}
	createdUser, err := cfg.dbQueries.CreateUser(context.Background(), u.Email)
	if err != nil {
		log.Fatalf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "Cannot save user to database")
		return
	}

	respondWithJSON(w, http.StatusCreated, User{
		ID:        createdUser.ID,
		CreatedAt: createdUser.CreatedAt,
		UpdatedAt: createdUser.UpdatedAt,
		Email:     createdUser.Email,
	})
}
