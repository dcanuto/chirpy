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

type User struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
}

func (cfg *apiConfig) createUserHandler(w http.ResponseWriter, r *http.Request) {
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
		ID:          dbUser.ID,
		CreatedAt:   dbUser.CreatedAt,
		UpdatedAt:   dbUser.UpdatedAt,
		Email:       dbUser.Email,
		IsChirpyRed: dbUser.IsChirpyRed.Bool,
	}
	respondWithJSON(w, 201, user)
}

func (cfg *apiConfig) userLoginHandler(w http.ResponseWriter, r *http.Request) {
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

	accessToken, err := auth.MakeJWT(dbUser.ID, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, 500, "Error creating token")
		return
	}

	refreshToken := auth.MakeRefreshToken()
	_, err = cfg.databaseQueries.CreateRefreshToken(
		r.Context(),
		database.CreateRefreshTokenParams{
			Token:  refreshToken,
			UserID: dbUser.ID,
		},
	)
	if err != nil {
		respondWithError(w, 500, "Error creating refresh token")
		return
	}

	user := User{
		ID:           dbUser.ID,
		CreatedAt:    dbUser.CreatedAt,
		UpdatedAt:    dbUser.UpdatedAt,
		Email:        dbUser.Email,
		Token:        accessToken,
		RefreshToken: refreshToken,
		IsChirpyRed:  dbUser.IsChirpyRed.Bool,
	}
	respondWithJSON(w, 200, user)
}

func (cfg *apiConfig) updateUserHandler(w http.ResponseWriter, r *http.Request) {
	type params struct {
		Password string `json:"password"`
		Email    string `json:"email"`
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

	hashedPassword, err := auth.HashPassword(decoded.Password)
	if err != nil {
		log.Printf("Error hashing password: %s", err)
		respondWithError(w, 500, err.Error())
		return
	}

	updatedDbUser, err := cfg.databaseQueries.UpdateUser(
		r.Context(),
		database.UpdateUserParams{
			ID:             userId,
			Email:          decoded.Email,
			HashedPassword: hashedPassword,
		},
	)
	if err != nil {
		respondWithError(w, 500, err.Error())
		return
	}

	user := User{
		ID:          updatedDbUser.ID,
		CreatedAt:   updatedDbUser.CreatedAt,
		UpdatedAt:   updatedDbUser.UpdatedAt,
		Email:       updatedDbUser.Email,
		IsChirpyRed: updatedDbUser.IsChirpyRed.Bool,
	}
	respondWithJSON(w, 200, user)
}

func (cfg *apiConfig) refreshAccessTokenHandler(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "Could not retrieve bearer token from header")
		return
	}

	result, err := cfg.databaseQueries.GetUserFromRefreshToken(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, 401, "Unable to fetch refresh token")
	}

	expired := result.ExpiresAt.Before(time.Now())
	revoked := result.RevokedAt.Valid
	if expired || revoked {
		respondWithError(w, 401, "Invalid refresh token, please login again")
	}

	accessToken, err := auth.MakeJWT(result.UserID, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, 500, "Error creating token")
		return
	}

	response := struct {
		Token string `json:"token"`
	}{
		Token: accessToken,
	}
	respondWithJSON(w, 200, response)
}

func (cfg *apiConfig) revokeRefreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "Could not retrieve bearer token from header")
		return
	}

	err = cfg.databaseQueries.RevokeRefreshToken(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, 500, "Could not revoke refresh token")
		return
	}

	w.WriteHeader(204)
}

func (cfg *apiConfig) upgradeUserHandler(w http.ResponseWriter, r *http.Request) {
	type paramsData struct {
		UserId string `json:"user_id"`
	}
	type params struct {
		Event string     `json:"event"`
		Data  paramsData `json:"data"`
	}

	decoder := json.NewDecoder(r.Body)
	decoded := params{}
	err := decoder.Decode(&decoded)
	if err != nil {
		log.Printf("Error decoding request: %s", err)
		w.WriteHeader(500)
		return
	}

	if decoded.Event != "user.upgraded" {
		w.WriteHeader(204)
		return
	}

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil || apiKey != cfg.polkaKey {
		respondWithError(w, 401, "Invalid API key")
	}

	userId, err := uuid.Parse(decoded.Data.UserId)
	if err != nil {
		respondWithError(w, 500, "Could not parse user ID")
	}

	err = cfg.databaseQueries.UpgradeUser(r.Context(), userId)
	if err != nil {
		respondWithError(w, 404, "Could not find user")
	}

	w.WriteHeader(204)
}
