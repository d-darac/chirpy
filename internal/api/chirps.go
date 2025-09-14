package api

import (
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/d-darac/chirpy/internal/database"
	"github.com/google/uuid"
)

func (cfg *ApiConfig) HandlerCreateChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body   string    `json:"body"`
		UserId uuid.UUID `json:"user_id"`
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

	chirp, err := cfg.Db.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   params.Body,
		UserID: params.UserId,
	})
	if err != nil {
		log.Print("error creating chirp")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
	}

	resJSON(w, http.StatusCreated, ChirpResponse{
		Id:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      cleanText(params.Body, profaneWords),
		UserId:    chirp.UserID,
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
