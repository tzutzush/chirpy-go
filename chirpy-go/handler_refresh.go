package main

import (
	"chirpy/internal/auth"
	"net/http"
)

func (cfg *apiConfig) handlerRefresh(writer http.ResponseWriter, request *http.Request) {
	refreshToken, err := auth.GetBearerToken(request.Header)
	if err != nil {
		respondWithError(writer, 401, err.Error())
		return
	}
	refreshTokenDBEntry, err := cfg.db.GetRefreshToken(request.Context(), refreshToken)
	if err != nil {
		respondWithError(writer, 401, err.Error())
		return
	}

	if refreshTokenDBEntry.RevokedAt.Valid {
		respondWithError(writer, 401, "refresh token was revoked")
		return
	}

	newAccessToken, err := auth.MakeJWT(refreshTokenDBEntry.UserID, cfg.secret, cfg.expiresIn)
	if err != nil {
		respondWithError(writer, 401, err.Error())
		return
	}

	type TokenResponse struct {
		Token string `json:"token"`
	}
	response := TokenResponse{
		Token: newAccessToken,
	}

	respondWithJSON(writer, 200, response)
}
