package main

import (
	"context"
	"errors"
	"log"
	"os/signal"
	"syscall"

	"soal-test-tahap-2-rest-api-golang/internal/config"
	"soal-test-tahap-2-rest-api-golang/internal/database"
	"soal-test-tahap-2-rest-api-golang/internal/worker"

	"github.com/redis/go-redis/v9"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	opt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis url: %v", err)
	}
	rdb := redis.NewClient(opt)
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("redis ping: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := worker.RunTransferWorker(ctx, db, rdb, cfg); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
