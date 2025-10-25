package service

import (
	"context"
	"errors"
	"testing"

	"go-grpc-microservice/inventory-service/internal/model"

	"github.com/stretchr/testify/assert"
)

type mockRepo struct {
	getByProductIDFunc func(ctx context.Context, productID string) (*model.Product, error)
	reserveStockFunc   func(ctx context.Context, productID string, qty int32) error
	releaseStockFunc   func(ctx context.Context, productID string, qty int32) error
	updateStockFunc    func(ctx context.Context, productID int, stock int32) error
}

func (m *mockRepo) GetByProductID(ctx context.Context, productID string) (*model.Product, error) {
	if m.getByProductIDFunc == nil {
		return nil, nil
	}
	return m.getByProductIDFunc(ctx, productID)
}
func (m *mockRepo) ReserveStock(ctx context.Context, productID string, qty int32) error {
	if m.reserveStockFunc == nil {
		return nil
	}
	return m.reserveStockFunc(ctx, productID, qty)
}
func (m *mockRepo) ReleaseStock(ctx context.Context, productID string, qty int32) error {
	if m.releaseStockFunc == nil {
		return nil
	}
	return m.releaseStockFunc(ctx, productID, qty)
}
func (m *mockRepo) UpdateStock(ctx context.Context, productID int, stock int32) error {
	if m.updateStockFunc == nil {
		return nil
	}
	return m.updateStockFunc(ctx, productID, stock)
}

func TestInventoryService_CheckStock(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := &mockRepo{
			getByProductIDFunc: func(ctx context.Context, productID string) (*model.Product, error) {
				assert.Equal(t, "123", productID)
				return &model.Product{ID: 123, Name: "Product 123", Stock: 10}, nil
			},
		}
		svc := NewInventoryService(repo)
		ok, qty, err := svc.CheckStock(context.Background(), "123")
		assert.NoError(t, err)
		assert.True(t, ok)
		assert.Equal(t, int32(10), qty)
	})

	t.Run("error", func(t *testing.T) {
		expectedErr := errors.New("db error")
		repo := &mockRepo{
			getByProductIDFunc: func(ctx context.Context, productID string) (*model.Product, error) {
				return nil, expectedErr
			},
		}
		svc := NewInventoryService(repo)
		ok, qty, err := svc.CheckStock(context.Background(), "123")
		assert.Error(t, err)
		assert.False(t, ok)
		assert.Equal(t, int32(0), qty)
		assert.Equal(t, expectedErr, err)
	})
}

func TestInventoryService_ReserveStock(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := &mockRepo{
			reserveStockFunc: func(ctx context.Context, productID string, qty int32) error {
				assert.Equal(t, "123", productID)
				assert.Equal(t, int32(5), qty)
				return nil
			},
		}
		svc := NewInventoryService(repo)
		err := svc.ReserveStock(context.Background(), "123", 5)
		assert.NoError(t, err)
	})

	t.Run("insufficient stock", func(t *testing.T) {
		repo := &mockRepo{
			reserveStockFunc: func(ctx context.Context, productID string, qty int32) error {
				return errors.New("insufficient stock")
			},
		}
		svc := NewInventoryService(repo)
		err := svc.ReserveStock(context.Background(), "123", 5)
		assert.Error(t, err)
		assert.Equal(t, "insufficient stock", err.Error())
	})
}
