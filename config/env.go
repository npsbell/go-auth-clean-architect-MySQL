package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	PublicHost             string
	Port                   string
	DBUser                 string
	DBPassword             string
	DBAddress              string
	DBName                 string
	JWTExpirationInSeconds int64
	JWTSecret              string
}

var Envs = initConfig()

func initConfig() Config {
	// โหลด .env (ถ้าไม่มีไฟล์ก็ไม่พัง)
	_ = godotenv.Load()

	return Config{
		PublicHost: getEnv("PUBLIC_HOST", "http://localhost"),
		Port:       getEnv("PORT", "8080"),

		// บังคับต้องมีค่า
		DBUser:     mustGetEnv("DB_USER"),
		DBPassword: mustGetEnv("DB_PASSWORD"),
		DBAddress:  fmt.Sprintf("%s:%s", mustGetEnv("DB_HOST"), mustGetEnv("DB_PORT")),
		DBName:     mustGetEnv("DB_NAME"),

		JWTSecret:              mustGetEnv("JWT_SECRET"),
		JWTExpirationInSeconds: mustGetEnvAsInt("JWT_EXP"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func mustGetEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("Missing required environment variable: %s", key)
	}
	return value
}

func mustGetEnvAsInt(key string) int64 {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("Missing required environment variable: %s", key)
	}

	i, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		log.Fatalf("Invalid integer for environment variable %s", key)
	}
	return i
}
