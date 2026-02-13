package services

import (
	"errors"
	"strings"

	"pet_store_platform/internal/models"
	"pet_store_platform/internal/repositories"
	"pet_store_platform/internal/utils"
)

type PetService struct{ repo *repositories.PetRepo }

func NewPetService(repo *repositories.PetRepo) *PetService { return &PetService{repo: repo} }

func (s *PetService) Create(p models.Pet) (models.Pet, error) {
	p.Name = strings.TrimSpace(p.Name)
	p.Breed = strings.TrimSpace(p.Breed)
	p.Status = strings.TrimSpace(p.Status)

	if err := utils.ValidatePetName(p.Name); err != nil {
		return models.Pet{}, err
	}
	if err := utils.ValidatePetBreed(p.Breed); err != nil {
		return models.Pet{}, err
	}
	if p.AgeMonths < 0 || p.AgeMonths > 360 {
		return models.Pet{}, errors.New("ageMonths must be between 0 and 360")
	}
	if p.Price < 0 || p.Price > 5000000 {
		return models.Pet{}, errors.New("price out of range")
	}
	if p.Status == "" {
		p.Status = "Available"
	}
	if p.Status != "Available" && p.Status != "Adopted" {
		return models.Pet{}, errors.New("status must be Available or Adopted")
	}
	if p.ImageURL == "" {
		p.ImageURL = utils.PlaceholderPetImage()
	}
	return s.repo.Create(p)
}

func (s *PetService) Get(id int64) (models.Pet, error) {
	return s.repo.GetByIDWithLikes(id)
}

func (s *PetService) List(q repositories.PetQuery) ([]models.Pet, error) {
	return s.repo.List(q)
}

func (s *PetService) Update(id int64, p models.Pet) (models.Pet, error) {
	if err := utils.ValidatePetName(strings.TrimSpace(p.Name)); err != nil {
		return models.Pet{}, err
	}
	if err := utils.ValidatePetBreed(strings.TrimSpace(p.Breed)); err != nil {
		return models.Pet{}, err
	}
	if p.Status != "Available" && p.Status != "Adopted" {
		return models.Pet{}, errors.New("status must be Available or Adopted")
	}
	if p.ImageURL == "" {
		p.ImageURL = utils.PlaceholderPetImage()
	}
	return s.repo.Update(id, p)
}

func (s *PetService) Delete(id int64) error {
	return s.repo.Delete(id)
}

func (s *PetService) Breeds() ([]string, error) {
	return s.repo.DistinctBreeds()
}

func (s *PetService) CountByOwner(ownerID int64) (int, error) {
	return s.repo.CountByOwner(ownerID)
}

func (s *PetService) View(id int64) error {
	return s.repo.IncrementViews(id)
}
