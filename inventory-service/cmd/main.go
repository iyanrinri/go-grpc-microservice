package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"

	"go-grpc-microservice/inventory-service/internal/config"
	"go-grpc-microservice/inventory-service/internal/handler"
	"go-grpc-microservice/inventory-service/internal/repository"
	"go-grpc-microservice/inventory-service/internal/service"
	pb "go-grpc-microservice/inventory-service/proto"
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

	invRepo := repository.NewInventoryRepository(cfg.DB)
	invSvc := service.NewInventoryService(invRepo)
	grpcHandler := handler.NewGRPCServer(invSvc)

	lis, err := net.Listen("tcp", cfg.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterInventoryServiceServer(grpcServer, grpcHandler)

	log.Printf("gRPC server listening on %s", cfg.GRPCPort)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
