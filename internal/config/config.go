package config

import "os"

type Config struct {
	Port          string
	JWTSecret     string
	MySQLDSN      string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
}

func Load() Config {
	return Config{
		Port:          getEnv("APP_PORT", "8080"),
		JWTSecret:     getEnv("JWT_SECRET", "local-development-secret"),
		MySQLDSN:      getEnv("MYSQL_DSN", "root:rootpassword@tcp(127.0.0.1:3306)/inventory_db?charset=utf8mb4&parseTime=True&loc=Local"),
		RedisAddr:     getEnv("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       0,
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
