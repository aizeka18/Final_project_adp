package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"pet_store_platform/internal/middleware"
	"pet_store_platform/internal/utils"
)

func (h *HandlerContainer) Cart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteError(w, 401, "unauthorized")
		return
	}

	items, total, err := h.CartSvc.ListExpanded(uid)
	if err != nil {
		utils.WriteError(w, 500, "failed to load cart")
		return
	}
	utils.WriteJSON(w, 200, map[string]any{
		"items": items,
		"total": total,
	})
}

func (h *HandlerContainer) CartCount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteJSON(w, 200, map[string]any{"count": 0})
		return
	}
	c, err := h.CartSvc.Count(uid)
	if err != nil {
		utils.WriteError(w, 500, "failed")
		return
	}
	utils.WriteJSON(w, 200, map[string]any{"count": c})
}

func (h *HandlerContainer) CartItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteError(w, 401, "unauthorized")
		return
	}

	var req struct {
		Type     string `json:"type"` // pet/product
		ID       int64  `json:"id"`
		Quantity int    `json:"quantity"`
	}
	if err := utils.ReadJSON(r, &req); err != nil {
		utils.WriteError(w, 400, "invalid json")
		return
	}

	it, err := h.CartSvc.Add(uid, req.Type, req.ID, req.Quantity)
	if err != nil {
		utils.WriteError(w, 400, err.Error())
		return
	}
	count, _ := h.CartSvc.Count(uid)
	utils.WriteJSON(w, 201, map[string]any{"item": it, "count": count})
}

func (h *HandlerContainer) CartItemByID(w http.ResponseWriter, r *http.Request) {
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteError(w, 401, "unauthorized")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/cart/items/")
	idStr = strings.TrimSuffix(idStr, "/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		utils.WriteError(w, 400, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodPut:
		var req struct {
			Quantity int `json:"quantity"`
		}
		if err := utils.ReadJSON(r, &req); err != nil {
			utils.WriteError(w, 400, "invalid json")
			return
		}
		if err := h.CartSvc.UpdateQty(uid, id, req.Quantity); err != nil {
			utils.WriteError(w, 400, err.Error())
			return
		}
		utils.WriteJSON(w, 200, map[string]any{"ok": true})

	case http.MethodDelete:
		if err := h.CartSvc.Delete(uid, id); err != nil {
			utils.WriteError(w, 500, "failed to delete")
			return
		}
		utils.WriteJSON(w, 200, map[string]any{"ok": true})

	default:
		utils.WriteError(w, 405, "method not allowed")
	}
}

func (h *HandlerContainer) CartClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteError(w, 401, "unauthorized")
		return
	}
	if err := h.CartSvc.Clear(uid); err != nil {
		utils.WriteError(w, 500, "failed")
		return
	}
	utils.WriteJSON(w, 200, map[string]any{"ok": true})
}
