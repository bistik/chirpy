package auth

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestValidateJWT(t *testing.T) {
	userID := uuid.New()
	secret := "my-test-secret"

	tokenString, err := MakeJWT(userID, secret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}
	t.Run("valid token", func(t *testing.T) {
		gotID, err := ValidateJWT(tokenString, secret)
		if err != nil {
			t.Fatalf("Validate JWT failed: %v", err)
		}
		if gotID != userID {
			t.Fatalf("got %v, want %v", gotID, userID)
		}
	})

	t.Run("expired token", func(t *testing.T) {
		expiredToken, err := MakeJWT(userID, secret, -1*time.Hour)
		if err != nil {
			t.Fatalf("MakeJWT failed: %v", err)
		}
		_, err = ValidateJWT(expiredToken, secret)
		if !errors.Is(err, jwt.ErrTokenExpired) {
			t.Fatalf("got %v, want %v", err, jwt.ErrTokenExpired)
		}
	})

	t.Run("secret mismatch", func(t *testing.T) {
		_, err = ValidateJWT(tokenString, "wrong-secret")

		if !errors.Is(err, jwt.ErrSignatureInvalid) {
			t.Fatalf("got %v, want %v", err, jwt.ErrSignatureInvalid)
		}
	})
}

func TestGetBearerToken(t *testing.T) {

	t.Run("valid header token", func(t *testing.T) {
		header := http.Header{}
		want := "token-value"
		header.Add("Authorization", "Bearer "+want)
		token, err := GetBearerToken(header)
		if err != nil {
			t.Fatalf("got %v, want %v", err, nil)
		}
		if token != want {
			t.Fatalf("got %v, want %v", token, want)
		}
	})

	t.Run("missing value after bearer", func(t *testing.T) {
		header := http.Header{}
		want := ""
		header.Add("Authorization", "Bearer ")
		token, err := GetBearerToken(header)
		if token != want {
			t.Fatalf("got %v, want %v", token, want)
		}
		if !errors.Is(err, ErrorInvalidHeaderToken) {
			t.Fatalf("got %v, want %v", err, ErrorInvalidHeaderToken)
		}
	})

	t.Run("missing authorization header", func(t *testing.T) {
		header := http.Header{}
		want := ""
		token, err := GetBearerToken(header)
		if token != want {
			t.Fatalf("got %v, want %v", token, want)
		}
		if !errors.Is(err, ErrorInvalidHeaderToken) {
			t.Fatalf("got %v, want %v", err, ErrorInvalidHeaderToken)
		}
	})

	t.Run("prefix is not bearer", func(t *testing.T) {
		header := http.Header{}
		want := ""
		header.Add("Authorization", "Whatever token-value")
		token, err := GetBearerToken(header)
		if token != want {
			t.Fatalf("got %v, want %v", token, want)
		}
		if !errors.Is(err, ErrorInvalidHeaderToken) {
			t.Fatalf("got %v, want %v", err, ErrorInvalidHeaderToken)
		}
	})
}
