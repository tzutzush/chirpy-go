package main

import (
	"chirpy/internal/auth"
	"chirpy/internal/database"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerCreateUser(writer http.ResponseWriter, request *http.Request) {
	type body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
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
	user, err := cfg.db.CreateUser(request.Context(), database.CreateUserParams{
		ID:             uuid.New(),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		Email:          data.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		respondWithError(writer, 400, err.Error())
		return
	}
	response := User{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: false,
	}
	respondWithJSON(writer, 201, response)
}
