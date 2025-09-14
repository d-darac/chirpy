package api

import (
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strings"
)

func (cfg *ApiConfig) HandlerValidateChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	decoder := json.NewDecoder(r.Body)

	params := parameters{}

	if err := decoder.Decode(&params); err != nil {
		log.Print("error decoding parameters")
		if strings.Contains(err.Error(), "invalid character") {
			resError(w, http.StatusBadRequest, err.Error(), nil)
			return
		}
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	if len(params.Body) > 140 {
		resError(w, http.StatusBadRequest, "Chirp is too long", nil)
		return
	}

	profaneWords := []string{"kerfuffle", "sharbert", "fornax"}

	resJSON(w, http.StatusOK, ValidateChirpResponse{
		CleanedBody: cleanText(params.Body, profaneWords),
	})
}

func cleanText(text string, wordsToMask []string) string {
	words := strings.Split(text, " ")
	for i, word := range words {
		if slices.Contains(wordsToMask, strings.ToLower(word)) {
			words[i] = "****"
		}
	}
	return strings.Join(words, " ")
}
