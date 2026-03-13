package main

import (
	"chirpy/internal/database"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)
import _ "github.com/lib/pq"

type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
	secret         string
	expiresIn      time.Duration
	polkaKey       string
}

type User struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
}

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	secret := os.Getenv("SECRET")
	polkaKey := os.Getenv("POLKA_KEY")
	db, err := sql.Open("postgres", dbURL)
	dbQueries := database.New(db)
	apiCfg := apiConfig{
		fileserverHits: atomic.Int32{},
		db:             dbQueries,
		secret:         secret,
		expiresIn:      1 * time.Hour,
		polkaKey:       polkaKey,
	}
	mux := http.NewServeMux()
	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	mux.Handle("/app/", apiCfg.middlerWareMetricsInc(http.StripPrefix(`/app`, http.FileServer(http.Dir(".")))))
	mux.HandleFunc("GET /api/healthz", apiCfg.handlerHealthz)
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	mux.HandleFunc("POST /api/users", apiCfg.handlerCreateUser)
	mux.HandleFunc("POST /api/login", apiCfg.handlerLogin)
	mux.HandleFunc("POST /api/validate_chirp", apiCfg.handlerValidate)
	mux.HandleFunc("POST /api/chirps", apiCfg.handlerCreateChirp)
	mux.HandleFunc("GET /api/chirps", apiCfg.handlerListAllChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.handlerListChirpById)
	mux.HandleFunc("POST /api/refresh", apiCfg.handlerRefresh)
	mux.HandleFunc("POST /api/revoke", apiCfg.handlerRevoke)
	mux.HandleFunc("PUT /api/users", apiCfg.handlerChangePassword)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", apiCfg.handlerDeleteChirp)
	mux.HandleFunc("POST /api/polka/webhooks", apiCfg.handlerPolkaWebhook)

	err = srv.ListenAndServe()
	if err != nil {
		fmt.Println(err)
	}

}

func (cfg *apiConfig) middlerWareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(writer, request)
	})
}

func (cfg *apiConfig) handlerMetrics(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	writer.WriteHeader(http.StatusOK)
	numberOfHits := cfg.fileserverHits.Load()
	html := fmt.Sprintf(`<html>
		<body>
		<h1>Welcome, Chirpy Admin</h1>
		<p>Chirpy has been visited %d times!</p>
		</body>
		</html>`, numberOfHits)
	_, err := writer.Write([]byte(html))
	if err != nil {
		log.Fatalln(err)
	}

}

func (cfg *apiConfig) handlerReset(writer http.ResponseWriter, request *http.Request) {
	if os.Getenv("PLATFORM") != "dev" {
		respondWithError(writer, 403, errors.New("forbidden").Error())
	}
	err := cfg.db.DeleteAllUsers(request.Context())
	if err != nil {
		respondWithError(writer, 400, err.Error())
	}

}

func (cfg *apiConfig) handlerHealthz(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	writer.WriteHeader(http.StatusOK)
	body, err := json.Marshal("OK")
	if err != nil {
		log.Fatalln(err)
	}
	_, err = writer.Write(body)
	if err != nil {
		log.Fatalln(err)
	}
}

func (cfg *apiConfig) handlerValidate(writer http.ResponseWriter, request *http.Request) {
	type body struct {
		Body string `json:"body"`
	}
	data := body{}
	incomingBody, err := io.ReadAll(request.Body)
	if err != nil {
		respondWithError(writer, 400, "Error reading body")
	}
	err = json.Unmarshal(incomingBody, &data)
	if err != nil {
		respondWithError(writer, 400, "Error unmarshaling data")
	}
	validatedInput := validateInput(data.Body)
	if validatedInput == "" {
		respondWithError(writer, 400, "Chirp is too long")
	} else {
		respondWithJSON(writer, 200, map[string]string{"cleaned_body": validatedInput})
	}
}

func respondWithJSON(writer http.ResponseWriter, code int, payload interface{}) error {
	response, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	writer.Header().Set("Content-Type", "application/json")
	writer.Header().Set("Access-Control-Allow-Origin", "*")
	writer.WriteHeader(code)
	_, err = writer.Write(response)
	if err != nil {
		return err
	}
	return nil
}

func respondWithError(writer http.ResponseWriter, code int, message string) error {
	return respondWithJSON(writer, code, map[string]string{"error": message})
}

func validateInput(input string) string {
	if len(input) > 140 {
		return ""
	}
	profanities := map[string]struct{}{"kerfuffle": {}, "sharbert": {}, "fornax": {}}
	words := strings.Split(input, " ")
	censored := make([]string, len(words))
	for i, word := range words {
		if _, ok := profanities[strings.ToLower(word)]; ok {
			censored[i] = "****"
		} else {
			censored[i] = word
		}
	}
	return strings.Join(censored, " ")
}
