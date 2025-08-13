package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DBName      string
	DBUri       string
	FrontendURL string
	JWTSecret   string
}

var AppConfig Config

func Init() {
	// Load .env file if it exists
	if _, statErr := os.Stat(".env"); statErr == nil {
		_ = godotenv.Load()
	}

	AppConfig = Config{
		Port:        getEnvOrDefault("PORT", "8080"),
		DBName:      getEnvOrDefault("DB_NAME", "chainx"),
		DBUri:       getEnvOrDefault("DB_URI", "mongodb+srv://abhishekashtekar2001:abhi%40123@coderbhai.iomvify.mongodb.net/"),
		FrontendURL: getEnvOrDefault("FRONTEND_URL", "http://localhost:8080"),
		JWTSecret:   getEnvOrDefault("JWT_SECRET", "your-secret-key"),
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvIntOrDefault(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
		log.Printf("Warning: Invalid integer value for %s, using default", key)
	}
	return defaultValue
}
