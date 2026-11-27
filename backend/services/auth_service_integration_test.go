package services

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/GemaSatya/ProjectSimGym/backend/config"
	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/repositories"
	"golang.org/x/crypto/bcrypt"
)

func TestLoginAgainstMySQL(t *testing.T) {
	if os.Getenv("RUN_DB_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_DB_INTEGRATION_TESTS=1 untuk menjalankan pengujian MySQL")
	}

	db, err := config.ConnectDB()
	if err != nil {
		t.Fatalf("connect MySQL: %v", err)
	}
	defer db.Close()

	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback()

	password := "stage3-integration-password"
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	username := fmt.Sprintf("stage3_test_%d", time.Now().UnixNano())
	user := models.Pengguna{
		Nama:         "Pengujian Integrasi",
		Username:     username,
		PasswordHash: string(passwordHash),
		Peran:        "petugas",
		Status:       "aktif",
	}
	repository := repositories.New(tx)
	if err := repository.CreatePengguna(context.Background(), &user); err != nil {
		t.Fatalf("create test user: %v", err)
	}

	service := NewAuthService(repository)
	authenticatedUser, token, err := service.Login(context.Background(), username, password)
	if err != nil {
		t.Fatalf("login using MySQL user: %v", err)
	}
	if token == "" || authenticatedUser.ID != user.ID {
		t.Fatal("login did not return the expected user and session")
	}
}
