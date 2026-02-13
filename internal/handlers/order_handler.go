package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"pet_store_platform/internal/middleware"
	"pet_store_platform/internal/utils"
)

func (h *HandlerContainer) Orders(w http.ResponseWriter, r *http.Request) {
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteError(w, 401, "unauthorized")
		return
	}

	switch r.Method {
	case http.MethodGet:
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		list, err := h.OrderSvc.List(uid, limit, offset)
		if err != nil {
			utils.WriteError(w, 500, "failed to list orders")
			return
		}
		utils.WriteJSON(w, 200, list)

	case http.MethodPost:
		o, err := h.OrderSvc.CreateFromCart(uid)
		if err != nil {
			utils.WriteError(w, 400, err.Error())
			return
		}
		utils.WriteJSON(w, 201, o)

	default:
		utils.WriteError(w, 405, "method not allowed")
	}
}

func (h *HandlerContainer) OrderByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteError(w, 401, "unauthorized")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/orders/")
	idStr = strings.TrimSuffix(idStr, "/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		utils.WriteError(w, 400, "invalid id")
		return
	}

	o, err := h.OrderSvc.GetExpanded(uid, id)
	if err != nil {
		utils.WriteError(w, 404, "not found")
		return
	}
	utils.WriteJSON(w, 200, o)
}

func (h *HandlerContainer) OrderCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteError(w, 401, "unauthorized")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/orders-cancel/")
	idStr = strings.TrimSuffix(idStr, "/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		utils.WriteError(w, 400, "invalid id")
		return
	}
	if err := h.OrderSvc.Cancel(uid, id); err != nil {
		utils.WriteError(w, 400, err.Error())
		return
	}
	utils.WriteJSON(w, 200, map[string]any{"ok": true})
}
