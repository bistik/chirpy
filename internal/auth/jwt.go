package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var ErrorInvalidHeaderToken = errors.New("Invalid header token")

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	claims := jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(expiresIn)),
		Subject:   userID.String(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(tokenSecret))
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.UUID{}, err
	}
	userId, err := token.Claims.GetSubject()
	if err != nil {
		return uuid.UUID{}, err
	}

	return uuid.Parse(userId)
}

func GetBearerToken(headers http.Header) (string, error) {
	tokenHeader := headers.Get("Authorization")
	if tokenHeader == "" {
		return "", ErrorInvalidHeaderToken
	}
	tokenFields := strings.Fields(tokenHeader)
	if len(tokenFields) != 2 {
		return "", ErrorInvalidHeaderToken
	}
	if strings.ToLower(tokenFields[0]) != "bearer" {
		return "", ErrorInvalidHeaderToken
	}
	return tokenFields[1], nil
}

func MakeRefreshToken() string {
	data := make([]byte, 32)
	_, err := rand.Read(data)
	if err != nil {
		log.Fatalf("%v", err)
	}
	return hex.EncodeToString(data)
}
