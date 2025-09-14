package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type UserResponse struct {
	Id        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

type ValidateChirpResponse struct {
	CleanedBody string `json:"cleaned_body"`
}

type ErrResponse struct {
	Error string `json:"error"`
}

func resError(w http.ResponseWriter, code int, msg string, err error) {
	if err != nil {
		log.Println(err)
	}

	if code >= http.StatusInternalServerError {
		log.Printf("responding with 5xx error: %v", msg)
	}

	resJSON(w, code, ErrResponse{
		Error: msg,
	})
}

func resJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("error marshalling JSON: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(code)
	w.Write([]byte(data))
}
