package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/repositories"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrPenggunaTidakValid     = errors.New("data pengguna tidak valid")
	ErrUsernameSudahDigunakan = errors.New("username sudah digunakan")
	ErrPenggunaTidakAda       = errors.New("pengguna tidak ditemukan")
	ErrPemilikAktifTerakhir   = errors.New("tidak dapat menonaktifkan pemilik aktif terakhir")
)

type PenggunaService struct {
	repository *repositories.Repository
}

func NewPenggunaService(repository *repositories.Repository) *PenggunaService {
	return &PenggunaService{repository: repository}
}

func (s *PenggunaService) List(ctx context.Context) ([]models.Pengguna, error) {
	return s.repository.ListPengguna(ctx)
}

func (s *PenggunaService) Create(ctx context.Context, request models.PenggunaCreateRequest) (models.Pengguna, error) {
	request.Nama = strings.TrimSpace(request.Nama)
	request.Username = strings.TrimSpace(request.Username)
	if !validUserFields(request.Nama, request.Username, request.Peran) ||
		!validPassword(request.Password, false) {
		return models.Pengguna{}, ErrPenggunaTidakValid
	}
	if err := s.ensureUsernameAvailable(ctx, request.Username, 0); err != nil {
		return models.Pengguna{}, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.Pengguna{}, err
	}
	pengguna := models.Pengguna{
		Nama:         request.Nama,
		Username:     request.Username,
		PasswordHash: string(passwordHash),
		Peran:        request.Peran,
		Status:       "aktif",
	}
	if err := s.repository.CreatePengguna(ctx, &pengguna); err != nil {
		return models.Pengguna{}, err
	}
	pengguna.PasswordHash = ""
	return pengguna, nil
}

func (s *PenggunaService) Update(ctx context.Context, id int64, request models.PenggunaUpdateRequest) (models.Pengguna, error) {
	request.Nama = strings.TrimSpace(request.Nama)
	request.Username = strings.TrimSpace(request.Username)
	if id < 1 || !validUserFields(request.Nama, request.Username, request.Peran) ||
		(request.Status != "aktif" && request.Status != "nonaktif") ||
		!validPassword(request.Password, true) {
		return models.Pengguna{}, ErrPenggunaTidakValid
	}

	pengguna, err := s.repository.GetPenggunaByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Pengguna{}, ErrPenggunaTidakAda
	}
	if err != nil {
		return models.Pengguna{}, err
	}
	if err := s.ensureUsernameAvailable(ctx, request.Username, id); err != nil {
		return models.Pengguna{}, err
	}
	if pengguna.Peran == "pemilik" && pengguna.Status == "aktif" &&
		(request.Peran != "pemilik" || request.Status != "aktif") {
		activeOwners, err := s.repository.CountPenggunaPemilikAktif(ctx)
		if err != nil {
			return models.Pengguna{}, err
		}
		if activeOwners <= 1 {
			return models.Pengguna{}, ErrPemilikAktifTerakhir
		}
	}

	pengguna.Nama = request.Nama
	pengguna.Username = request.Username
	pengguna.Peran = request.Peran
	pengguna.Status = request.Status
	if request.Password != "" {
		passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
		if err != nil {
			return models.Pengguna{}, err
		}
		pengguna.PasswordHash = string(passwordHash)
	}
	if err := s.repository.UpdatePengguna(ctx, pengguna); err != nil {
		return models.Pengguna{}, err
	}
	pengguna.PasswordHash = ""
	return pengguna, nil
}

func (s *PenggunaService) ensureUsernameAvailable(ctx context.Context, username string, exceptID int64) error {
	existing, err := s.repository.GetPenggunaByUsername(ctx, username)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if existing.ID != exceptID {
		return ErrUsernameSudahDigunakan
	}
	return nil
}

func validUserFields(name, username, role string) bool {
	if utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 100 ||
		utf8.RuneCountInString(username) < 3 || utf8.RuneCountInString(username) > 50 ||
		(role != "pemilik" && role != "petugas") {
		return false
	}
	for _, character := range username {
		if !unicode.IsLetter(character) && !unicode.IsDigit(character) &&
			character != '.' && character != '_' && character != '-' {
			return false
		}
	}
	return true
}

func validPassword(password string, optional bool) bool {
	if optional && password == "" {
		return true
	}
	return len(password) >= 8 && len(password) <= 72
}
