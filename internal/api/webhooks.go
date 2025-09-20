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
	"github.com/google/uuid"
)

func (cfg *ApiConfig) HandlerWebhooks(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Event string `json:"event"`
		Data  struct {
			UserID uuid.UUID `json:"user_id"`
		} `json:"data"`
	}

	apiKey, err := auth.GetApiKey(r.Header)
	if err != nil {
		resError(w, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	if apiKey != cfg.PolkaKey {
		resError(w, http.StatusUnauthorized, fmt.Sprintf("Invalid api key: '%s'", apiKey), nil)
		return
	}

	decoder := json.NewDecoder(r.Body)

	params := parameters{}

	if err := decoder.Decode(&params); err != nil {
		log.Print("error decoding parameters")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	switch params.Event {
	case "user.upgraded":
		_, err := cfg.Db.UpdateUserPremiumStatus(r.Context(), database.UpdateUserPremiumStatusParams{
			UpdatedAt:   time.Now().UTC(),
			IsChirpyRed: true,
			ID:          params.Data.UserID,
		})
		if err != nil {
			if strings.Contains(err.Error(), "no rows in result set") {
				resError(w, http.StatusNotFound, fmt.Sprintf("User with id: %v not found", params.Data.UserID), nil)
				return
			}

			log.Print("error upgrading user")
			resError(w, http.StatusInternalServerError, "Something went wrong", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
