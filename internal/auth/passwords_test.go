package auth

import (
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "my_password"
	hash, err := HashPassword(password)
	if err != nil {
		t.Errorf(`HashPassword(password) = %q, %v, expected hash, nil`, hash, err)
	}

	result, err := CheckPasswordHash(password, hash)
	if result != true || err != nil {
		t.Errorf(`CheckPasswordHash(password, HashPassword(password)) = %t, %v, expected true, nil`, result, err)
	}
}
