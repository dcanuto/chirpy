package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/dcanuto/chirpy/internal/auth"
	"github.com/dcanuto/chirpy/internal/database"
)

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func (cfg *apiConfig) createChirpHandler(w http.ResponseWriter, r *http.Request) {
	type params struct {
		Body string `json:"body"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "Could not retrieve bearer token from header")
		return
	}

	userId, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, 401, "Invalid token")
		return
	}

	decoder := json.NewDecoder(r.Body)
	decoded := params{}
	err = decoder.Decode(&decoded)
	if err != nil {
		log.Printf("Error decoding request: %s", err)
		w.WriteHeader(500)
		return
	}

	if utf8.RuneCountInString(decoded.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	words := strings.Split(decoded.Body, " ")
	for idx, word := range words {
		for _, badWord := range []string{"kerfuffle", "sharbert", "fornax"} {
			if strings.ToLower(word) == badWord {
				words[idx] = "****"
			}
		}
	}

	cleanedBody := strings.Join(words, " ")

	dbChirp, err := cfg.databaseQueries.CreateChirp(
		r.Context(), database.CreateChirpParams{Body: cleanedBody, UserID: userId},
	)
	if err != nil {
		respondWithError(w, 500, "Error creating chirp")
		return
	}

	chirp := Chirp{
		ID:        dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body:      dbChirp.Body,
		UserID:    dbChirp.UserID,
	}
	respondWithJSON(w, 201, chirp)
}

func (cfg *apiConfig) getChirpsHandler(w http.ResponseWriter, r *http.Request) {
	queryId := r.URL.Query().Get("author_id")

	var dbChirps []database.Chirp
	var err error
	if queryId != "" {
		userId, err := uuid.Parse(queryId)
		if err != nil {
			respondWithError(w, 404, "Invalid author ID")
			return
		}
		dbChirps, err = cfg.databaseQueries.GetChirpsByAuthor(r.Context(), userId)
	} else {
		dbChirps, err = cfg.databaseQueries.GetChirps(r.Context())
	}

	if err != nil {
		respondWithError(w, 500, "Error getting chirps")
		return
	}

	chirps := []Chirp{}
	for _, dbChirp := range dbChirps {
		chirps = append(chirps, Chirp{
			ID:        dbChirp.ID,
			CreatedAt: dbChirp.CreatedAt,
			UpdatedAt: dbChirp.UpdatedAt,
			Body:      dbChirp.Body,
			UserID:    dbChirp.UserID,
		})
	}

	querySort := r.URL.Query().Get("sort")
	if querySort == "desc" {
		sort.Slice(chirps, func(i, j int) bool { return chirps[i].CreatedAt.After(chirps[j].CreatedAt) })
	}
	respondWithJSON(w, 200, chirps)
}

func (cfg *apiConfig) getChirpHandler(w http.ResponseWriter, r *http.Request) {
	chirpId, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		log.Printf("Error parsing chirp ID: %s", err)
		respondWithError(w, 400, "Unable to parse chirp ID")
		return
	}

	dbChirp, err := cfg.databaseQueries.GetChirp(r.Context(), chirpId)
	if err != nil {
		respondWithError(w, 404, "Error getting chirps")
		return
	}

	chirp := Chirp{
		ID:        dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body:      dbChirp.Body,
		UserID:    dbChirp.UserID,
	}
	respondWithJSON(w, 200, chirp)
}

func (cfg *apiConfig) deleteChirpHandler(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "Could not retrieve bearer token from header")
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, 403, "Invalid token")
		return
	}

	chirpId, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		log.Printf("Error parsing chirp ID: %s", err)
		respondWithError(w, 400, "Unable to parse chirp ID")
		return
	}

	dbChirp, err := cfg.databaseQueries.GetChirp(r.Context(), chirpId)

	if dbChirp.UserID != userID {
		respondWithError(w, 403, "User ID does not match chirp author")
		return
	}

	err = cfg.databaseQueries.DeleteChirp(r.Context(), chirpId)
	if err != nil {
		respondWithError(w, 404, "Chirp not found")
		return
	}

	w.WriteHeader(204)
}
