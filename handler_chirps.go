package main

import (
	"context"
	"net/http"
	"slices"

	"github.com/bistik/chirpy/internal/database"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerChirps(w http.ResponseWriter, req *http.Request) {
	authorId := req.URL.Query().Get("author_id")
	sort := req.URL.Query().Get("sort")
	// default to asc
	if sort != "asc" && sort != "desc" {
		sort = "asc"
	}
	var chirps []database.Chirp
	var err error
	var authorUuid uuid.UUID
	if authorId != "" {
		authorUuid, err = uuid.Parse(authorId)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, http.StatusText(http.StatusBadRequest), err)
			return
		}
		chirps, err = cfg.dbQueries.GetChirpsByAuthor(context.Background(), authorUuid)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err)
			return
		}
	} else {
		chirps, err = cfg.dbQueries.GetChirps(context.Background())
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err)
			return
		}
	}

	resChirps := []Chirp{}

	for _, chirp := range chirps {
		resChirps = append(resChirps, Chirp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		})
	}

	if sort == "desc" {
		slices.SortFunc(resChirps, func(a, b Chirp) int {
			return b.CreatedAt.Compare(a.CreatedAt)
		})
	}

	respondWithJSON(w, http.StatusOK, resChirps)
}
