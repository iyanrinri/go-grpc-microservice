package test

import (
	"context"
	"testing"

	"go-grpc-microservice/inventory-service/internal/model"
	svc "go-grpc-microservice/inventory-service/internal/service"
)

type fakeRepo struct{}

func (f *fakeRepo) GetByProductID(ctx context.Context, productID string) (*model.Product, error) {
	return &model.Product{ID: 1, Name: "Product 1", Stock: 10}, nil
}
func (f *fakeRepo) ReserveStock(ctx context.Context, productID string, qty int32) error { return nil }
func (f *fakeRepo) ReleaseStock(ctx context.Context, productID string, qty int32) error { return nil }
func (f *fakeRepo) UpdateStock(ctx context.Context, productID int, stock int32) error   { return nil }

func TestService_CheckStock(t *testing.T) {
	repo := &fakeRepo{}
	s := svc.NewInventoryService(repo)
	ok, qty, err := s.CheckStock(context.Background(), "p1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok || qty != 10 {
		t.Fatalf("expected available with quantity 10, got ok=%v qty=%d", ok, qty)
	}
}
