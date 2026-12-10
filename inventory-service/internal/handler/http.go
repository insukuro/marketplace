package handler

import (
	"encoding/json"
	"net/http"

	"marketplace/inventory-service/internal/repo"
)

type HTTPHandler struct {
	repo *repo.ItemRepo
}

func NewHTTPHandler(r *repo.ItemRepo) *HTTPHandler { return &HTTPHandler{repo: r} }

func (h *HTTPHandler) ListItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
