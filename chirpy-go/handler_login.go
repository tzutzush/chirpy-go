package main

import (
	"chirpy/internal/auth"
	"chirpy/internal/database"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

func (cfg *apiConfig) handlerLogin(writer http.ResponseWriter, request *http.Request) {
	type body struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	data := body{}
	incomingBody, err := io.ReadAll(request.Body)
	if err != nil {
		respondWithError(writer, 400, err.Error())
		return
	}
	err = json.Unmarshal(incomingBody, &data)
	if err != nil {
		respondWithError(writer, 400, err.Error())
		return
	}
	user, err := cfg.db.GetUserByEmail(request.Context(), data.Email)
	if err != nil {
		respondWithError(writer, 401, err.Error())
		return
	}
	match, err := auth.CheckPasswordHash(data.Password, user.HashedPassword)
	if err != nil {
		respondWithError(writer, 401, err.Error())
		return
	}

	if match != true {
		respondWithError(writer, 401, "Incorrect password")
		return
	}
	expiresIn := 1 * time.Hour

	accessToken, err := auth.MakeJWT(user.ID, cfg.secret, expiresIn)
	if err != nil {
		respondWithError(writer, 401, err.Error())
		return
	}
	refreshToken := auth.MakeRefreshToken()
	cfg.db.CreateRefreshToken(request.Context(), database.CreateRefreshTokenParams{
		Token:     refreshToken,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour),
		RevokedAt: sql.NullTime{},
	})

	response := User{
		ID:           user.ID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Email:        user.Email,
		Token:        accessToken,
		RefreshToken: refreshToken,
		IsChirpyRed:  user.IsChirpyRed,
	}
	respondWithJSON(writer, 200, response)
}
