package service

import (
	"context"
	"fmt"

	"go-grpc-microservice/order-service/internal/grpcclient"
	"go-grpc-microservice/order-service/internal/model"
	"go-grpc-microservice/order-service/internal/repository"

	"github.com/jackc/pgx/v5"
)

type OrderService struct {
	inv  grpcclient.InventoryAPI
	repo repository.OrderRepository
}

func NewOrderService(inv grpcclient.InventoryAPI, repo repository.OrderRepository) *OrderService {
	return &OrderService{inv: inv, repo: repo}
}

func (s *OrderService) CreateOrder(ctx context.Context, productID, qty int) (*model.Order, error) {
	available, err := s.inv.CheckStock(ctx, int32(productID))
	fmt.Println("Is Available")
	fmt.Println(available)
	fmt.Println(int32(productID))
	if err != nil {
		return nil, fmt.Errorf("failed to check stock: %w", err)
	}

	order := &model.Order{ProductID: productID, Quantity: qty}

	if int32(qty) > available {
		order.Status = "rejected"
		_ = s.repo.Save(ctx, order)
		return order, nil
	}

	ok, _, err := s.inv.ReserveStock(ctx, int32(productID), int32(qty))
	if err != nil || !ok {
		order.Status = "rejected"
		_ = s.repo.Save(ctx, order)
		if err != nil {
			return order, fmt.Errorf("failed to reserve stock: %w", err)
		}
		return order, nil
	}

	order.Status = "confirmed"
	if txRepo, ok := s.repo.(interface {
		BeginTx(ctx context.Context) (pgx.Tx, error)
		SaveWithTx(ctx context.Context, tx pgx.Tx, o *model.Order) error
		Save(ctx context.Context, o *model.Order) error
	}); ok {
		tx, err := txRepo.BeginTx(ctx)
		if err != nil {
			if err2 := txRepo.Save(ctx, order); err2 != nil {
				return nil, err2
			}
			return order, nil
		}
		defer tx.Rollback(ctx)

		if err := txRepo.SaveWithTx(ctx, tx, order); err != nil {
			return nil, err
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, err
		}
	} else {
		if err := s.repo.Save(ctx, order); err != nil {
			return nil, err
		}
	}
	return order, nil
}

func (s *OrderService) GetByID(ctx context.Context, id int) (*model.Order, error) {
	return s.repo.GetByID(ctx, id)
}
