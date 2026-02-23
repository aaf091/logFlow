package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/logflow/server/internal/storage"
)

type Handler struct {
	db *storage.DB
}

func NewHandler(db *storage.DB) *Handler {
	return &Handler{db: db}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/logs", h.getLogs)
	mux.HandleFunc("/health", h.health)
}

func (h *Handler) getLogs(w http.ResponseWriter, r *http.Request) {
	level   := r.URL.Query().Get("level")
	host    := r.URL.Query().Get("host")
	keyword := r.URL.Query().Get("keyword")
	limit   := 100

	if l := r.URL.Query().Get("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil {
			limit = n
		}
	}

	entries, err := h.db.Query(level, host, keyword, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entries)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
