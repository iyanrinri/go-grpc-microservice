package test

import (
	"context"
	"errors"
	"testing"

	"go-grpc-microservice/order-service/internal/model"
	svc "go-grpc-microservice/order-service/internal/service"
)

type fakeInventoryClient struct {
	checkStockFunc   func(ctx context.Context, productID int32) (int32, error)
	reserveStockFunc func(ctx context.Context, productID int32, qty int32) (bool, string, error)
}

func (f *fakeInventoryClient) CheckStock(ctx context.Context, productID int32) (int32, error) {
	if f.checkStockFunc != nil {
		return f.checkStockFunc(ctx, productID)
	}
	return 10, nil
}

func (f *fakeInventoryClient) ReserveStock(ctx context.Context, productID int32, qty int32) (bool, string, error) {
	if f.reserveStockFunc != nil {
		return f.reserveStockFunc(ctx, productID, qty)
	}
	return true, "", nil
}

type fakeOrderRepo struct {
	saveFunc         func(ctx context.Context, order *model.Order) error
	getByIDFunc      func(ctx context.Context, id int) (*model.Order, error)
	updateStatusFunc func(ctx context.Context, id int, status string) error
}

func (f *fakeOrderRepo) Save(ctx context.Context, order *model.Order) error {
	if f.saveFunc != nil {
		return f.saveFunc(ctx, order)
	}
	order.ID = 1
	return nil
}

func (f *fakeOrderRepo) GetByID(ctx context.Context, id int) (*model.Order, error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	return &model.Order{
		ID:        id,
		ProductID: 1,
		Quantity:  5,
		Status:    "pending",
	}, nil
}

func (f *fakeOrderRepo) UpdateStatus(ctx context.Context, id int, status string) error {
	if f.updateStatusFunc != nil {
		return f.updateStatusFunc(ctx, id, status)
	}
	return nil
}

func TestOrderService_CreateOrder_Success(t *testing.T) {
	invClient := &fakeInventoryClient{
		checkStockFunc: func(ctx context.Context, productID int32) (int32, error) {
			return 10, nil
		},
		reserveStockFunc: func(ctx context.Context, productID int32, qty int32) (bool, string, error) {
			return true, "", nil
		},
	}

	repo := &fakeOrderRepo{
		saveFunc: func(ctx context.Context, order *model.Order) error {
			order.ID = 123
			return nil
		},
	}

	service := svc.NewOrderService(invClient, repo)

	order, err := service.CreateOrder(context.Background(), 1, 5)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if order == nil {
		t.Fatal("expected order to be created, got nil")
	}

	if order.ID != 123 {
		t.Errorf("expected order ID to be 123, got: %d", order.ID)
	}

	if order.ProductID != 1 {
		t.Errorf("expected product ID to be 1, got: %d", order.ProductID)
	}

	if order.Quantity != 5 {
		t.Errorf("expected quantity to be 5, got: %d", order.Quantity)
	}

	if order.Status != "confirmed" {
		t.Errorf("expected status to be 'confirmed', got: %s", order.Status)
	}
}

func TestOrderService_CreateOrder_InsufficientStock(t *testing.T) {
	invClient := &fakeInventoryClient{
		checkStockFunc: func(ctx context.Context, productID int32) (int32, error) {
			return 0, nil
		},
	}

	repo := &fakeOrderRepo{}

	service := svc.NewOrderService(invClient, repo)

	order, err := service.CreateOrder(context.Background(), 1, 5)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if order != nil {
		if order.Status != "rejected" {
			t.Errorf("expected status 'rejected', got: %s", order.Status)
		}
	}
}

func TestOrderService_CreateOrder_CheckStockError(t *testing.T) {
	invClient := &fakeInventoryClient{
		checkStockFunc: func(ctx context.Context, productID int32) (int32, error) {
			return 0, errors.New("inventory service unavailable")
		},
	}

	repo := &fakeOrderRepo{}

	service := svc.NewOrderService(invClient, repo)

	order, err := service.CreateOrder(context.Background(), 1, 5)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if order != nil {
		t.Errorf("expected nil order, got: %+v", order)
	}
}

func TestOrderService_CreateOrder_ReserveStockError(t *testing.T) {
	invClient := &fakeInventoryClient{
		checkStockFunc: func(ctx context.Context, productID int32) (int32, error) {
			return 10, nil
		},
		reserveStockFunc: func(ctx context.Context, productID int32, qty int32) (bool, string, error) {
			return false, "failed to reserve stock", nil
		},
	}

	repo := &fakeOrderRepo{}

	service := svc.NewOrderService(invClient, repo)

	order, err := service.CreateOrder(context.Background(), 1, 5)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if order != nil {
		if order.Status != "rejected" {
			t.Errorf("expected status 'rejected', got: %s", order.Status)
		}
	}
}

func TestOrderService_CreateOrder_SaveError(t *testing.T) {
	invClient := &fakeInventoryClient{
		checkStockFunc: func(ctx context.Context, productID int32) (int32, error) {
			return 10, nil
		},
		reserveStockFunc: func(ctx context.Context, productID int32, qty int32) (bool, string, error) {
			return true, "", nil
		},
	}

	repo := &fakeOrderRepo{
		saveFunc: func(ctx context.Context, order *model.Order) error {
			return errors.New("database error")
		},
	}

	service := svc.NewOrderService(invClient, repo)

	order, err := service.CreateOrder(context.Background(), 1, 5)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if order != nil {
		t.Errorf("expected nil order, got: %+v", order)
	}
}

func TestOrderService_GetByID_Success(t *testing.T) {
	invClient := &fakeInventoryClient{}

	repo := &fakeOrderRepo{
		getByIDFunc: func(ctx context.Context, id int) (*model.Order, error) {
			return &model.Order{
				ID:        id,
				ProductID: 1,
				Quantity:  5,
				Status:    "confirmed",
			}, nil
		},
	}

	service := svc.NewOrderService(invClient, repo)

	order, err := service.GetByID(context.Background(), 123)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if order == nil {
		t.Fatal("expected order, got nil")
	}

	if order.ID != 123 {
		t.Errorf("expected order ID to be 123, got: %d", order.ID)
	}
}

func TestOrderService_GetByID_NotFound(t *testing.T) {
	invClient := &fakeInventoryClient{}

	repo := &fakeOrderRepo{
		getByIDFunc: func(ctx context.Context, id int) (*model.Order, error) {
			return nil, errors.New("order not found")
		},
	}

	service := svc.NewOrderService(invClient, repo)

	order, err := service.GetByID(context.Background(), 999)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if order != nil {
		t.Errorf("expected nil order, got: %+v", order)
	}
}
