package config

import "os"

// Config holds application configuration
type Config struct {
	APIKey    string
	Port      string
	OutputDir string
	FontPath  string
}

// Load loads configuration from environment variables with defaults
func Load() *Config {
	return &Config{
		APIKey:    getEnv("API_KEY", "your-secret-api-key-here"),
		Port:      getEnv("PORT", "8080"),
		OutputDir: getEnv("OUTPUT_DIR", "receipts"),
		FontPath:  getEnv("FONT_PATH", "assets/NotoSans-Regular.ttf"),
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
