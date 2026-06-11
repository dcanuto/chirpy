package main

import (
	"fmt"
	"log"
	"net/http"
)

func (cfg *apiConfig) displayHitsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "<html> <body> <h1>Welcome, Chirpy Admin</h1> <p>Chirpy has been visited %d times!</p> </body> </html>", cfg.fileserverHits.Load())
}

func (cfg *apiConfig) resetHitsHandler(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("Can only reset on \"dev\" platform."))
		return
	}
	err := cfg.databaseQueries.ResetUsers(r.Context())
	if err != nil {
		log.Printf("Error resetting database: %s", err)
		respondWithError(w, 500, err.Error())
		return
	}
	cfg.fileserverHits.Store(0)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hits reset to zero."))
}
