package main

import (
	"log"
	"net/http"

	"github.com/ShekleinAleksey/configuration-service/config"
	"github.com/ShekleinAleksey/configuration-service/internal/handler"
	"github.com/ShekleinAleksey/configuration-service/internal/postgres"
	"github.com/ShekleinAleksey/configuration-service/internal/repository"
	"github.com/ShekleinAleksey/configuration-service/internal/service"
	"github.com/sirupsen/logrus"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error get env variables %v", err)
	}
	log.Println("cfg", cfg)
	db, err := postgres.NewDB(cfg)
	if err != nil {
		log.Fatalf("Error opening database %v", err)
	}
	defer db.Close()

	logrus.Info("Initializing repository...")
	repo := repository.NewRepository(db)
	logrus.Info("Initializing service...")
	service := service.NewService(repo)
	logrus.Info("Initializing handler...")
	handlers := handler.NewHandler(service)

	router := handlers.InitRoutes()

	// signalChan := make(chan os.Signal)
	// signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)

	// <-signalChan

	log.Println("Server started at :8080")
	http.ListenAndServe(":8080", router)
}
