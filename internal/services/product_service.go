package services

import (
	"errors"
	"strings"

	"pet_store_platform/internal/models"
	"pet_store_platform/internal/repositories"
	"pet_store_platform/internal/utils"
)

type ProductService struct{ repo *repositories.ProductRepo }

func NewProductService(repo *repositories.ProductRepo) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) Create(p models.Product) (models.Product, error) {
	p.Name = strings.TrimSpace(p.Name)
	p.Category = strings.TrimSpace(p.Category)

	if err := utils.ValidateProductName(p.Name); err != nil {
		return models.Product{}, err
	}
	if err := utils.ValidateProductCategory(p.Category); err != nil {
		return models.Product{}, err
	}
	if p.Price < 0 || p.Price > 5000000 {
		return models.Product{}, errors.New("price out of range")
	}
	if p.Stock < 0 || p.Stock > 100000 {
		return models.Product{}, errors.New("stock out of range")
	}
	if p.ImageURL == "" {
		p.ImageURL = utils.PlaceholderProductImage()
	}
	return s.repo.Create(p)
}

func (s *ProductService) Get(id int64) (models.Product, error) {
	return s.repo.GetByIDWithLikes(id)
}

func (s *ProductService) List(q repositories.ProductQuery) ([]models.Product, error) {
	return s.repo.List(q)
}

func (s *ProductService) Update(id int64, p models.Product) (models.Product, error) {
	if err := utils.ValidateProductName(strings.TrimSpace(p.Name)); err != nil {
		return models.Product{}, err
	}
	if err := utils.ValidateProductCategory(strings.TrimSpace(p.Category)); err != nil {
		return models.Product{}, err
	}
	if p.ImageURL == "" {
		p.ImageURL = utils.PlaceholderProductImage()
	}
	return s.repo.Update(id, p)
}

func (s *ProductService) Delete(id int64) error {
	return s.repo.Delete(id)
}

func (s *ProductService) Categories() ([]string, error) {
	return s.repo.DistinctCategories()
}

func (s *ProductService) View(id int64) error {
	return s.repo.IncrementViews(id)
}
