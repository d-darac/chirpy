package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/d-darac/chirpy/internal/auth"
	"github.com/d-darac/chirpy/internal/database"
)

func (cfg *ApiConfig) HandlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(r.Body)

	params := parameters{}

	if err := decoder.Decode(&params); err != nil {
		log.Print("error decoding parameters")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		log.Print("error hashing password")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	user, err := cfg.Db.CreateUser(r.Context(), database.CreateUserParams{
		Email:          params.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		log.Print("error creating user")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	resJSON(w, http.StatusCreated, UserResponse{
		Id:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	})
}

func (cfg *ApiConfig) HandlerUpdateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    *string `json:"email,omitempty"`
		Password *string `json:"password,omitempty"`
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

	decoder := json.NewDecoder(r.Body)

	params := parameters{}

	if err := decoder.Decode(&params); err != nil {
		log.Print("error decoding parameters")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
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

	updateParams := database.UpdateUserParams{
		ID:             userId,
		UpdatedAt:      time.Now().UTC(),
		Email:          user.Email,
		HashedPassword: user.HashedPassword,
	}

	if params.Password != nil {
		hashedPassword, err := auth.HashPassword(*params.Password)
		if err != nil {
			log.Print("error hashing password")
			resError(w, http.StatusInternalServerError, "Something went wrong", err)
			return
		}
		updateParams.HashedPassword = hashedPassword
	}

	if params.Email != nil {
		updateParams.Email = *params.Email
	}

	updatedUser, err := cfg.Db.UpdateUser(r.Context(), updateParams)
	if err != nil {
		log.Print("error updating user")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	resJSON(w, http.StatusOK, UserResponse{
		Id:          updatedUser.ID,
		CreatedAt:   updatedUser.CreatedAt,
		UpdatedAt:   updatedUser.UpdatedAt,
		Email:       updatedUser.Email,
		IsChirpyRed: updatedUser.IsChirpyRed,
	})
}
