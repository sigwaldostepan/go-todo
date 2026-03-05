package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type EnvConfig struct {
	AppPort    uint
	DBHost     string
	DBPort     uint
	DBUser     string
	DBPassword string
	DBName     string
}

func LoadEnv() *EnvConfig {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Failed to load .env")
	}

	DBHost := getEnvKey("DB_HOST")
	DBUser := getEnvKey("DB_USER")
	DBPassword := getEnvKey("DB_PASSWORD")
	DBName := getEnvKey("DB_NAME")
	DBPort := getIntEnvKey("DB_PORT")
	AppPort := getIntEnvKey("APP_PORT")

	return &EnvConfig{
		AppPort:    uint(AppPort),
		DBHost:     DBHost,
		DBPort:     uint(DBPort),
		DBUser:     DBUser,
		DBPassword: DBPassword,
		DBName:     DBName,
	}
}

func getEnvKey(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("%s is required in .env", key)
	}

	return val
}

func getIntEnvKey(key string) int {
	val, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		log.Fatalf("%s is invalid", key)
	}

	return val
}
