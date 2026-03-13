package main

import (
	"chirpy/internal/auth"
	"encoding/json"
	"io"
	"net/http"

	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerPolkaWebhook(writer http.ResponseWriter, request *http.Request) {
	apiKey, err := auth.GetAPIKey(request.Header)
	if err != nil {
		respondWithError(writer, 401, err.Error())
		return
	}
	if apiKey != cfg.polkaKey {
		respondWithError(writer, 401, "ApiKey mismatch")
		return
	}
	type body struct {
		Event string `json:"event"`
		Data  struct {
			UserID string `json:"user_id"`
		} `json:"data"`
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

	if data.Event != "user.upgraded" {
		respondWithJSON(writer, 204, struct{}{})
		return
	}
	parsedUserID, err := uuid.Parse(data.Data.UserID)
	if err != nil {
		respondWithError(writer, 400, err.Error())
		return
	}
	err = cfg.db.UpgradeUser(request.Context(), parsedUserID)
	if err != nil {
		respondWithError(writer, 404, err.Error())
		return
	}
	respondWithJSON(writer, 204, struct{}{})
}
