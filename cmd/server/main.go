package main

import (
	"context"
	"log"
	"net"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	cfg "short_url/internal/config"
	"short_url/internal/handler"
	"short_url/internal/repository"
	"short_url/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	config, err := cfg.NewConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(config.PostgresUser, config.PostgresPassword),
		Host:     net.JoinHostPort(config.PostgresHost, config.PostgresPort),
		Path:     config.PostgresDB,
		RawQuery: "sslmode=disable",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn.String())
	if err != nil {
		log.Fatalf("postgres pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("postgres ping: %v", err)
	}

	repo := repository.NewRepositoruURL(pool)
	if err := repo.EnsureSchema(ctx); err != nil {
		log.Fatalf("schema: %v", err)
	}

	svc := service.NewURLService(repo)
	h := handler.NewHandlerURL(svc)

	app := fiber.New()

	app.Post("/urls", h.CreateURLHandler)
	app.Get("/urls", h.GiveAllURLHandler)
	app.Get("/urls/:id", h.GiveByIDURLHandler)
	app.Delete("/urls/:id", h.DeleteURLHandler)
	app.Get("/:end", h.RedirectByShortURLHandler)

	go func() {
		if err := app.Listen(":8080"); err != nil {
			log.Printf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	if err := app.Shutdown(); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
