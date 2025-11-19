package config

import (
	"os"
	"strconv"
	"strings"
)

// Config holds application configuration
type Config struct {
	Port     string
	PackSizes []int
}

// LoadConfig loads configuration from environment variables or uses defaults
func LoadConfig() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Default pack sizes
	defaultSizes := []int{250, 500, 1000, 2000, 5000}

	// Try to load from environment variable (comma-separated)
	packSizesEnv := os.Getenv("PACK_SIZES")
	if packSizesEnv != "" {
		sizes := []int{}
		for _, sizeStr := range strings.Split(packSizesEnv, ",") {
			sizeStr = strings.TrimSpace(sizeStr)
			if size, err := strconv.Atoi(sizeStr); err == nil && size > 0 {
				sizes = append(sizes, size)
			}
		}
		if len(sizes) > 0 {
			defaultSizes = sizes
		}
	}

	return &Config{
		Port:      port,
		PackSizes: defaultSizes,
	}
}

