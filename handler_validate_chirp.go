package main

import (
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strings"
)

type parameters struct {
	Body string `json:"body"`
}

type resData struct {
	CleanedBody string `json:"cleaned_body"`
}

func handlerValidateChirp(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)

	params := parameters{}

	if err := decoder.Decode(&params); err != nil {
		log.Printf("error decoding parameters: %v", err)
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

	resData := resData{
		CleanedBody: cleanText(params.Body, profaneWords),
	}

	resJSON(w, http.StatusOK, resData)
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
