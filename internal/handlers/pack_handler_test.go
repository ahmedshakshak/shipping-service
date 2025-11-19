package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"shipping-service/internal/services"
	"testing"
)

func TestPackHandler_CalculatePacks(t *testing.T) {
	calculator, _ := services.NewPackCalculator([]int{250, 500, 1000, 2000, 5000})
	handler := NewPackHandler(calculator)

	tests := []struct {
		name           string
		method         string
		body           interface{}
		expectedStatus int
		validateResult func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:   "valid POST request",
			method: http.MethodPost,
			body:   map[string]int{"amount": 1200},
			expectedStatus: http.StatusOK,
			validateResult: func(t *testing.T, w *httptest.ResponseRecorder) {
				var result map[string]interface{}
				if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
					t.Errorf("Failed to unmarshal response: %v", err)
					return
				}
				if result["total_items"] == nil {
					t.Error("Response missing total_items")
				}
			},
		},
		{
			name:   "invalid method",
			method: http.MethodGet,
			body:   map[string]int{"amount": 1200},
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:   "invalid body",
			method: http.MethodPost,
			body:   "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "negative amount",
			method: http.MethodPost,
			body:   map[string]int{"amount": -100},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var bodyBytes []byte
			var err error

			if tt.body != nil {
				if str, ok := tt.body.(string); ok {
					bodyBytes = []byte(str)
				} else {
					bodyBytes, err = json.Marshal(tt.body)
					if err != nil {
						t.Fatalf("Failed to marshal body: %v", err)
					}
				}
			}

			req := httptest.NewRequest(tt.method, "/api/calculate", bytes.NewBuffer(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.CalculatePacks(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.validateResult != nil {
				tt.validateResult(t, w)
			}
		})
	}
}

func TestPackHandler_GetPackSizes(t *testing.T) {
	calculator, _ := services.NewPackCalculator([]int{250, 500, 1000})
	handler := NewPackHandler(calculator)

	req := httptest.NewRequest(http.MethodGet, "/api/packs", nil)
	w := httptest.NewRecorder()

	handler.GetPackSizes(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
		return
	}

	if result["sizes"] == nil {
		t.Error("Response missing sizes")
	}
}

func TestPackHandler_UpdatePackSizes(t *testing.T) {
	calculator, _ := services.NewPackCalculator([]int{250, 500, 1000})
	handler := NewPackHandler(calculator)

	tests := []struct {
		name           string
		body           interface{}
		expectedStatus int
	}{
		{
			name:   "valid update",
			body:   map[string][]int{"sizes": []int{23, 31, 53}},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "invalid body",
			body:   "invalid",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "empty sizes",
			body:   map[string][]int{"sizes": []int{}},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var bodyBytes []byte
			var err error

			if str, ok := tt.body.(string); ok {
				bodyBytes = []byte(str)
			} else {
				bodyBytes, err = json.Marshal(tt.body)
				if err != nil {
					t.Fatalf("Failed to marshal body: %v", err)
				}
			}

			req := httptest.NewRequest(http.MethodPut, "/api/packs", bytes.NewBuffer(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.UpdatePackSizes(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestPackHandler_CalculatePacksQuery(t *testing.T) {
	calculator, _ := services.NewPackCalculator([]int{250, 500, 1000})
	handler := NewPackHandler(calculator)

	tests := []struct {
		name           string
		query          string
		expectedStatus int
	}{
		{
			name:   "valid query",
			query:  "?amount=1200",
			expectedStatus: http.StatusOK,
		},
		{
			name:   "missing amount",
			query:  "",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "invalid amount",
			query:  "?amount=abc",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "negative amount",
			query:  "?amount=-100",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/calculate"+tt.query, nil)
			w := httptest.NewRecorder()

			handler.CalculatePacksQuery(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

