package config

import (
	"log"
	"os"
)

type Envs struct {
	Port string
}

func LoadEnvs() *Envs {
	return &Envs{
		Port: getEnv("API_PORT"),
	}
}

func getEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Printf("Environment variable %s not set", key)
	}

	return value
}
