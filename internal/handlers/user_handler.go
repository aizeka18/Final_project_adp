package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"pet_store_platform/internal/middleware"
	"pet_store_platform/internal/utils"
)

func isAdmin(role string) bool { return role == "admin" }

func (h *HandlerContainer) Users(w http.ResponseWriter, r *http.Request) {
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteError(w, 401, "unauthorized")
		return
	}
	me, err := h.User.Get(uid)
	if err != nil {
		utils.WriteError(w, 500, "failed to load user")
		return
	}

	switch r.Method {
	case http.MethodGet:
		if !isAdmin(me.Role) {
			utils.WriteError(w, 403, "forbidden")
			return
		}
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		list, err := h.User.List(limit, offset)
		if err != nil {
			utils.WriteError(w, 500, "failed to list users")
			return
		}
		utils.WriteJSON(w, 200, list)

	case http.MethodPost:
		if !isAdmin(me.Role) {
			utils.WriteError(w, 403, "forbidden")
			return
		}
		var req struct {
			Name     string `json:"name"`
			Email    string `json:"email"`
			Password string `json:"password"`
			Role     string `json:"role"`
		}
		if err := utils.ReadJSON(r, &req); err != nil {
			utils.WriteError(w, 400, "invalid json")
			return
		}
		u, err := h.User.Create(req.Name, req.Email, req.Password, req.Role)
		if err != nil {
			utils.WriteError(w, 400, err.Error())
			return
		}
		utils.WriteJSON(w, 201, u)

	default:
		utils.WriteError(w, 405, "method not allowed")
	}
}

func (h *HandlerContainer) UserByID(w http.ResponseWriter, r *http.Request) {
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteError(w, 401, "unauthorized")
		return
	}
	me, err := h.User.Get(uid)
	if err != nil {
		utils.WriteError(w, 500, "failed to load user")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		utils.WriteError(w, 400, "invalid id")
		return
	}

	allowed := (uid == id) || isAdmin(me.Role)
	if !allowed {
		utils.WriteError(w, 403, "forbidden")
		return
	}

	switch r.Method {
	case http.MethodGet:
		u, err := h.User.Get(id)
		if err != nil {
			utils.WriteError(w, 404, "not found")
			return
		}
		utils.WriteJSON(w, 200, u)

	case http.MethodPut:
		var req struct {
			Name  *string `json:"name"`
			Email *string `json:"email"`
			Role  *string `json:"role"`
		}
		if err := utils.ReadJSON(r, &req); err != nil {
			utils.WriteError(w, 400, "invalid json")
			return
		}
		if req.Role != nil && !isAdmin(me.Role) {
			utils.WriteError(w, 403, "only admin can change role")
			return
		}
		u, err := h.User.Update(id, req.Name, req.Email, req.Role)
		if err != nil {
			utils.WriteError(w, 400, err.Error())
			return
		}
		utils.WriteJSON(w, 200, u)

	case http.MethodDelete:
		if err := h.User.Delete(id); err != nil {
			utils.WriteError(w, 500, "failed to delete")
			return
		}
		utils.WriteJSON(w, 200, map[string]any{"ok": true})

	default:
		utils.WriteError(w, 405, "method not allowed")
	}
}

func (h *HandlerContainer) UserPasswordByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteError(w, 401, "unauthorized")
		return
	}
	me, err := h.User.Get(uid)
	if err != nil {
		utils.WriteError(w, 500, "failed to load user")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/users-password/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		utils.WriteError(w, 400, "invalid id")
		return
	}

	if uid != id && !isAdmin(me.Role) {
		utils.WriteError(w, 403, "forbidden")
		return
	}

	var req struct {
		Password string `json:"password"`
	}
	if err := utils.ReadJSON(r, &req); err != nil {
		utils.WriteError(w, 400, "invalid json")
		return
	}
	if err := h.User.UpdatePassword(id, req.Password); err != nil {
		utils.WriteError(w, 400, err.Error())
		return
	}
	utils.WriteJSON(w, 200, map[string]any{"ok": true})
}
