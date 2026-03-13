package main

import (
	"chirpy/internal/auth"
	"chirpy/internal/database"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerCreateChirp(writer http.ResponseWriter, request *http.Request) {
	token, err := auth.GetBearerToken(request.Header)
	if err != nil {
		respondWithError(writer, 401, err.Error())
	}
	userId, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		respondWithError(writer, 401, err.Error())
	}

	type body struct {
		Body   string `json:"body"`
		UserID string `json:"user_id"`
	}
	data := body{}
	incomingBody, err := io.ReadAll(request.Body)
	if err != nil {
		respondWithError(writer, 400, err.Error())
	}
	err = json.Unmarshal(incomingBody, &data)
	if err != nil {
		respondWithError(writer, 400, err.Error())
	}
	chirp, err := cfg.db.CreateChirp(request.Context(), database.CreateChirpParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Body:      data.Body,
		UserID:    userId,
	})
	if err != nil {
		respondWithError(writer, 400, err.Error())
	}

	response := Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.CreatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}
	respondWithJSON(writer, 201, response)
}

func (cfg *apiConfig) handlerListAllChirps(writer http.ResponseWriter, request *http.Request) {
	authorID := request.URL.Query().Get("author_id")
	sort := request.URL.Query().Get("sort")
	var chirps []database.Chirp
	var err error
	if authorID == "" {
		chirps, err = cfg.db.GetAllChirps(request.Context())
		if err != nil {
			respondWithError(writer, 400, err.Error())
			return
		}
	} else {
		var parsedAuthorID uuid.UUID
		parsedAuthorID, err = uuid.Parse(authorID)
		chirps, err = cfg.db.GetChirpsByAuthorID(request.Context(), parsedAuthorID)
		if err != nil {
			respondWithError(writer, 400, err.Error())
			return
		}
	}

	if sort == "desc" {
		slices.SortFunc(chirps, func(a, b database.Chirp) int {
			return b.CreatedAt.Compare(a.CreatedAt)
		})
	}

	var response []Chirp
	for _, chirp := range chirps {
		responseChirp := Chirp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		}
		response = append(response, responseChirp)
	}
	respondWithJSON(writer, 200, response)
}

func (cfg *apiConfig) handlerListChirpById(writer http.ResponseWriter, request *http.Request) {
	chirpId, err := uuid.Parse(request.PathValue("chirpID"))
	if err != nil {
		respondWithError(writer, 400, err.Error())
		return
	}
	chirp, err := cfg.db.GetChirpByID(request.Context(), chirpId)
	if err != nil {
		respondWithError(writer, 404, err.Error())
		return
	}
	response := Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}
	respondWithJSON(writer, 200, response)
}
