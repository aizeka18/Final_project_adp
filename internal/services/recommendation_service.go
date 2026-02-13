package services

import (
	"math/rand"
	"time"

	"pet_store_platform/internal/models"
	"pet_store_platform/internal/repositories"
)

type RecommendationService struct {
	favs     *repositories.FavoriteRepo
	pets     *repositories.PetRepo
	products *repositories.ProductRepo
}

func NewRecommendationService(f *repositories.FavoriteRepo, p *repositories.PetRepo, pr *repositories.ProductRepo) *RecommendationService {
	return &RecommendationService{favs: f, pets: p, products: pr}
}

type Recommendations struct {
	Pets     []models.Pet     `json:"pets"`
	Products []models.Product `json:"products"`
	Reason   string           `json:"reason"`
}

func (s *RecommendationService) Get(userID int64) (Recommendations, error) {
	rand.Seed(time.Now().UnixNano())

	likedPetIDs, err := s.favs.UserLikedPetIDs(userID)
	if err != nil {
		return Recommendations{}, err
	}
	likedProdIDs, err := s.favs.UserLikedProductIDs(userID)
	if err != nil {
		return Recommendations{}, err
	}

	var rec Recommendations

	if len(likedPetIDs) > 0 {
		p, err := s.pets.GetByIDWithLikes(likedPetIDs[rand.Intn(len(likedPetIDs))])
		if err == nil {
			list, err := s.pets.List(repositories.PetQuery{Breed: p.Breed, Status: "Available", Limit: 8, Offset: 0, Sort: "popular"})
			if err == nil {
				rec.Pets = list
				rec.Reason = "Based on pets you liked: similar breed recommendations"
			}
		}
	}

	if len(likedProdIDs) > 0 {
		pr, err := s.products.GetByIDWithLikes(likedProdIDs[rand.Intn(len(likedProdIDs))])
		if err == nil {
			list, err := s.products.List(repositories.ProductQuery{Category: pr.Category, Limit: 8, Offset: 0, Sort: "popular"})
			if err == nil {
				rec.Products = list
				if rec.Reason == "" {
					rec.Reason = "Based on products you liked: similar category recommendations"
				}
			}
		}
	}

	if len(rec.Pets) == 0 {
		list, err := s.pets.List(repositories.PetQuery{Status: "Available", Limit: 8, Offset: 0, Sort: "newest"})
		if err == nil {
			rec.Pets = list
		}
		if rec.Reason == "" {
			rec.Reason = "Fresh picks: available pets"
		}
	}
	if len(rec.Products) == 0 {
		list, err := s.products.List(repositories.ProductQuery{Limit: 8, Offset: 0, Sort: "newest"})
		if err == nil {
			rec.Products = list
		}
	}

	return rec, nil
}
