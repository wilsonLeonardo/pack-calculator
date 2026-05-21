package handler

import (
	"encoding/json"
	"net/http"

	"github.com/wilsonchaves/pack-calculator/internal/calculator"
	"github.com/wilsonchaves/pack-calculator/internal/repository"
)

type Handler struct {
	repo repository.PackRepository
}

func NewHandler(repo repository.PackRepository) *Handler {
	return &Handler{repo: repo}
}

// GetPacks returns the current pack sizes.
func (h *Handler) GetPacks(w http.ResponseWriter, r *http.Request) {
	sizes, err := h.repo.GetPackSizes(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to retrieve pack sizes")
		return
	}
	respondJSON(w, http.StatusOK, map[string][]int{"pack_sizes": sizes})
}

// UpdatePacks replaces the current pack sizes.
func (h *Handler) UpdatePacks(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PackSizes []int `json:"pack_sizes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if len(body.PackSizes) == 0 {
		respondError(w, http.StatusBadRequest, "pack_sizes must not be empty")
		return
	}
	for _, s := range body.PackSizes {
		if s <= 0 {
			respondError(w, http.StatusBadRequest, "all pack sizes must be positive integers")
			return
		}
	}

	if err := h.repo.SetPackSizes(r.Context(), body.PackSizes); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to update pack sizes")
		return
	}
	respondJSON(w, http.StatusOK, map[string][]int{"pack_sizes": body.PackSizes})
}

// CalculatePacks computes the optimal pack breakdown for an order.
func (h *Handler) CalculatePacks(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Order int `json:"order"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if body.Order <= 0 {
		respondError(w, http.StatusBadRequest, "order must be a positive integer")
		return
	}

	sizes, err := h.repo.GetPackSizes(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to retrieve pack sizes")
		return
	}

	result := calculator.Calculate(body.Order, sizes)
	respondJSON(w, http.StatusOK, result)
}

func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, map[string]string{"error": msg})
}
