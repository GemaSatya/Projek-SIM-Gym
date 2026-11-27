package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/GemaSatya/ProjectSimGym/backend/config"
	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/repositories"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	nama := flag.String("nama", "", "nama pengguna")
	username := flag.String("username", "", "username login")
	peran := flag.String("peran", "", "peran: petugas atau pemilik")
	flag.Parse()

	if strings.TrimSpace(*nama) == "" || strings.TrimSpace(*username) == "" {
		return errors.New("gunakan -nama, -username, dan -peran")
	}
	if *peran != "petugas" && *peran != "pemilik" {
		return errors.New("-peran harus petugas atau pemilik")
	}

	password, err := readPassword("Kata sandi: ")
	if err != nil {
		return fmt.Errorf("membaca kata sandi: %w", err)
	}
	confirmation, err := readPassword("Ulangi kata sandi: ")
	if err != nil {
		return fmt.Errorf("membaca konfirmasi kata sandi: %w", err)
	}
	if len(password) == 0 || string(password) != string(confirmation) {
		return errors.New("kata sandi kosong atau konfirmasi tidak cocok")
	}

	passwordHash, err := bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("membuat hash kata sandi: %w", err)
	}

	db, err := config.ConnectDB()
	if err != nil {
		return fmt.Errorf("menghubungkan ke database: %w", err)
	}
	defer db.Close()

	pengguna := models.Pengguna{
		Nama:         strings.TrimSpace(*nama),
		Username:     strings.TrimSpace(*username),
		PasswordHash: string(passwordHash),
		Peran:        *peran,
		Status:       "aktif",
	}
	if err := repositories.New(db).CreatePengguna(context.Background(), &pengguna); err != nil {
		return fmt.Errorf("membuat pengguna: %w", err)
	}

	fmt.Printf("Pengguna %q berhasil dibuat dengan ID %d.\n", pengguna.Username, pengguna.ID)
	return nil
}

func readPassword(prompt string) ([]byte, error) {
	fmt.Fprint(os.Stderr, prompt)
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	return password, err
}
