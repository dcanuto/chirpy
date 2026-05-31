package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"
)

func validateChirpHandler(w http.ResponseWriter, r *http.Request) {
	type chirp struct {
		Body string `json:"body"`
	}

	decoder := json.NewDecoder(r.Body)
	decoded := chirp{}
	err := decoder.Decode(&decoded)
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

	resp := struct {
		CleanedBody string `json:"cleaned_body"`
	}{CleanedBody: strings.Join(words, " ")}
	respondWithJSON(w, 200, resp)
}
