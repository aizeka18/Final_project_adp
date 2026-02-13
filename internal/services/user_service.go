package services

import (
	"errors"

	"pet_store_platform/internal/models"
	"pet_store_platform/internal/repositories"
	"pet_store_platform/internal/utils"
)

type UserService struct{ repo *repositories.UserRepo }

func NewUserService(repo *repositories.UserRepo) *UserService { return &UserService{repo: repo} }

func (s *UserService) List(limit, offset int) ([]models.User, error) {
	return s.repo.List(limit, offset)
}

func (s *UserService) Get(id int64) (models.User, error) {
	return s.repo.GetByID(id)
}

func (s *UserService) Create(name, email, password, role string) (models.User, error) {
	if err := utils.ValidateName(name); err != nil {
		return models.User{}, err
	}
	if err := utils.ValidateEmail(email); err != nil {
		return models.User{}, err
	}
	if err := utils.ValidatePassword(password); err != nil {
		return models.User{}, err
	}
	if role == "" {
		role = "user"
	}
	if role != "user" && role != "admin" {
		return models.User{}, errors.New("role must be user or admin")
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		return models.User{}, err
	}
	return s.repo.Create(name, email, hash, role)
}

func (s *UserService) Update(id int64, name, email, role *string) (models.User, error) {
	if name != nil {
		if err := utils.ValidateName(*name); err != nil {
			return models.User{}, err
		}
	}
	if email != nil {
		if err := utils.ValidateEmail(*email); err != nil {
			return models.User{}, err
		}
	}
	if role != nil && *role != "user" && *role != "admin" {
		return models.User{}, errors.New("role must be user or admin")
	}
	return s.repo.Update(id, name, email, role)
}

func (s *UserService) UpdatePassword(id int64, password string) error {
	if err := utils.ValidatePassword(password); err != nil {
		return err
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		return err
	}
	return s.repo.UpdatePassword(id, hash)
}

func (s *UserService) Delete(id int64) error {
	return s.repo.Delete(id)
}
