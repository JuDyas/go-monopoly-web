package config

import (
	"log"
	"os"
	"strconv"
)

// Envs - contains all environment variables
type Envs struct {
	ApiPort   string
	DBPort    string
	DBHost    string
	DBUser    string
	DBPass    string
	DBName    string
	DBPoolMin int
	DBPoolMax int
	JwtSecret string
	JwtExpiry string
	StaticDir string
	AvatarDir string
}

// LoadEnvs - loads all environment variables
func LoadEnvs() *Envs {
	return &Envs{
		ApiPort:   getEnv("API_PORT"),
		DBPort:    getEnv("DB_PORT"),
		DBHost:    getEnv("DB_HOST"),
		DBUser:    getEnv("DB_USER"),
		DBPass:    getEnv("DB_PASS"),
		DBName:    getEnv("DB_NAME"),
		DBPoolMin: getEnvInt("DB_POOL_MIN_CONNS"),
		DBPoolMax: getEnvInt("DB_POOL_MAX_CONNS"),
		JwtSecret: getEnv("JWT_SECRET"),
		JwtExpiry: getEnv("JWT_EXPIRY"),
		StaticDir: getEnv("PATH_STATIC"),
		AvatarDir: getEnv("PATH_AVATARS"),
	}
}

// getEnv - returns environment variable value or panics
func getEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("Environment variable %s not set", key)
	}

	return value
}

// getEnvInt - returns environment variable as integer or panics
func getEnvInt(key string) int {
	value := getEnv(key)
	intVal, err := strconv.Atoi(value)
	if err != nil {
		log.Fatalf("Environment variable %s must be a valid integer, got: %s", key, value)
	}
	return intVal
}
