package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetAPIKey(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	if authHeader == "" {
		return "", errors.New("No auth header")
	}

	authHeaderFields := strings.Fields(authHeader)
	if len(authHeaderFields) < 2 || authHeaderFields[0] != "ApiKey" {
		return "", errors.New("malformed authorization header")
	}

	return authHeaderFields[1], nil
}
