package api

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/d-darac/chirpy/internal/auth"
	"github.com/d-darac/chirpy/internal/database"
)

func (cfg *ApiConfig) HandlerLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	type response struct {
		User         UserResponse `json:"user"`
		Token        string       `json:"token"`
		RefreshToken string       `json:"refresh_token"`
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

	jwt, err := auth.MakeJWT(user.ID, cfg.JWTSecret, time.Hour)
	if err != nil {
		log.Print("error making JWT")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}
	rToken, err := auth.MakeRefreshToken()
	if err != nil {
		log.Print("error making refresh token")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	rTokenDB, err := cfg.Db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:  rToken,
		UserID: user.ID,
	})
	if err != nil {
		log.Print("error creating refresh token in DB")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	resJSON(w, http.StatusOK, response{
		User: UserResponse{
			Id:          user.ID,
			CreatedAt:   user.CreatedAt,
			UpdatedAt:   user.UpdatedAt,
			Email:       user.Email,
			IsChirpyRed: user.IsChirpyRed,
		},
		Token:        jwt,
		RefreshToken: rTokenDB.Token,
	})
}

func (cfg *ApiConfig) HandlerRefresh(w http.ResponseWriter, r *http.Request) {
	type response struct {
		Token string `json:"token"`
	}
	rToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		resError(w, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	rTokenDB, err := cfg.Db.GetRefreshToken(r.Context(), rToken)
	if err != nil {
		if strings.Contains(err.Error(), "no rows in result set") {
			resError(w, http.StatusUnauthorized, "Refresh token not found", nil)
			return
		}

		log.Print("error getting refresh token from DB")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	if rTokenDB.RevokedAt.Valid || time.Now().UTC().After(rTokenDB.ExpiresAt) {
		resError(w, http.StatusUnauthorized, "Refresh token invalid or expired", nil)
		return
	}

	jwt, err := auth.MakeJWT(rTokenDB.UserID, cfg.JWTSecret, time.Hour)
	if err != nil {
		log.Print("error making JWT")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	resJSON(w, http.StatusOK, response{
		Token: jwt,
	})
}

func (cfg *ApiConfig) HandlerRevoke(w http.ResponseWriter, r *http.Request) {
	rToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		resError(w, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	currentTime := time.Now().UTC()
	_, err = cfg.Db.UpdateRefreshToken(r.Context(), database.UpdateRefreshTokenParams{
		UpdatedAt: currentTime,
		RevokedAt: sql.NullTime{
			Time:  currentTime,
			Valid: true,
		},
		Token: rToken,
	})
	if err != nil {
		if strings.Contains(err.Error(), "no rows in result set") {
			resError(w, http.StatusUnauthorized, "Refresh token not found", nil)
			return
		}

		log.Print("error updating refresh token in DB")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
