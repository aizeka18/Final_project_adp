package handlers

import (
	"net/http"

	"pet_store_platform/internal/utils"
)

func (h *HandlerContainer) Health(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, 200, map[string]any{"ok": true})
}
