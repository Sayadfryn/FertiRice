
package config

import "os"

type Config struct {
	Port      string
	JWTSecret string
	DBPath    string
}

func LoadConfig() *Config {
	return &Config{
		Port:      getEnvOrDefault("PORT", "8080"),
		JWTSecret: getEnvOrDefault("JWT_SECRET", "fertirice-secret-key-2025"),
		DBPath:    getEnvOrDefault("DB_PATH", "./data/fertirice.db"),
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}