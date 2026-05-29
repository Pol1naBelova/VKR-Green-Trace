package main

import (
	"fmt"
	"log"
	"net/http"

	config "green-trace/internal/configs"
	"green-trace/internal/database"
	"green-trace/internal/handler"
	"green-trace/internal/repository"
	"green-trace/internal/usecase"
)

func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	sqlDB, err := database.NewPostgresConnection(cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer sqlDB.Close()

	if err := database.RunMigrations(sqlDB, cfg.Migrations.Path); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	gormDB, err := database.NewGormConnection(cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to postgres via gorm: %v", err)
	}

	repos := repository.New(gormDB)
	usecases := usecase.New(repos)
	handlers := handler.New(usecases, cfg)

	router := handlers.InitRoutes()

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)

	log.Printf("server started on http://%s", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
