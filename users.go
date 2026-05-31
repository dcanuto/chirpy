package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

func (cfg *apiConfig) createUser(w http.ResponseWriter, r *http.Request) {
	type params struct {
		Email string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	decoded := params{}
	err := decoder.Decode(&decoded)
	if err != nil {
		log.Printf("Error decoding request: %s", err)
		respondWithError(w, 500, err.Error())
	}

	dbUser, err := cfg.databaseQueries.CreateUser(r.Context(), decoded.Email)
	if err != nil {
		log.Printf("Error creating user: %s", err)
		respondWithError(w, 500, err.Error())
	}

	user := User{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Email:     dbUser.Email,
	}
	respondWithJSON(w, 201, user)
}

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}
