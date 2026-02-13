package services

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"pet_store_platform/internal/config"
	"pet_store_platform/internal/models"
	"pet_store_platform/internal/repositories"
	"pet_store_platform/internal/utils"
)

type AuthService struct {
	users *repositories.UserRepo
	cfg   config.Config
}

func NewAuthService(users *repositories.UserRepo, cfg config.Config) *AuthService {
	return &AuthService{users: users, cfg: cfg}
}

func (s *AuthService) Register(name, email, password string) (models.User, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))

	if err := utils.ValidateName(name); err != nil {
		return models.User{}, err
	}
	if err := utils.ValidateEmail(email); err != nil {
		return models.User{}, err
	}
	if err := utils.ValidatePassword(password); err != nil {
		return models.User{}, err
	}

	hash, err := utils.HashPassword(password)
	if err != nil {
		return models.User{}, err
	}

	// first user becomes admin (demo)
	role := "user"
	list, _ := s.users.List(1, 0)
	if len(list) == 0 {
		role = "admin"
	}

	u, err := s.users.Create(name, email, hash, role)
	return u, err
}

// Login returns (user, sessionToken)
func (s *AuthService) Login(email, password string) (models.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	u, err := s.users.GetByEmail(email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, "", errors.New("invalid credentials")
		}
		return models.User{}, "", err
	}
	if err := utils.ComparePassword(u.PasswordHash, password); err != nil {
		return models.User{}, "", errors.New("invalid credentials")
	}

	// token stored in cookie; server resolves token -> userID from session store
	token, err := utils.NewSessionToken(u.ID, time.Now().UTC().Add(14*24*time.Hour))
	if err != nil {
		return models.User{}, "", err
	}

	return u, token, nil
}
