package service

import (
	"context"
	"fmt"
	"go-grpc-microservice/inventory-service/internal/model"
)

type Repository interface {
	GetByProductID(ctx context.Context, productID string) (*model.Product, error)
	ReserveStock(ctx context.Context, productID string, qty int32) error
	ReleaseStock(ctx context.Context, productID string, qty int32) error
	UpdateStock(ctx context.Context, productID int, stock int32) error
}

type InventoryService struct {
	repo Repository
}

func NewInventoryService(repo Repository) *InventoryService {
	return &InventoryService{repo: repo}
}

func (s *InventoryService) CheckStock(ctx context.Context, productID string) (bool, int32, error) {
	inv, err := s.repo.GetByProductID(ctx, productID)
	fmt.Println("Inventory Service - CheckStock")
	fmt.Println(inv)
	fmt.Println(err)
	if err != nil {
		return false, 0, err
	}
	return inv.Stock > 0, inv.Stock, nil
}

func (s *InventoryService) ReserveStock(ctx context.Context, productID string, qty int32) error {
	return s.repo.ReserveStock(ctx, productID, qty)
}

func (s *InventoryService) ReleaseStock(ctx context.Context, productID string, qty int32) error {
	return s.repo.ReleaseStock(ctx, productID, qty)
}
