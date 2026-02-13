package handlers

import (
	"net/http"
	"time"

	"pet_store_platform/internal/middleware"
	"pet_store_platform/internal/utils"
)

type registerReq struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *HandlerContainer) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	var req registerReq
	if err := utils.ReadJSON(r, &req); err != nil {
		utils.WriteError(w, 400, "invalid json")
		return
	}
	u, err := h.Auth.Register(req.Name, req.Email, req.Password)
	if err != nil {
		utils.WriteError(w, 400, err.Error())
		return
	}
	utils.WriteJSON(w, 201, u)
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *HandlerContainer) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	var req loginReq
	if err := utils.ReadJSON(r, &req); err != nil {
		utils.WriteError(w, 400, "invalid json")
		return
	}
	u, token, err := h.Auth.Login(req.Email, req.Password)
	if err != nil {
		utils.WriteError(w, 401, err.Error())
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     h.Cfg.SessionName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.Cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(14 * 24 * time.Hour),
	})

	utils.WriteJSON(w, 200, map[string]any{"user": u})
}

func (h *HandlerContainer) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     h.Cfg.SessionName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.Cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
	})
	utils.WriteJSON(w, 200, map[string]any{"ok": true})
}

func (h *HandlerContainer) Me(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteJSON(w, 200, map[string]any{"user": nil})
		return
	}

	u, err := h.User.Get(uid)
	if err != nil {
		utils.WriteError(w, 500, "failed to load user")
		return
	}

	petCount, _ := h.Pet.CountByOwner(uid)
	favCount, _ := h.FavSvc.Count(uid)
	cartCount, _ := h.CartSvc.Count(uid)
	orderCount, _ := h.OrderSvc.Count(uid)

	utils.WriteJSON(w, 200, map[string]any{
		"user": u,
		"stats": map[string]any{
			"addedPets": petCount,
			"likes":     favCount,
			"cart":      cartCount,
			"orders":    orderCount,
		},
	})
}
