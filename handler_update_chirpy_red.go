package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/bistik/chirpy/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerUpdateUserToChirpyRed(w http.ResponseWriter, req *http.Request) {
	type parameters struct {
		Event string `json:"event"`
		Data  struct {
			UserID uuid.UUID `json:"user_id"`
		} `json:"data"`
	}
	const UserUpgraded = "user.upgraded"
	params := parameters{}
	apiKey, err := auth.GetAPIKey(req.Header)
	if err != nil || apiKey != cfg.apiKey {
		respondWithError(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized), err)
	}
	err = json.NewDecoder(req.Body).Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, http.StatusText(http.StatusBadRequest), err)
		return
	}
	if params.Event != UserUpgraded {
		respondWithJSON(w, http.StatusNoContent, nil)
		return
	}
	affectedRows, err := cfg.dbQueries.UpdateUserToChirpyRed(context.Background(), params.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err)
		return
	}
	if affectedRows == 0 {
		respondWithError(w, http.StatusNotFound, http.StatusText(http.StatusNotFound), fmt.Errorf("No affected rows, check userId %v", params.Data.UserID))
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}
