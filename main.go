package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/dcanuto/chirpy/internal/database"

	"github.com/joho/godotenv"

	_ "github.com/lib/pq"
)

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Printf("Error opening database: %s", err)
		return
	}
	dbQueries := database.New(db)
	platform := os.Getenv("PLATFORM")
	jwtSecret := os.Getenv("JWT_SECRET")
	polkaKey := os.Getenv("POLKA_KEY")
	apiCfg := apiConfig{
		databaseQueries: dbQueries,
		platform:        platform,
		jwtSecret:       jwtSecret,
		polkaKey:        polkaKey,
	}

	serveMux := http.NewServeMux()
	fsHandler := http.StripPrefix("/app", http.FileServer(http.Dir(".")))
	serveMux.Handle("/app/", apiCfg.middlewareMetricsInc(fsHandler))
	serveMux.HandleFunc("GET /api/healthz", readinessHandler)
	serveMux.HandleFunc("POST /api/chirps", apiCfg.createChirpHandler)
	serveMux.HandleFunc("GET /api/chirps", apiCfg.getChirpsHandler)
	serveMux.HandleFunc("GET /api/chirps/{id}", apiCfg.getChirpHandler)
	serveMux.HandleFunc("DELETE /api/chirps/{id}", apiCfg.deleteChirpHandler)
	serveMux.HandleFunc("POST /api/users", apiCfg.createUserHandler)
	serveMux.HandleFunc("POST /api/login", apiCfg.userLoginHandler)
	serveMux.HandleFunc("POST /api/refresh", apiCfg.refreshAccessTokenHandler)
	serveMux.HandleFunc("POST /api/revoke", apiCfg.revokeRefreshTokenHandler)
	serveMux.HandleFunc("PUT /api/users", apiCfg.updateUserHandler)
	serveMux.HandleFunc("GET /admin/metrics", apiCfg.displayHitsHandler)
	serveMux.HandleFunc("POST /admin/reset", apiCfg.resetHitsHandler)
	serveMux.HandleFunc("POST /api/polka/webhooks", apiCfg.upgradeUserHandler)

	server := http.Server{
		Addr:    ":8080",
		Handler: serveMux,
	}
	server.ListenAndServe()
}

type apiConfig struct {
	fileserverHits  atomic.Int32
	databaseQueries *database.Queries
	platform        string
	jwtSecret       string
	polkaKey        string
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}
