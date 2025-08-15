package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"testask/internal/config"
	"testask/internal/repository"
	"testask/internal/service"
	"testask/internal/transport"
	"testask/pkg/data/cache"
	"testask/pkg/data/pg"
	"testask/pkg/logger"
)

func main() {
	lg := logger.New()
	ctx := context.WithValue(context.Background(), logger.FormLogger, lg)

	cfg := config.New()

	db := pg.New(&cfg.PostgresConfig)
	lg.Lg.Info("postgres connected")
	cached := cache.New(&cfg.CacheConfig)
	lg.Lg.Info("cache connected")
	repo := repository.New(db, cached)
	srv := service.New(repo)

	server := transport.New(&cfg.ServerConfig, srv, ctx)

	graceChannel := make(chan os.Signal, 1)
	signal.Notify(graceChannel, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		server.Start()
	}()

	<-graceChannel
	server.Stop()
}
