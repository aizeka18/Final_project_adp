package services

import (
	"pet_store_platform/internal/repositories"
)

type FavoriteService struct{ repo *repositories.FavoriteRepo }

func NewFavoriteService(repo *repositories.FavoriteRepo) *FavoriteService {
	return &FavoriteService{repo: repo}
}

func (s *FavoriteService) TogglePet(userID, petID int64) (bool, error) {
	return s.repo.TogglePet(userID, petID)
}
func (s *FavoriteService) ToggleProduct(userID, productID int64) (bool, error) {
	return s.repo.ToggleProduct(userID, productID)
}
func (s *FavoriteService) List(userID int64, limit, offset int) (any, error) {
	return s.repo.List(userID, limit, offset)
}
func (s *FavoriteService) Count(userID int64) (int, error) {
	return s.repo.Count(userID)
}
func (s *FavoriteService) LikedPetIDs(userID int64) ([]int64, error) {
	return s.repo.UserLikedPetIDs(userID)
}
func (s *FavoriteService) LikedProductIDs(userID int64) ([]int64, error) {
	return s.repo.UserLikedProductIDs(userID)
}
