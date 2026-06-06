package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/dcanuto/chirpy/internal/auth"
	"github.com/dcanuto/chirpy/internal/database"
	"github.com/google/uuid"
)

func (cfg *apiConfig) createUser(w http.ResponseWriter, r *http.Request) {
	type params struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(r.Body)
	decoded := params{}
	err := decoder.Decode(&decoded)
	if err != nil {
		log.Printf("Error decoding request: %s", err)
		respondWithError(w, 500, err.Error())
		return
	}

	hashedPassword, err := auth.HashPassword(decoded.Password)
	if err != nil {
		log.Printf("Error hashing password: %s", err)
		respondWithError(w, 500, err.Error())
		return
	}

	dbUser, err := cfg.databaseQueries.CreateUser(
		r.Context(),
		database.CreateUserParams{
			Email: decoded.Email, HashedPassword: hashedPassword,
		},
	)
	if err != nil {
		log.Printf("Error creating user: %s", err)
		respondWithError(w, 500, err.Error())
		return
	}

	user := User{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Email:     dbUser.Email,
	}
	respondWithJSON(w, 201, user)
}

func (cfg *apiConfig) userLogin(w http.ResponseWriter, r *http.Request) {
	type params struct {
		Email            string `json:"email"`
		Password         string `json:"password"`
		ExpiresInSeconds int    `json:"expires_in_seconds,omitempty"`
	}

	decoder := json.NewDecoder(r.Body)
	decoded := params{}
	err := decoder.Decode(&decoded)
	if err != nil {
		log.Printf("Error decoding request: %s", err)
		respondWithError(w, 500, err.Error())
		return
	}
	if decoded.ExpiresInSeconds == 0 || decoded.ExpiresInSeconds > 3600 {
		decoded.ExpiresInSeconds = 3600
	}

	dbUser, err := cfg.databaseQueries.GetUserByEmail(
		r.Context(),
		decoded.Email,
	)
	if err != nil {
		log.Printf("Error getting user by email: %s", err)
		respondWithError(w, 401, "Incorrect email or password")
		return
	}

	passwordMatch, err := auth.CheckPasswordHash(decoded.Password, dbUser.HashedPassword)
	if passwordMatch != true || err != nil {
		log.Printf("Error checking password: %s", err)
		respondWithError(w, 401, "Incorrect email or password")
		return
	}

	token, err := auth.MakeJWT(dbUser.ID, cfg.jwtSecret, time.Duration(decoded.ExpiresInSeconds*int(time.Second)))
	if err != nil {
		respondWithError(w, 500, "Error creating token")
		return
	}

	user := User{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Email:     dbUser.Email,
		Token:     token,
	}
	respondWithJSON(w, 200, user)
}

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Token     string    `json:"token"`
}
