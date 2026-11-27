package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"io"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

var ErrInvalidCredentials = errors.New("username atau kata sandi tidak valid")

const SessionDuration = 12 * time.Hour

type UserRepository interface {
	GetPenggunaByUsername(context.Context, string) (models.Pengguna, error)
}

type authSession struct {
	user      models.Pengguna
	expiresAt time.Time
}

type AuthService struct {
	users    UserRepository
	mu       sync.Mutex
	sessions map[[sha256.Size]byte]authSession
}

func NewAuthService(users UserRepository) *AuthService {
	return &AuthService{
		users:    users,
		sessions: make(map[[sha256.Size]byte]authSession),
	}
}

func (s *AuthService) Login(ctx context.Context, username, password string) (models.Pengguna, string, error) {
	if username == "" || password == "" {
		return models.Pengguna{}, "", ErrInvalidCredentials
	}

	user, err := s.users.GetPenggunaByUsername(ctx, username)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Pengguna{}, "", ErrInvalidCredentials
	}
	if err != nil {
		return models.Pengguna{}, "", err
	}
	if user.Status != "aktif" || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return models.Pengguna{}, "", ErrInvalidCredentials
	}

	randomToken := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, randomToken); err != nil {
		return models.Pengguna{}, "", err
	}
	token := base64.RawURLEncoding.EncodeToString(randomToken)
	user.PasswordHash = ""

	now := time.Now()
	s.mu.Lock()
	for key, session := range s.sessions {
		if !session.expiresAt.After(now) {
			delete(s.sessions, key)
		}
	}
	s.sessions[sha256.Sum256([]byte(token))] = authSession{
		user:      user,
		expiresAt: now.Add(SessionDuration),
	}
	s.mu.Unlock()

	return user, token, nil
}

func (s *AuthService) Authenticate(token string) (models.Pengguna, bool) {
	if token == "" {
		return models.Pengguna{}, false
	}

	key := sha256.Sum256([]byte(token))
	s.mu.Lock()
	defer s.mu.Unlock()

	session, ok := s.sessions[key]
	if !ok {
		return models.Pengguna{}, false
	}
	if !session.expiresAt.After(time.Now()) {
		delete(s.sessions, key)
		return models.Pengguna{}, false
	}
	return session.user, true
}

func (s *AuthService) Logout(token string) {
	if token == "" {
		return
	}

	s.mu.Lock()
	delete(s.sessions, sha256.Sum256([]byte(token)))
	s.mu.Unlock()
}

func (s *AuthService) InvalidateUserSessions(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for key, session := range s.sessions {
		if session.user.ID == userID {
			delete(s.sessions, key)
		}
	}
}
