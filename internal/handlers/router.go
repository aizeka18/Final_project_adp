package handlers

import (
	"net/http"
	"strings"

	"pet_store_platform/internal/middleware"
	"pet_store_platform/internal/utils"
)

func BuildRouter(h *HandlerContainer) *http.ServeMux {
	mux := http.NewServeMux()

	// --- Static files from ./web ---
	fs := http.FileServer(http.Dir("web"))
	mux.Handle("/style.css", fs)
	mux.Handle("/favicon.ico", fs)
	mux.Handle("/assets/", fs)

	// --- SPA shell ---
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			utils.WriteError(w, 404, "not found")
			return
		}
		// serve real files if requested
		if strings.Contains(r.URL.Path, ".") {
			fs.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, "web/index.html")
	})

	// --- Health ---
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		utils.WriteJSON(w, 200, map[string]any{"ok": true})
	})

	// --- Auth (public) ---
	mux.HandleFunc("/api/auth/register", h.Register)
	mux.HandleFunc("/api/auth/login", h.Login)
	mux.HandleFunc("/api/auth/logout", h.Logout)
	mux.HandleFunc("/api/auth/me", h.Me)

	// --- Users (protected) ---
	mux.Handle("/api/users", middleware.RequireAuth(h.Cfg, http.HandlerFunc(h.Users)))
	mux.Handle("/api/users/", middleware.RequireAuth(h.Cfg, http.HandlerFunc(h.UserByID)))

	// --- Pets (public list/details; create/edit/delete may be protected inside handler or you can protect here) ---
	mux.HandleFunc("/api/pets", h.Pets)
	mux.HandleFunc("/api/pets/", h.PetByID)

	// --- Products ---
	mux.HandleFunc("/api/products", h.Products)
	mux.HandleFunc("/api/products/", h.ProductByID)

	// --- Favorites (protected) ---
	mux.Handle("/api/favorites", middleware.RequireAuth(h.Cfg, http.HandlerFunc(h.Favorites)))
	mux.HandleFunc("/api/favorites/count", h.FavoritesCount) // можно оставить public (вернёт 0 если не залогинен)
	mux.Handle("/api/favorites/toggle", middleware.RequireAuth(h.Cfg, http.HandlerFunc(h.FavoritesToggle)))

	// --- Cart (protected) ---
	mux.Handle("/api/cart", middleware.RequireAuth(h.Cfg, http.HandlerFunc(h.Cart)))
	mux.HandleFunc("/api/cart/count", h.CartCount)
	mux.Handle("/api/cart/items", middleware.RequireAuth(h.Cfg, http.HandlerFunc(h.CartItems)))
	mux.Handle("/api/cart/items/", middleware.RequireAuth(h.Cfg, http.HandlerFunc(h.CartItemByID)))
	mux.Handle("/api/cart/clear", middleware.RequireAuth(h.Cfg, http.HandlerFunc(h.CartClear)))

	// --- Orders (protected) ---
	mux.Handle("/api/orders", middleware.RequireAuth(h.Cfg, http.HandlerFunc(h.Orders)))
	mux.Handle("/api/orders/", middleware.RequireAuth(h.Cfg, http.HandlerFunc(h.OrderByID)))
	mux.Handle("/api/orders-cancel/", middleware.RequireAuth(h.Cfg, http.HandlerFunc(h.OrderCancel)))

	// --- Recommendations (protected) ---
	mux.Handle("/api/recommendations", middleware.RequireAuth(h.Cfg, http.HandlerFunc(h.Recommendations)))

	return mux
}
