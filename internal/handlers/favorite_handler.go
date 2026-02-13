package handlers

import (
	"net/http"
	"strconv"

	"pet_store_platform/internal/middleware"
	"pet_store_platform/internal/utils"
)

type FavoriteItemDTO struct {
	Kind string `json:"kind"` // "pet" | "product"

	// common
	ID       int64  `json:"id"`
	OwnerID  int64  `json:"ownerId"`
	Price    int    `json:"price"`
	ImageURL string `json:"imageUrl"`

	// pet fields
	Name      string `json:"name,omitempty"`
	Breed     string `json:"breed,omitempty"`
	AgeMonths int    `json:"ageMonths,omitempty"`
	Status    string `json:"status,omitempty"`

	// product fields
	Title    string `json:"title,omitempty"`
	Category string `json:"category,omitempty"`
	Stock    int    `json:"stock,omitempty"`
}

func (h *HandlerContainer) Favorites(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteError(w, 401, "unauthorized")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	list, err := h.FavSvc.List(uid, limit, offset)
	if err != nil {
		utils.WriteError(w, 500, "failed to list favorites")
		return
	}
	utils.WriteJSON(w, 200, list)
}

func (h *HandlerContainer) FavoritesCount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteJSON(w, 200, map[string]any{"count": 0})
		return
	}
	c, err := h.FavSvc.Count(uid)
	if err != nil {
		utils.WriteError(w, 500, "failed")
		return
	}
	utils.WriteJSON(w, 200, map[string]any{"count": c})
}

type toggleReq struct {
	Type string `json:"type"` // pet/product
	ID   int64  `json:"id"`
}

func (h *HandlerContainer) FavoritesToggle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteError(w, 401, "unauthorized")
		return
	}
	var req toggleReq
	if err := utils.ReadJSON(r, &req); err != nil {
		utils.WriteError(w, 400, "invalid json")
		return
	}
	if req.ID <= 0 {
		utils.WriteError(w, 400, "invalid id")
		return
	}

	var liked bool
	var err error
	if req.Type == "pet" {
		liked, err = h.FavSvc.TogglePet(uid, req.ID)
	} else if req.Type == "product" {
		liked, err = h.FavSvc.ToggleProduct(uid, req.ID)
	} else {
		utils.WriteError(w, 400, "type must be pet or product")
		return
	}

	if err != nil {
		utils.WriteError(w, 500, "failed to toggle")
		return
	}
	count, _ := h.FavSvc.Count(uid)
	utils.WriteJSON(w, 200, map[string]any{"liked": liked, "count": count})
}
