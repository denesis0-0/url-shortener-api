package main

import (
	"context"
	"log"
	"net/http"

	"github.com/denesis0-0/url-shortener-api/internal/cache"
	"github.com/denesis0-0/url-shortener-api/internal/config"
	"github.com/denesis0-0/url-shortener-api/internal/httpapi"
	"github.com/denesis0-0/url-shortener-api/internal/storage"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()

	db, err := storage.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer db.Close()

	redisClient, err := cache.NewRedis(ctx, cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	defer redisClient.Close()

	handler := httpapi.NewHandler(db, redisClient)
	router := handler.Routes()

	addr := ":" + cfg.Port

	log.Printf("server started on http://localhost%s", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}
