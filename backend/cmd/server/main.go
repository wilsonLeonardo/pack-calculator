package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/wilsonchaves/pack-calculator/internal/handler"
	redisclient "github.com/wilsonchaves/pack-calculator/internal/redis"
	"github.com/wilsonchaves/pack-calculator/internal/repository"
)

var defaultPackSizes = []int{250, 500, 1000, 2000, 5000}

func main() {
	port := getEnv("PORT", "8080")
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")

	rdb, err := redisclient.NewClient(redisclient.Config{
		Addr:        redisAddr,
		Password:    getEnv("REDIS_PASSWORD", ""),
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	defer rdb.Close()

	// Initialize repository with Redis client and default pack sizes
	repo := repository.NewRedisPackRepository(rdb, defaultPackSizes)

	h := handler.NewHandler(repo)

	// Register routes
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/packs", h.GetPacks)
	mux.HandleFunc("PUT /api/packs", h.UpdatePacks)
	mux.HandleFunc("POST /api/calculate", h.CalculatePacks)

	log.Printf("server listening on :%s  redis=%s", port, redisAddr)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
