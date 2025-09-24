package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

type Config struct {
	Env           string
	Port          string
	Database      string
	AccessExpire  string
	RefreshExpire string
	AccessSecret  string
	RefreshSecret string
}

var AppConfig Config

func LoadConfig() {
	// Load .env file if exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	AppConfig = Config{
		Env:           getEnv("APP_ENV", "development"),
		Database:      getEnv("DATABASE", "todos"),
		Port:          getEnv("PORT", "3000"),
		AccessExpire:  getEnv("ACCESS_TOKEN_EXPIRY_HOUR", "5s"),
		RefreshExpire: getEnv("REFRESH_TOKEN_EXPIRY_HOUR", "360d"),
		AccessSecret:  getEnv("REFRESH_TOKEN_EXPIRY_HOUR", "secret"),
		RefreshSecret: getEnv("REFRESH_TOKEN_EXPIRY_HOUR", "secret"),
	}
}

func getEnv(key, defaultVal string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return val
}
