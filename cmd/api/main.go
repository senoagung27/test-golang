package main

import (
	"context"
	_ "embed"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"soal-test-tahap-2-rest-api-golang/internal/config"
	"soal-test-tahap-2-rest-api-golang/internal/database"
	"soal-test-tahap-2-rest-api-golang/internal/handlers"
	"soal-test-tahap-2-rest-api-golang/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/redis/go-redis/v9"
)

//go:embed openapi.yaml
var openapiSpec []byte

//go:embed swagger-ui.html
var swaggerUIPage []byte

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

	h := handlers.New(db, cfg, rdb)

	app := fiber.New(fiber.Config{
		AppName:      "Wallet API",
		ErrorHandler: errorHandler,
	})
	app.Use(recover.New())
	app.Use(logger.New())

	app.Get("/openapi.yaml", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "application/yaml; charset=utf-8")
		return c.Send(openapiSpec)
	})
	app.Get("/swagger", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/html; charset=utf-8")
		return c.Send(swaggerUIPage)
	})

	app.Post("/register", h.Register)
	app.Post("/login", h.Login)

	auth := app.Group("", middleware.Authenticate(cfg))
	auth.Post("/topup", h.TopUp)
	auth.Post("/pay", h.Pay)
	auth.Post("/transfer", h.Transfer)
	auth.Get("/transactions", h.Transactions)
	auth.Put("/profile", h.UpdateProfile)

	app.Get("/dashboard", h.Dashboard)
	app.Get("/monitor/queue", h.QueuesStatus)

	go func() {
		if err := app.Listen(":" + cfg.HTTPPort); err != nil {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	_ = app.Shutdown()
}

func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	msg := err.Error()
	var fe *fiber.Error
	if errors.As(err, &fe) {
		code = fe.Code
		msg = fe.Message
	}
	return c.Status(code).JSON(fiber.Map{"message": msg})
}
