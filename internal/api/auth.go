package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/d-darac/chirpy/internal/auth"
)

func (cfg *ApiConfig) HandlerLogin(w http.ResponseWriter, r *http.Request) {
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

	user, err := cfg.Db.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		resError(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}

	if err := auth.CheckPasswordHash(params.Password, user.HashedPassword); err != nil {
		resError(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}

	resJSON(w, http.StatusOK, UserResponse{
		Id:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	})
}
