package handlers

import (
	"encoding/json"
	"net/http"
	"shipping-service/internal/models"
	"shipping-service/internal/services"
	"strconv"
)

// PackHandler handles HTTP requests for pack calculations
type PackHandler struct {
	calculator services.PackCalculatorInterface
}

// NewPackHandler creates a new pack handler
func NewPackHandler(calculator services.PackCalculatorInterface) *PackHandler {
	return &PackHandler{
		calculator: calculator,
	}
}

// CalculatePacks handles POST /api/calculate
// Request body: {"amount": 1234}
// Response: {"packs": {250: 1, 500: 2, ...}, "total_items": 1250, "total_packs": 3}
func (h *PackHandler) CalculatePacks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Amount int `json:"amount"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.calculator.CalculateOptimalPacks(req.Amount)
	if err != nil {
		http.Error(w, "Calculation error: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GetPackSizes handles GET /api/packs
// Response: {"sizes": [250, 500, 1000, 2000, 5000]}
func (h *PackHandler) GetPackSizes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sizes := h.calculator.GetPackSizes()
	response := models.PackConfig{Sizes: sizes}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// UpdatePackSizes handles PUT /api/packs
// Request body: {"sizes": [250, 500, 1000]}
func (h *PackHandler) UpdatePackSizes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var config models.PackConfig
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.calculator.UpdatePackSizes(config.Sizes); err != nil {
		http.Error(w, "Invalid pack sizes: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}

// CalculatePacksQuery handles GET /api/calculate?amount=1234
// Convenience endpoint for simple GET requests
func (h *PackHandler) CalculatePacksQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	amountStr := r.URL.Query().Get("amount")
	if amountStr == "" {
		http.Error(w, "Missing 'amount' query parameter", http.StatusBadRequest)
		return
	}

	amount, err := strconv.Atoi(amountStr)
	if err != nil || amount < 0 {
		http.Error(w, "Invalid 'amount' parameter: must be a non-negative integer", http.StatusBadRequest)
		return
	}

	result, err := h.calculator.CalculateOptimalPacks(amount)
	if err != nil {
		http.Error(w, "Calculation error: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
