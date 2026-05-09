package auth

import (
	"errors"
	"testing"

	"github.com/alexedwards/argon2id"
)

func TestCheckPasswordHash(t *testing.T) {
	hashedPass, _ := HashPassword("secret")
	hashedPass, err := HashPassword("secret")
	if err != nil {
		t.Fatalf("setup: HashPassword failed: %v", err)
	}
	tests := []struct {
		name  string
		input string
		want  bool
		err   error
	}{
		{
			name:  "correct password",
			input: "secret",
			want:  true,
			err:   nil,
		},
		{
			name:  "uppercase password",
			input: "SECRET",
			want:  false,
			err:   nil,
		},
		{
			name:  "whitespace in password",
			input: "secret   ",
			want:  false,
			err:   nil,
		},
		{
			name:  "wrong password",
			input: "not_matching",
			want:  false,
			err:   nil,
		},
		{
			name:  "empty password",
			input: "",
			want:  false,
			err:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CheckPasswordHash(tt.input, hashedPass)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
			if err != tt.err {
				t.Errorf("got %v, want %v", err, tt.err)
			}
		})
	}

	t.Run("invalid hash", func(t *testing.T) {
		_, err := CheckPasswordHash("secret", "invalid-hash")

		if !errors.Is(err, argon2id.ErrInvalidHash) {
			t.Errorf("got %v, want %v", err, argon2id.ErrInvalidHash)
		}
	})
}

func TestHashPassword(t *testing.T) {
	t.Run("unique hash", func(t *testing.T) {
		hash1, err := HashPassword("secret")
		if err != nil {
			t.Fatalf("setup: HashPassword failed: %v", err)
		}
		hash2, err := HashPassword("secret")
		if err != nil {
			t.Fatalf("setup: HashPassword failed: %v", err)
		}
		if hash1 == hash2 {
			t.Errorf("These should not be the same has: '%v' and '%v'", hash1, hash2)
		}
	})
}
