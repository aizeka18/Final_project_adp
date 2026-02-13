package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"pet_store_platform/internal/middleware"
	"pet_store_platform/internal/models"
	"pet_store_platform/internal/repositories"
	"pet_store_platform/internal/utils"
)

func (h *HandlerContainer) Products(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		var q repositories.ProductQuery
		q.Search = r.URL.Query().Get("search")
		q.Category = r.URL.Query().Get("category")
		q.Sort = r.URL.Query().Get("sort")
		q.Limit, _ = strconv.Atoi(r.URL.Query().Get("limit"))
		q.Offset, _ = strconv.Atoi(r.URL.Query().Get("offset"))

		if minStr := r.URL.Query().Get("min"); minStr != "" {
			if v, err := strconv.Atoi(minStr); err == nil {
				q.Min = &v
			}
		}
		if maxStr := r.URL.Query().Get("max"); maxStr != "" {
			if v, err := strconv.Atoi(maxStr); err == nil {
				q.Max = &v
			}
		}

		list, err := h.Prod.List(q)
		if err != nil {
			utils.WriteError(w, 500, "failed to list products")
			return
		}
		utils.WriteJSON(w, 200, list)

	case http.MethodPost:
		uid, ok := middleware.GetUserID(r)
		if !ok {
			utils.WriteError(w, 401, "unauthorized")
			return
		}
		var req models.Product
		if err := utils.ReadJSON(r, &req); err != nil {
			utils.WriteError(w, 400, "invalid json")
			return
		}
		req.OwnerID = uid
		created, err := h.Prod.Create(req)
		if err != nil {
			utils.WriteError(w, 400, err.Error())
			return
		}
		utils.WriteJSON(w, 201, created)

	default:
		utils.WriteError(w, 405, "method not allowed")
	}
}

func (h *HandlerContainer) ProductByID(w http.ResponseWriter, r *http.Request) {
	// support /api/products/{id}/view
	path := strings.TrimPrefix(r.URL.Path, "/api/products/")
	if strings.HasSuffix(path, "/view") {
		idStr := strings.TrimSuffix(path, "/view")
		idStr = strings.TrimSuffix(idStr, "/")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil || id <= 0 {
			utils.WriteError(w, 400, "invalid id")
			return
		}
		if r.Method != http.MethodPost {
			utils.WriteError(w, 405, "method not allowed")
			return
		}
		_ = h.Prod.View(id)
		utils.WriteJSON(w, 200, map[string]any{"ok": true})
		return
	}

	idStr := strings.TrimSuffix(path, "/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		utils.WriteError(w, 400, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		p, err := h.Prod.Get(id)
		if err != nil {
			utils.WriteError(w, 404, "not found")
			return
		}
		utils.WriteJSON(w, 200, p)

	case http.MethodPut:
		uid, ok := middleware.GetUserID(r)
		if !ok {
			utils.WriteError(w, 401, "unauthorized")
			return
		}

		// кто делает запрос (чтобы проверить роль)
		me, err := h.User.Get(uid)
		if err != nil {
			utils.WriteError(w, 500, "failed to load user")
			return
		}

		// текущий продукт
		existing, err := h.Prod.Get(id)
		if err != nil {
			utils.WriteError(w, 404, "not found")
			return
		}

		// ✅ владелец или админ
		if existing.OwnerID != uid && me.Role != "admin" {
			utils.WriteError(w, 403, "forbidden")
			return
		}

		var req models.Product
		if err := utils.ReadJSON(r, &req); err != nil {
			utils.WriteError(w, 400, "invalid json")
			return
		}

		// ✅ не даем менять владельца через PUT (и для админа тоже)
		req.OwnerID = existing.OwnerID

		updated, err := h.Prod.Update(id, req)
		if err != nil {
			utils.WriteError(w, 400, err.Error())
			return
		}
		utils.WriteJSON(w, 200, updated)

	case http.MethodDelete:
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

		existing, err := h.Prod.Get(id)
		if err != nil {
			utils.WriteError(w, 404, "not found")
			return
		}

		// ✅ владелец или админ
		if existing.OwnerID != uid && me.Role != "admin" {
			utils.WriteError(w, 403, "forbidden")
			return
		}

		if err := h.Prod.Delete(id); err != nil {
			utils.WriteError(w, 500, "failed to delete")
			return
		}
		utils.WriteJSON(w, 200, map[string]any{"ok": true})

	default:
		utils.WriteError(w, 405, "method not allowed")
	}
}

func (h *HandlerContainer) ProductCategories(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	c, err := h.Prod.Categories()
	if err != nil {
		utils.WriteError(w, 500, "failed")
		return
	}
	utils.WriteJSON(w, 200, c)
}
