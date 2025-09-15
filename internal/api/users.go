package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/d-darac/chirpy/internal/auth"
	"github.com/d-darac/chirpy/internal/database"
)

func (cfg *ApiConfig) HandlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	type response struct {
		User UserResponse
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

	resJSON(w, http.StatusCreated, response{
		User: UserResponse{
			Id:        user.ID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
			Email:     user.Email,
		},
	})
}
