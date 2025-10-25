package repository

import (
	"context"
	"errors"

	"go-grpc-microservice/order-service/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderRepo struct {
	db *pgxpool.Pool
}

type OrderRepository interface {
	Save(ctx context.Context, o *model.Order) error
	GetByID(ctx context.Context, id int) (*model.Order, error)
	UpdateStatus(ctx context.Context, id int, status string) error
}

func NewOrderRepo(db *pgxpool.Pool) *OrderRepo {
	return &OrderRepo{db: db}
}

func (r *OrderRepo) SaveWithTx(ctx context.Context, tx pgx.Tx, o *model.Order) error {
	row := tx.QueryRow(ctx, `
		INSERT INTO orders (product_id, quantity, status)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`, o.ProductID, o.Quantity, o.Status)
	return row.Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt)
}

func (r *OrderRepo) Save(ctx context.Context, o *model.Order) error {
	row := r.db.QueryRow(ctx, `
		INSERT INTO orders (product_id, quantity, status)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`, o.ProductID, o.Quantity, o.Status)
	return row.Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt)
}

func (r *OrderRepo) GetByID(ctx context.Context, id int) (*model.Order, error) {
	row := r.db.QueryRow(ctx, `SELECT id, product_id, quantity, status, created_at, updated_at FROM orders WHERE id=$1`, id)
	var o model.Order
	if err := row.Scan(&o.ID, &o.ProductID, &o.Quantity, &o.Status, &o.CreatedAt, &o.UpdatedAt); err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *OrderRepo) UpdateStatus(ctx context.Context, id int, status string) error {
	ct, err := r.db.Exec(ctx, `UPDATE orders SET status=$1, updated_at=NOW() WHERE id=$2`, status, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.New("order not found")
	}
	return nil
}

func (r *OrderRepo) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.db.Begin(ctx)
}
