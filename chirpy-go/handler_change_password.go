package main

import (
	"chirpy/internal/auth"
	"chirpy/internal/database"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

func (cfg *apiConfig) handlerChangePassword(writer http.ResponseWriter, request *http.Request) {
	type body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	accessToken, err := auth.GetBearerToken(request.Header)
	if err != nil {
		respondWithError(writer, 401, err.Error())
		return
	}
	userID, err := auth.ValidateJWT(accessToken, cfg.secret)
	if err != nil {
		respondWithError(writer, 401, err.Error())
		return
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

	hashedPassword, err := auth.HashPassword(data.Password)
	if err != nil {
		respondWithError(writer, 400, err.Error())
		return
	}

	user, err := cfg.db.UpdateUserEmailAndPassword(request.Context(), database.UpdateUserEmailAndPasswordParams{
		ID:             userID,
		Email:          data.Email,
		HashedPassword: hashedPassword,
		UpdatedAt:      time.Now(),
	})
	if err != nil {
		respondWithError(writer, 400, err.Error())
		return
	}
	response := User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	}

	respondWithJSON(writer, 200, response)
}
