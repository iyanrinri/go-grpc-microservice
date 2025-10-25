package repository

import (
	"context"
	"errors"

	"go-grpc-microservice/inventory-service/internal/model"

	"github.com/jackc/pgx/v5"
)

type DB interface {
	QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row
	Begin(ctx context.Context) (pgx.Tx, error)
}

type InventoryRepository struct {
	db DB
}

func NewInventoryRepository(db DB) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) GetByProductID(ctx context.Context, productID string) (*model.Product, error) {
	row := r.db.QueryRow(ctx, "SELECT id, name, stock FROM products WHERE id = $1::int", productID)

	var product model.Product
	err := row.Scan(&product.ID, &product.Name, &product.Stock)
	if err == pgx.ErrNoRows {
		return nil, errors.New("product not found")
	}
	return &product, err
}

func (r *InventoryRepository) ReserveStock(ctx context.Context, productID string, qty int32) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var currentStock int32
	err = tx.QueryRow(ctx,
		"SELECT stock FROM products WHERE id = $1::int FOR UPDATE",
		productID,
	).Scan(&currentStock)

	if err == pgx.ErrNoRows {
		return errors.New("product not found")
	}
	if err != nil {
		return err
	}

	if currentStock < qty {
		return errors.New("insufficient stock")
	}

	newStock := currentStock - qty
	result, err := tx.Exec(ctx,
		"UPDATE products SET stock = $1, updated_at = NOW() WHERE id = $2::int",
		newStock, productID,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errors.New("product not found")
	}

	return tx.Commit(ctx)
}

func (r *InventoryRepository) ReleaseStock(ctx context.Context, productID string, qty int32) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var currentStock int32
	err = tx.QueryRow(ctx,
		"SELECT stock FROM products WHERE id = $1::int FOR UPDATE",
		productID,
	).Scan(&currentStock)

	if err == pgx.ErrNoRows {
		return errors.New("product not found")
	}
	if err != nil {
		return err
	}

	newStock := currentStock + qty
	result, err := tx.Exec(ctx,
		"UPDATE products SET stock = $1, updated_at = NOW() WHERE id = $2::int",
		newStock, productID,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errors.New("product not found")
	}

	return tx.Commit(ctx)
}

func (r *InventoryRepository) UpdateStock(ctx context.Context, productID int, stock int32) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	result, err := tx.Exec(ctx, "UPDATE products SET stock = $1, updated_at = NOW() WHERE id = $2", stock, productID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errors.New("product not found")
	}
	return tx.Commit(ctx)
}
