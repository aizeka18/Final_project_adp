package handlers

import (
	"net/http"

	"pet_store_platform/internal/middleware"
	"pet_store_platform/internal/utils"
)

func (h *HandlerContainer) Recommendations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.WriteError(w, 405, "method not allowed")
		return
	}
	uid, ok := middleware.GetUserID(r)
	if !ok {
		utils.WriteError(w, 401, "unauthorized")
		return
	}
	rec, err := h.RecSvc.Get(uid)
	if err != nil {
		utils.WriteError(w, 500, "failed to build recommendations")
		return
	}
	utils.WriteJSON(w, 200, rec)
}
