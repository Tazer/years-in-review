package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/tazer/years-in-review/internal/github"
)

type Handler struct {
	client *github.Client
}

func NewHandler(client *github.Client) *Handler {
	return &Handler{client: client}
}

func (h *Handler) GetOrgOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	overview, err := h.client.GetOrgOverview(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(overview)
}

func (h *Handler) GetYearStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract year from URL path
	path := strings.TrimPrefix(r.URL.Path, "/api/year/")
	year, err := strconv.Atoi(path)
	if err != nil {
		http.Error(w, "Invalid year", http.StatusBadRequest)
		return
	}

	stats, err := h.client.GetYearStats(ctx, year)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
