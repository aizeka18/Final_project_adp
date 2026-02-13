package handlers

import (
	"pet_store_platform/internal/config"
	"pet_store_platform/internal/services"
)

type HandlerContainer struct {
	Cfg config.Config

	Auth *services.AuthService
	User *services.UserService
	Pet  *services.PetService
	Prod *services.ProductService

	FavSvc   *services.FavoriteService
	CartSvc  *services.CartService
	OrderSvc *services.OrderService
	RecSvc   *services.RecommendationService
}

func NewHandlerContainer(
	cfg config.Config,

	auth *services.AuthService,
	user *services.UserService,
	pet *services.PetService,
	prod *services.ProductService,

	fav *services.FavoriteService,
	cart *services.CartService,
	order *services.OrderService,
	rec *services.RecommendationService,
) *HandlerContainer {
	return &HandlerContainer{
		Cfg: cfg,

		Auth: auth,
		User: user,
		Pet:  pet,
		Prod: prod,

		FavSvc:   fav,
		CartSvc:  cart,
		OrderSvc: order,
		RecSvc:   rec,
	}
}
