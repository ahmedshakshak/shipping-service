package models

// PackResult represents the result of pack calculation
type PackResult struct {
	Packs map[int]int `json:"packs"` // pack size -> quantity
	TotalItems int    `json:"total_items"`
	TotalPacks int    `json:"total_packs"`
}

// PackConfig represents the configuration for pack sizes
type PackConfig struct {
	Sizes []int `json:"sizes"`
}

