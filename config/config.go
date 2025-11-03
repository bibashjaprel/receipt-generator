package config

import (
	"os"
	"path/filepath"
)

// Config holds application configuration
type Config struct {
	APIKey    string
	Port      string
	OutputDir string
	FontPath  string
}

// Load loads configuration from environment variables with defaults
func Load() *Config {
	// Get executable directory to resolve relative paths
	exePath, err := os.Executable()
	var baseDir string
	if err == nil {
		baseDir = filepath.Dir(exePath)
		// If running from bin/, go up one level to project root
		if filepath.Base(baseDir) == "bin" {
			baseDir = filepath.Dir(baseDir)
		}
	} else {
		baseDir, _ = os.Getwd()
	}

	// Resolve paths relative to base directory
	outputDir := getEnv("OUTPUT_DIR", "receipts")
	if !filepath.IsAbs(outputDir) {
		outputDir = filepath.Join(baseDir, outputDir)
	}

	fontPath := getEnv("FONT_PATH", "assets/NotoSans-Regular.ttf")
	if !filepath.IsAbs(fontPath) {
		fontPath = filepath.Join(baseDir, fontPath)
	}

	return &Config{
		APIKey:    getEnv("API_KEY", "your-secret-api-key-here"),
		Port:      getEnv("PORT", "8080"),
		OutputDir: outputDir,
		FontPath:  fontPath,
	}
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
