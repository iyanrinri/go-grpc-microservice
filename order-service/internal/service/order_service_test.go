package service

import (
	"context"
	"testing"

	"go-grpc-microservice/order-service/internal/model"
)

type fakeInvClient struct {
	available int32
	reserveOK bool
}

func (f *fakeInvClient) CheckStock(ctx context.Context, productID int32) (int32, error) {
	return f.available, nil
}

func (f *fakeInvClient) ReserveStock(ctx context.Context, productID int32, qty int32) (bool, string, error) {
	if f.reserveOK {
		return true, "reserved", nil
	}
	return false, "not enough", nil
}

func TestCreateOrder_Confirmed(t *testing.T) {
	inv := &fakeInvClient{available: 10, reserveOK: true}
	repo := &fakeOrderRepo{}
	svc := NewOrderService(inv, repo)

	order, err := svc.CreateOrder(context.Background(), 1, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if order.Status != "confirmed" {
		t.Fatalf("expected confirmed, got %s", order.Status)
	}
	if order.ID == 0 {
		t.Fatalf("expected saved order to have ID")
	}
}

func TestCreateOrder_Rejected_InsufficientStock(t *testing.T) {
	inv := &fakeInvClient{available: 2, reserveOK: false}
	repo := &fakeOrderRepo{}
	svc := NewOrderService(inv, repo)

	order, err := svc.CreateOrder(context.Background(), 1, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if order.Status != "rejected" {
		t.Fatalf("expected rejected, got %s", order.Status)
	}
}

type fakeOrderRepo struct {
	id int
}

func (f *fakeOrderRepo) Save(ctx context.Context, o *model.Order) error {
	f.id++
	o.ID = f.id
	return nil
}

func (f *fakeOrderRepo) GetByID(ctx context.Context, id int) (*model.Order, error) {
	return &model.Order{ID: id}, nil
}

func (f *fakeOrderRepo) UpdateStatus(ctx context.Context, id int, status string) error {
	return nil
}
