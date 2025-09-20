package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"slices"
	"sort"
	"strings"

	"github.com/d-darac/chirpy/internal/auth"
	"github.com/d-darac/chirpy/internal/database"
	"github.com/google/uuid"
)

func (cfg *ApiConfig) HandlerCreateChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	jwt, err := auth.GetBearerToken(r.Header)
	if err != nil {
		resError(w, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	userId, err := auth.ValidateJWT(jwt, cfg.JWTSecret)
	if err != nil {
		resError(w, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	user, err := cfg.Db.GetUserById(r.Context(), userId)
	if err != nil {
		if strings.Contains(err.Error(), "no rows in result set") {
			resError(w, http.StatusNotFound, fmt.Sprintf("User with id: %v not found", userId), nil)
			return
		}

		log.Print("error getting user")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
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
		UserID: user.ID,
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

func (cfg *ApiConfig) HandlerGetChirps(w http.ResponseWriter, r *http.Request) {
	type response struct {
		Data []ChirpResponse `json:"data"`
	}

	dbChirps, err := cfg.Db.GetChirps(r.Context())
	if err != nil {
		log.Print("error getting chirps")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
	}

	authorId := uuid.Nil
	authorIdString := r.URL.Query().Get("author_id")

	if authorIdString != "" {
		authorId, err = uuid.Parse(authorIdString)
		if err != nil {
			resError(w, http.StatusBadRequest, "Invaid author ID", err)
			return
		}
	}

	sortDirection := "asc"
	sortDirectionParam := r.URL.Query().Get("sort")

	if strings.ToLower(sortDirectionParam) == "desc" {
		sortDirection = "desc"
	}

	chirps := []ChirpResponse{}

	for _, dbChirp := range dbChirps {
		if authorId != uuid.Nil && dbChirp.UserID != authorId {
			continue
		}

		chirps = append(chirps, ChirpResponse{
			Id:        dbChirp.ID,
			CreatedAt: dbChirp.CreatedAt,
			UpdatedAt: dbChirp.UpdatedAt,
			Body:      dbChirp.Body,
			UserId:    dbChirp.UserID,
		})
	}

	sort.Slice(chirps, func(i, j int) bool {
		if sortDirection == "desc" {
			return chirps[i].CreatedAt.After(chirps[j].CreatedAt)
		}
		return chirps[i].CreatedAt.Before(chirps[j].CreatedAt)
	})

	resJSON(w, http.StatusOK, response{
		Data: chirps,
	})
}

func (cfg *ApiConfig) HandlerGetChirpById(w http.ResponseWriter, r *http.Request) {
	pathParam := r.PathValue("chirpID")
	id, err := uuid.Parse(pathParam)
	if err != nil {
		resError(w, http.StatusBadRequest, "Invalid chirp ID", err)
		return
	}

	chirp, err := cfg.Db.GetChirpById(r.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "no rows in result set") {
			resError(w, http.StatusNotFound, fmt.Sprintf("Chirp with id: %v not found", pathParam), nil)
			return
		}

		log.Print("error getting chirp")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	resJSON(w, http.StatusOK, ChirpResponse{
		Id:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserId:    chirp.UserID,
	})
}

func (cfg *ApiConfig) HandlerDeleteChirp(w http.ResponseWriter, r *http.Request) {
	pathParam := r.PathValue("chirpID")
	chirpID, err := uuid.Parse(pathParam)
	if err != nil {
		resError(w, http.StatusBadRequest, "Invalid ID", err)
		return
	}

	jwt, err := auth.GetBearerToken(r.Header)
	if err != nil {
		resError(w, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	userId, err := auth.ValidateJWT(jwt, cfg.JWTSecret)
	if err != nil {
		resError(w, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	user, err := cfg.Db.GetUserById(r.Context(), userId)
	if err != nil {
		if strings.Contains(err.Error(), "no rows in result set") {
			resError(w, http.StatusNotFound, fmt.Sprintf("User with id: %v not found", userId), nil)
			return
		}

		log.Print("error getting user")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	chirp, err := cfg.Db.GetChirpById(r.Context(), chirpID)
	if err != nil {
		if strings.Contains(err.Error(), "no rows in result set") {
			resError(w, http.StatusNotFound, fmt.Sprintf("Chirp with id: %v not found", pathParam), nil)
			return
		}

		log.Print("error getting chirp")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}
	if chirp.UserID != user.ID {
		resError(w, http.StatusForbidden, fmt.Sprintf("User with id: %v is not the author of chirp with id: %v", user.ID, chirpID), nil)
		return
	}

	if err := cfg.Db.DeleteChirp(r.Context(), chirpID); err != nil {
		if strings.Contains(err.Error(), "no rows in result set") {
			resError(w, http.StatusNotFound, fmt.Sprintf("Chirp with id: %v not found", userId), nil)
			return
		}

		log.Print("error deleting chirp")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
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
