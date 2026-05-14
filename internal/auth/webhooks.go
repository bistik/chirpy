package auth

import (
	"fmt"
	"net/http"
	"strings"
)

func GetAPIKey(headers http.Header) (string, error) {
	apiKey := strings.Fields(headers.Get("Authorization"))

	if len(apiKey) != 2 {
		return "", fmt.Errorf("Invalid API Key authorization header")
	}

	return apiKey[1], nil
}
