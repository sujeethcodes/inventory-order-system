package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"

	"inventory-order-system/internal/api"
	"inventory-order-system/internal/config"
	"inventory-order-system/internal/database"
	"inventory-order-system/internal/worker"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()
	db, err := database.Connect(cfg.MySQLDSN)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	redisClient := database.ConnectRedis(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err := redisClient.Ping(database.Context()).Err(); err != nil {
		log.Fatalf("redis connection failed: %v", err)
	}

	worker.StartNotificationWorker(redisClient)

	server := api.NewServer(db, redisClient, cfg.JWTSecret)
	port := cfg.Port
	if port == "" {
		port = "8080"
	}
	log.Printf("API listening on :%s", port)
	if err := server.Run(":" + port); err != nil {
		log.Printf("server stopped: %v", err)
		os.Exit(1)
	}
}
