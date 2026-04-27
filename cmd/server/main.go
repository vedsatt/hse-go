package main

import (
	"hse-project/internal/config"
	"hse-project/internal/repository"
	"hse-project/internal/service"
	server "hse-project/internal/transport"
	"hse-project/pkg/pool"
	"hse-project/pkg/token"
	"log"
	"os"
	"os/signal"
	"syscall"
)

type app struct {
	server server.Server
}

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("failed to read config: %v", err)
	}

	pool, err := pool.CreateNewPool(cfg.PostgresCfg)
	if err != nil {
		log.Fatalf("failed to create pool: %v", err)
	}

	tokenManager := token.NewManager(cfg.TokenCfg)

	repository := repository.NewRepository(pool)

	service := service.NewService(repository, tokenManager)

	server := server.NewServer(service, cfg.ServerPort, tokenManager)

	log.Printf("Starting HTTP server on port: %v", cfg.ServerPort)
	go func() {
		if err := server.Start(); err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	app := app{
		server: *server,
	}

	app.WaitForGracefulShutdown()
}

func (app *app) WaitForGracefulShutdown() {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	<-stop

	if err := app.server.Stop(); err != nil {
		log.Printf("shutdown error: %v", err)
	}

	log.Println("server stopped")
}
