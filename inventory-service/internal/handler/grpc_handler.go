package handler

import (
	"context"
	"log"

	pb "go-grpc-microservice/inventory-service/proto"
)

type InventoryServiceInterface interface {
	CheckStock(ctx context.Context, productID string) (bool, int32, error)
	ReserveStock(ctx context.Context, productID string, qty int32) error
	ReleaseStock(ctx context.Context, productID string, qty int32) error
}

type GRPCServer struct {
	pb.UnimplementedInventoryServiceServer
	svc InventoryServiceInterface
}

func NewGRPCServer(svc InventoryServiceInterface) *GRPCServer {
	return &GRPCServer{svc: svc}
}

func (h *GRPCServer) CheckStock(ctx context.Context, req *pb.CheckStockRequest) (*pb.CheckStockResponse, error) {
	log.Printf("CheckStock called for product_id: %s", req.ProductId)

	available, qty, err := h.svc.CheckStock(ctx, req.ProductId)
	if err != nil {
		log.Printf("CheckStock error for product_id %s: %v", req.ProductId, err)
		return &pb.CheckStockResponse{
			Available: false,
			Quantity:  0,
			Message:   err.Error(),
		}, nil
	}

	log.Printf("CheckStock result for product_id %s: available=%v, qty=%d", req.ProductId, available, qty)
	return &pb.CheckStockResponse{
		Available: available,
		Quantity:  qty,
	}, nil
}

func (h *GRPCServer) ReserveStock(ctx context.Context, req *pb.ReserveStockRequest) (*pb.ReserveStockResponse, error) {
	log.Printf("ReserveStock called for product_id: %s, quantity: %d", req.ProductId, req.Quantity)

	if err := h.svc.ReserveStock(ctx, req.ProductId, req.Quantity); err != nil {
		log.Printf("ReserveStock error for product_id %s: %v", req.ProductId, err)
		return &pb.ReserveStockResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	log.Printf("ReserveStock success for product_id %s", req.ProductId)
	return &pb.ReserveStockResponse{
		Success: true,
	}, nil
}

func (h *GRPCServer) ReleaseStock(ctx context.Context, req *pb.ReleaseStockRequest) (*pb.ReleaseStockResponse, error) {
	log.Printf("ReleaseStock called for product_id: %s, quantity: %d", req.ProductId, req.Quantity)

	if err := h.svc.ReleaseStock(ctx, req.ProductId, req.Quantity); err != nil {
		log.Printf("ReleaseStock error for product_id %s: %v", req.ProductId, err)
		return &pb.ReleaseStockResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	log.Printf("ReleaseStock success for product_id %s", req.ProductId)
	return &pb.ReleaseStockResponse{
		Success: true,
	}, nil
}
