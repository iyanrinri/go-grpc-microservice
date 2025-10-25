package main

import (
	"context"
	"log"
	"net/http"

	"go-grpc-microservice/order-service/internal/config"
	"go-grpc-microservice/order-service/internal/grpcclient"
	"go-grpc-microservice/order-service/internal/handler"
	"go-grpc-microservice/order-service/internal/repository"
	"go-grpc-microservice/order-service/internal/routes"
	"go-grpc-microservice/order-service/internal/service"
)

func main() {
	ctx := context.Background()
	cfg := config.Load()

	if err := cfg.InitDB(ctx); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer cfg.Close()

	if err := cfg.RunMigrations(ctx); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	invClient, err := grpcclient.NewInventoryClient(cfg.InventoryGRPCAddr)
	if err != nil {
		log.Fatalf("failed to create inventory client: %v", err)
	}

	orderRepo := repository.NewOrderRepo(cfg.DB)
	svc := service.NewOrderService(invClient, orderRepo)
	h := handler.NewOrderHandler(svc)

	routes.Setup(h)

	log.Printf("order-service HTTP listening on %s", cfg.HTTPPort)
	srv := &http.Server{
		Addr:    cfg.HTTPPort,
		Handler: routes.WithCORS(http.DefaultServeMux),
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
