// Package config provides configuration management for the application.
package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Init loads environment variables and performs additional configuration initialization.
func Init() error {
	// Load environment variables from .env file
	if err := LoadEnv(); err != nil {
		return err
	}

	// Additional initialization logic can be added here if needed

	return nil
}

// LoadEnv loads environment variables from a .env file.
func LoadEnv() error {
	err := godotenv.Load(".env")
	if err != nil {
		return err
	}
	return nil
}

// getEnv retrieves an environment variable or returns a default value if not set.
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// GetRedisConfig returns the Redis configuration from environment variables.
func GetRedisConfig() RedisConfig {
	db, err := strconv.Atoi(getEnv("REDIS_DB", "0"))
	if err != nil {
		db = 0 // Default to 0 if conversion fails
	}
	return RedisConfig{
		Host:     getEnv("REDIS_HOST", "localhost"),
		Port:     getEnv("REDIS_PORT", "6379"),
		Password: getEnv("REDIS_PASSWORD", ""),
		Database: db,
		SSLMode:  getEnv("REDIS_SSLMODE", "disable"),
	}
}
