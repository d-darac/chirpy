package auth

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCheckPasswordHash(t *testing.T) {
	password1 := "correctPassword123!"
	password2 := "anotherPassword456!"
	hash1, _ := HashPassword(password1)
	hash2, _ := HashPassword(password2)

	tests := []struct {
		name     string
		password string
		hash     string
		wantErr  bool
	}{
		{
			name:     "Correct password",
			password: password1,
			hash:     hash1,
			wantErr:  false,
		},
		{
			name:     "Incorrect password",
			password: "wrongPassword",
			hash:     hash1,
			wantErr:  true,
		},
		{
			name:     "Password doesn't match different hash",
			password: password1,
			hash:     hash2,
			wantErr:  true,
		},
		{
			name:     "Empty password",
			password: "",
			hash:     hash1,
			wantErr:  true,
		},
		{
			name:     "Invalid hash",
			password: password1,
			hash:     "invalidhash",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckPasswordHash(tt.password, tt.hash)
			if (err != nil) != tt.wantErr {
				t.Errorf("CheckPasswordHash() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateJWT(t *testing.T) {
	secret := "OvLFvyR2tavME9vZaMWT2GoAc2a0rHE7FFtPS7CyAVbFfF3BiZkUaDtTfmSiQthw"
	id := uuid.New()
	JWT, _ := MakeJWT(id, secret, time.Hour)

	tests := []struct {
		name       string
		token      string
		secret     string
		wantUserID uuid.UUID
		wantErr    bool
	}{
		{
			name:       "Valid jwt",
			token:      JWT,
			secret:     secret,
			wantUserID: id,
			wantErr:    false,
		},
		{
			name:       "Invalid jwt",
			token:      "invalid.jwt.string",
			secret:     secret,
			wantUserID: uuid.Nil,
			wantErr:    true,
		},
		{
			name:       "Wrong secret",
			token:      JWT,
			secret:     "wrong_secret",
			wantUserID: uuid.Nil,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotUserID, err := ValidateJWT(tt.token, tt.secret)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateJWT() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotUserID != tt.wantUserID {
				t.Errorf("ValidateJWT() gotUserID = %v, want %v", gotUserID, tt.wantUserID)
			}
		})
	}
}

func TestGetBearerToken(t *testing.T) {
	JWTString := "jwt.token.string"
	header := http.Header{}
	header.Add("Authorization", fmt.Sprintf("Bearer %s", JWTString))

	tests := []struct {
		name          string
		header        http.Header
		wantJWTString string
		wantErr       bool
	}{
		{
			name:          "Valid Authorization header",
			header:        header,
			wantJWTString: JWTString,
			wantErr:       false,
		},
		{
			name:          "Missing Authorization header",
			header:        http.Header{},
			wantJWTString: "",
			wantErr:       true,
		},
		{
			name: "Missing 'Bearer' prefix",
			header: http.Header{
				"Authorization": []string{JWTString},
			},
			wantJWTString: "",
			wantErr:       true,
		},
		{
			name: "Missing token",
			header: http.Header{
				"Authorization": []string{"Bearer"},
			},
			wantJWTString: "",
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotJWTString, err := GetBearerToken(tt.header)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetBearerToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotJWTString != tt.wantJWTString {
				t.Errorf("GetBearerToken() gotJWTString = %v, want %v", gotJWTString, tt.wantJWTString)
			}
		})
	}
}
