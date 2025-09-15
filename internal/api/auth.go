package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/d-darac/chirpy/internal/auth"
)

func (cfg *ApiConfig) HandlerLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email            string `json:"email"`
		Password         string `json:"password"`
		ExpiresInSeconds int    `json:"expires_in_seconds"`
	}

	type response struct {
		User         UserResponse
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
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

	expiresIn := time.Hour

	if params.ExpiresInSeconds > 0 && params.ExpiresInSeconds < 3600 {
		expiresIn = time.Duration(params.ExpiresInSeconds) * time.Second
	}

	jwt, err := auth.MakeJWT(user.ID, cfg.JWTSecret, expiresIn)
	if err != nil {
		log.Print("error making JWT")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	resJSON(w, http.StatusOK, response{
		User: UserResponse{
			Id:        user.ID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
			Email:     user.Email,
		},
		Token: jwt,
	})
}
