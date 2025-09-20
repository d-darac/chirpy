package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
)

func GetBearerToken(headers http.Header) (string, error) {
	headerValue := headers.Get("Authorization")
	if len(headerValue) == 0 {
		return "", errors.New("missing 'Authorization' header")
	}

	if !strings.Contains(headerValue, "Bearer ") {
		return "", errors.New("invalid value in Authorization header; missing 'Bearer' prefix; (e.g. Bearer TOKEN_STRING)")
	}

	split := strings.Split(headerValue, "Bearer ")
	if len(split) < 2 {
		return "", errors.New("invalid value in Authorization header; missing token; (e.g. Bearer TOKEN_STRING)")
	}

	return split[1], nil
}

func MakeRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func GetApiKey(headers http.Header) (string, error) {
	headerValue := headers.Get("Authorization")
	if len(headerValue) == 0 {
		return "", errors.New("missing 'Authorization' header")
	}

	if !strings.Contains(headerValue, "ApiKey ") {
		return "", errors.New("invalid value in Authorization header; missing 'ApiKey' prefix; (e.g. ApiKey KEY_STRING)")
	}

	split := strings.Split(headerValue, "ApiKey ")
	if len(split) < 2 {
		return "", errors.New("invalid value in Authorization header; missing api key; (e.g. ApiKey KEY_STRING)")
	}

	return split[1], nil
}
