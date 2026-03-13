package main

import (
	"chirpy/internal/auth"
	"chirpy/internal/database"
	"database/sql"
	"net/http"
	"time"
)

func (cfg *apiConfig) handlerRevoke(writer http.ResponseWriter, request *http.Request) {
	refreshToken, err := auth.GetBearerToken(request.Header)
	if err != nil {
		respondWithError(writer, 401, err.Error())
		return
	}
	err = cfg.db.RevokeRefreshToken(request.Context(), database.RevokeRefreshTokenParams{
		RevokedAt: sql.NullTime{
			Valid: true,
			Time:  time.Now(),
		},
		Token: refreshToken,
	})
	if err != nil {
		respondWithError(writer, 401, err.Error())
		return
	}
	respondWithJSON(writer, 204, struct{}{})
}
