package services

import (
	"testing"
)

func TestNewPackCalculator(t *testing.T) {
	tests := []struct {
		name      string
		packSizes []int
		wantError bool
	}{
		{
			name:      "valid pack sizes",
			packSizes: []int{250, 500, 1000, 2000, 5000},
			wantError: false,
		},
		{
			name:      "empty pack sizes",
			packSizes: []int{},
			wantError: true,
		},
		{
			name:      "negative pack size",
			packSizes: []int{250, -100},
			wantError: true,
		},
		{
			name:      "zero pack size",
			packSizes: []int{250, 0},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPackCalculator(tt.packSizes)
			if (err != nil) != tt.wantError {
				t.Errorf("NewPackCalculator() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestCalculateOptimalPacks(t *testing.T) {
	tests := []struct {
		name       string
		packSizes  []int
		orderAmount int
		wantPacks  map[int]int
		wantItems  int
		wantError  bool
	}{
		{
			name:        "exact match with single pack",
			packSizes:   []int{250, 500, 1000, 2000, 5000},
			orderAmount: 1000,
			wantPacks:   map[int]int{1000: 1},
			wantItems:   1000,
			wantError:   false,
		},
		{
			name:        "order less than smallest pack",
			packSizes:   []int{250, 500, 1000, 2000, 5000},
			orderAmount: 100,
			wantPacks:   map[int]int{250: 1},
			wantItems:   250,
			wantError:   false,
		},
		{
			name:        "order requires multiple packs",
			packSizes:   []int{250, 500, 1000, 2000, 5000},
			orderAmount: 1200,
			wantPacks:   map[int]int{1000: 1, 250: 1},
			wantItems:   1250,
			wantError:   false,
		},
		{
			name:        "order amount zero",
			packSizes:   []int{250, 500, 1000, 2000, 5000},
			orderAmount: 0,
			wantPacks:   map[int]int{},
			wantItems:   0,
			wantError:   false,
		},
		{
			name:        "large order",
			packSizes:   []int{250, 500, 1000, 2000, 5000},
			orderAmount: 10000,
			wantPacks:   map[int]int{5000: 2},
			wantItems:   10000,
			wantError:   false,
		},
		{
			name:        "edge case: pack sizes 23, 31, 53, amount 500000",
			packSizes:   []int{23, 31, 53},
			orderAmount: 500000,
			wantPacks:   map[int]int{23: 2, 31: 7, 53: 9429},
			wantItems:   500000,
			wantError:   false,
		},
		{
			name:        "negative order amount",
			packSizes:   []int{250, 500, 1000, 2000, 5000},
			orderAmount: -100,
			wantError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calculator, err := NewPackCalculator(tt.packSizes)
			if err != nil {
				t.Fatalf("Failed to create calculator: %v", err)
			}

			result, err := calculator.CalculateOptimalPacks(tt.orderAmount)
			if (err != nil) != tt.wantError {
				t.Errorf("CalculateOptimalPacks() error = %v, wantError %v", err, tt.wantError)
				return
			}

			if tt.wantError {
				return
			}

			// Verify packs
			if len(result.Packs) != len(tt.wantPacks) {
				t.Errorf("Packs length = %v, want %v. Got: %v", len(result.Packs), len(tt.wantPacks), result.Packs)
			}

			for size, quantity := range tt.wantPacks {
				if result.Packs[size] != quantity {
					t.Errorf("Pack[%d] = %d, want %d", size, result.Packs[size], quantity)
				}
			}

			// Verify total items
			if result.TotalItems != tt.wantItems {
				t.Errorf("TotalItems = %d, want %d", result.TotalItems, tt.wantItems)
			}

			// Verify total items is at least order amount
			if result.TotalItems < tt.orderAmount {
				t.Errorf("TotalItems = %d, must be >= orderAmount %d", result.TotalItems, tt.orderAmount)
			}
		})
	}
}

func TestCalculateOptimalPacks_MinimizeItems(t *testing.T) {
	// Test that we minimize items first
	calculator, _ := NewPackCalculator([]int{250, 500, 1000})
	
	result, err := calculator.CalculateOptimalPacks(251)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Should use 1 pack of 500 (500 items) rather than 2 packs of 250 (500 items)
	// But wait, both give 500 items. Let's check which minimizes packs.
	// Actually, 1 pack of 500 is better than 2 packs of 250 (same items, fewer packs)
	if result.TotalItems != 500 {
		t.Errorf("TotalItems = %d, want 500 (minimized)", result.TotalItems)
	}
	if result.TotalPacks != 1 {
		t.Errorf("TotalPacks = %d, want 1 (minimized after items)", result.TotalPacks)
	}
}

func TestUpdatePackSizes(t *testing.T) {
	calculator, _ := NewPackCalculator([]int{250, 500, 1000})
	
	newSizes := []int{100, 200, 300}
	err := calculator.UpdatePackSizes(newSizes)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	sizes := calculator.GetPackSizes()
	if len(sizes) != len(newSizes) {
		t.Errorf("Pack sizes length = %d, want %d", len(sizes), len(newSizes))
	}

	// Sizes should be sorted in descending order
	for i := 1; i < len(sizes); i++ {
		if sizes[i-1] < sizes[i] {
			t.Errorf("Pack sizes not sorted: %v", sizes)
		}
	}
}

func TestGetPackSizes(t *testing.T) {
	packSizes := []int{250, 500, 1000, 2000, 5000}
	calculator, _ := NewPackCalculator(packSizes)
	
	sizes := calculator.GetPackSizes()
	if len(sizes) != len(packSizes) {
		t.Errorf("GetPackSizes() length = %d, want %d", len(sizes), len(packSizes))
	}

	// Should be sorted in descending order
	for i := 1; i < len(sizes); i++ {
		if sizes[i-1] < sizes[i] {
			t.Errorf("Pack sizes not sorted: %v", sizes)
		}
	}
}

