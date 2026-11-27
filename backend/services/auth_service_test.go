package services

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"golang.org/x/crypto/bcrypt"
)

type fakeUserRepository struct {
	user models.Pengguna
	err  error
}

func (r fakeUserRepository) GetPenggunaByUsername(context.Context, string) (models.Pengguna, error) {
	return r.user, r.err
}

func TestLoginCreatesAndRevokesSession(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password-test"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	service := NewAuthService(fakeUserRepository{
		user: models.Pengguna{
			ID:           7,
			Nama:         "Petugas",
			Username:     "petugas",
			PasswordHash: string(passwordHash),
			Peran:        "petugas",
			Status:       "aktif",
		},
	})

	user, token, err := service.Login(context.Background(), "petugas", "password-test")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if token == "" || user.ID != 7 || user.PasswordHash != "" {
		t.Fatalf("login returned unsafe or incomplete result: user=%+v token_present=%t", user, token != "")
	}

	authenticatedUser, ok := service.Authenticate(token)
	if !ok || authenticatedUser.ID != user.ID {
		t.Fatal("valid session was not authenticated")
	}

	service.Logout(token)
	if _, ok := service.Authenticate(token); ok {
		t.Fatal("logged-out session is still valid")
	}
}

func TestLoginRejectsInvalidOrInactiveAccounts(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password-test"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	tests := []struct {
		name string
		repo fakeUserRepository
		pass string
	}{
		{
			name: "password salah",
			repo: fakeUserRepository{user: models.Pengguna{PasswordHash: string(passwordHash), Status: "aktif"}},
			pass: "salah",
		},
		{
			name: "akun nonaktif",
			repo: fakeUserRepository{user: models.Pengguna{PasswordHash: string(passwordHash), Status: "nonaktif"}},
			pass: "password-test",
		},
		{
			name: "akun tidak ditemukan",
			repo: fakeUserRepository{err: sql.ErrNoRows},
			pass: "password-test",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := NewAuthService(test.repo)
			_, _, err := service.Login(context.Background(), "petugas", test.pass)
			if !errors.Is(err, ErrInvalidCredentials) {
				t.Fatalf("expected generic invalid credentials error, got %v", err)
			}
		})
	}
}
