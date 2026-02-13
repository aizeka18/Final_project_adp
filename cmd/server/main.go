package main

import (
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq"

	"pet_store_platform/internal/config"
	"pet_store_platform/internal/db"
	"pet_store_platform/internal/handlers"
	"pet_store_platform/internal/middleware"
	"pet_store_platform/internal/repositories"
	"pet_store_platform/internal/services"
)

func main() {
	cfg := config.Load()

	database, err := db.New(cfg)
	if err != nil {
		log.Fatalf("db connect error: %v", err)
	}
	defer database.Close()

	// Repositories
	userRepo := repositories.NewUserRepo(database)
	petRepo := repositories.NewPetRepo(database)
	productRepo := repositories.NewProductRepo(database)
	favRepo := repositories.NewFavoriteRepo(database)
	cartRepo := repositories.NewCartRepo(database)
	orderRepo := repositories.NewOrderRepo(database)

	// Services
	authSvc := services.NewAuthService(userRepo, cfg)
	userSvc := services.NewUserService(userRepo)
	petSvc := services.NewPetService(petRepo)
	productSvc := services.NewProductService(productRepo)
	favSvc := services.NewFavoriteService(favRepo)
	cartSvc := services.NewCartService(cartRepo, petRepo, productRepo)
	orderSvc := services.NewOrderService(orderRepo, cartRepo, petRepo, productRepo)
	recSvc := services.NewRecommendationService(favRepo, petRepo, productRepo)

	// Handlers
	h := handlers.NewHandlerContainer(
		cfg,
		authSvc, userSvc, petSvc, productSvc,
		favSvc, cartSvc, orderSvc, recSvc,
	)

	mux := handlers.BuildRouter(h)

	var handler http.Handler = mux
	handler = middleware.WithAuthContext(cfg, handler)
	handler = middleware.Logging(handler)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("✅ Pet Store Platform API running on %s", cfg.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
