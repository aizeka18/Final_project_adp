package services

import (
	"errors"

	"pet_store_platform/internal/models"
	"pet_store_platform/internal/repositories"
)

type CartService struct {
	cart *repositories.CartRepo
	pets *repositories.PetRepo
	prod *repositories.ProductRepo
}

func NewCartService(cart *repositories.CartRepo, pets *repositories.PetRepo, prod *repositories.ProductRepo) *CartService {
	return &CartService{cart: cart, pets: pets, prod: prod}
}

func (s *CartService) Add(userID int64, typ string, id int64, qty int) (models.CartItem, error) {
	if id <= 0 {
		return models.CartItem{}, errors.New("invalid id")
	}
	switch typ {
	case "pet":
		// ensure exists
		if _, err := s.pets.GetByIDWithLikes(id); err != nil {
			return models.CartItem{}, errors.New("pet not found")
		}
		return s.cart.AddPet(userID, id, qty)
	case "product":
		if _, err := s.prod.GetByIDWithLikes(id); err != nil {
			return models.CartItem{}, errors.New("product not found")
		}
		return s.cart.AddProduct(userID, id, qty)
	default:
		return models.CartItem{}, errors.New("type must be pet or product")
	}
}

func (s *CartService) ListExpanded(userID int64) ([]models.CartItem, int, error) {
	items, err := s.cart.List(userID)
	if err != nil {
		return nil, 0, err
	}
	total := 0

	for i := range items {
		if items[i].PetID != nil {
			p, err := s.pets.GetByIDWithLikes(*items[i].PetID)
			if err == nil {
				items[i].Pet = &p
				total += p.Price * items[i].Quantity
			}
		}
		if items[i].ProductID != nil {
			pr, err := s.prod.GetByIDWithLikes(*items[i].ProductID)
			if err == nil {
				items[i].Product = &pr
				total += pr.Price * items[i].Quantity
			}
		}
	}
	return items, total, nil
}

func (s *CartService) UpdateQty(userID int64, cartItemID int64, qty int) error {
	return s.cart.UpdateQuantity(cartItemID, userID, qty)
}

func (s *CartService) Delete(userID int64, cartItemID int64) error {
	return s.cart.Delete(cartItemID, userID)
}

func (s *CartService) Clear(userID int64) error {
	return s.cart.Clear(userID)
}

func (s *CartService) Count(userID int64) (int, error) {
	return s.cart.Count(userID)
}
