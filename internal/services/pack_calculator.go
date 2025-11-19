package services

import (
	"fmt"
	"shipping-service/internal/models"
	"sort"
)

// PackCalculatorInterface defines the contract for pack calculation operations
type PackCalculatorInterface interface {
	CalculateOptimalPacks(orderAmount int) (*models.PackResult, error)
	GetPackSizes() []int
	UpdatePackSizes(newSizes []int) error
}

// PackCalculator handles the logic for calculating optimal pack combinations
// It implements the PackCalculatorInterface
type PackCalculator struct {
	packSizes []int
}

// Ensure PackCalculator implements PackCalculatorInterface at compile time
var _ PackCalculatorInterface = (*PackCalculator)(nil)

// NewPackCalculator creates a new pack calculator with the given pack sizes
// Pack sizes should be sorted in descending order for optimal performance
func NewPackCalculator(packSizes []int) (*PackCalculator, error) {
	if err := validatePackSizes(packSizes); err != nil {
		return nil, err
	}

	sort.Sort(sort.Reverse(sort.IntSlice(packSizes)))
	return &PackCalculator{
		packSizes: packSizes,
	}, nil
}

func validatePackSizes(packSizes []int) error {
	if len(packSizes) == 0 {
		return fmt.Errorf("pack sizes cannot be empty")
	}

	for _, size := range packSizes {
		if size <= 0 {
			return fmt.Errorf("pack sizes must be positive, got: %d", size)
		}
	}
	return nil
}

// CalculateOptimalPacks calculates the optimal pack combination for a given order amount
// Following the rules:
// 1. Only whole packs can be sent
// 2. Minimize total items sent (must be >= order amount)
// 3. Minimize number of packs (given rule 2)
func (pc *PackCalculator) CalculateOptimalPacks(orderAmount int) (*models.PackResult, error) {
	if orderAmount < 0 {
		return nil, fmt.Errorf("order amount cannot be negative")
	}

	if orderAmount == 0 {
		return &models.PackResult{
			Packs:      make(map[int]int),
			TotalItems: 0,
			TotalPacks: 0,
		}, nil
	}

	// Use dynamic programming to find optimal solution
	// dp[i] = best solution for exactly i items
	type solution struct {
		packs      map[int]int
		totalPacks int
		valid      bool
	}

	// Initialize DP table
	// We need to consider amounts up to orderAmount + maxPackSize to find the minimum valid solution.
	// Why not just orderAmount? Because we must send >= orderAmount using whole packs only.
	// Example: orderAmount=251, packSizes=[250,500]
	//   - We can't make exactly 251 (only whole packs allowed)
	//   - We need to check amounts >= 251 to find minimum (which is 500 = 2×250)
	//   - Worst case: we might need orderAmount + maxPackSize items
	//   - So we check up to orderAmount + maxPackSize to ensure we find the optimal solution
	maxPackSize := pc.packSizes[0]
	maxAmount := orderAmount + maxPackSize

	dp := make([]*solution, maxAmount+1)

	// Initialize all entries
	for i := range dp {
		dp[i] = &solution{
			packs:      make(map[int]int),
			totalPacks: 0,
			valid:      false,
		}
	}

	// Base case: 0 items requires 0 packs
	dp[0].valid = true
	dp[0].totalPacks = 0

	// Fill DP table
	for amount := 1; amount <= maxAmount; amount++ {
		// Try each pack size
		for _, packSize := range pc.packSizes {
			if packSize > amount {
				continue
			}

			prevAmount := amount - packSize
			if !dp[prevAmount].valid {
				continue
			}

			// Calculate new solution
			newTotalPacks := dp[prevAmount].totalPacks + 1

			// Check if this is a better solution (lexicographic: items first, then packs)
			// Since we're iterating by amount, items are already minimized
			// We just need to minimize packs
			if !dp[amount].valid || newTotalPacks < dp[amount].totalPacks {
				// Create new solution by adding this pack
				newPacks := make(map[int]int)
				for k, v := range dp[prevAmount].packs {
					newPacks[k] = v
				}
				newPacks[packSize]++

				dp[amount].packs = newPacks
				dp[amount].totalPacks = newTotalPacks
				dp[amount].valid = true
			}
		}
	}

	// Find the best solution >= orderAmount
	// Since totalItems always equals amount (the index), we can use amount directly
	// Since we iterate in increasing order, the first valid solution will have minimum items
	bestAmount := maxAmount + 1
	var bestSolution *solution

	for amount := orderAmount; amount <= maxAmount; amount++ {
		if dp[amount].valid {
			// First valid solution found will have minimum items (since we iterate in order)
			// The DP already ensures minimum packs for each amount
			if amount < bestAmount {
				bestAmount = amount
				bestSolution = dp[amount]
				break
			}
		}
	}

	return &models.PackResult{
		Packs:      bestSolution.packs,
		TotalItems: bestAmount,
		TotalPacks: bestSolution.totalPacks,
	}, nil
}

// GetPackSizes returns the current pack sizes configuration
func (pc *PackCalculator) GetPackSizes() []int {
	return pc.packSizes
}

// UpdatePackSizes updates the pack sizes configuration
func (pc *PackCalculator) UpdatePackSizes(newSizes []int) error {
	if err := validatePackSizes(newSizes); err != nil {
		return err
	}

	sort.Sort(sort.Reverse(sort.IntSlice(newSizes)))
	pc.packSizes = newSizes
	return nil
}
