package main

import (
	"chirpy/internal/auth"
	"net/http"

	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerDeleteChirp(writer http.ResponseWriter, request *http.Request) {
	token, err := auth.GetBearerToken(request.Header)
	if err != nil {
		respondWithError(writer, 401, err.Error())
		return
	}
	userId, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		respondWithError(writer, 401, err.Error())
		return
	}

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

	if userId != chirp.UserID {
		respondWithError(writer, 403, "forbidden")
		return
	}

	err = cfg.db.DeleteChirpByID(request.Context(), chirpId)
	if err != nil {
		respondWithError(writer, 400, err.Error())
		return
	}

	respondWithJSON(writer, 204, struct{}{})
}
