package handlers

import (
	"net/http"

	"pet_store_platform/internal/middleware"
	"pet_store_platform/internal/utils"
)

func (h *HandlerContainer) MeStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteError(w, 401, "unauthorized")
		return
	}

	petCount, _ := h.Pet.CountByOwner(uid)
	favCount, _ := h.FavSvc.Count(uid)
	cartCount, _ := h.CartSvc.Count(uid)
	orderCount, _ := h.OrderSvc.Count(uid)

	utils.WriteJSON(w, 200, map[string]any{
		"petsListed":  petCount,
		"likesTotal":  favCount,
		"cartItems":   cartCount,
		"ordersCount": orderCount,
	})
}
