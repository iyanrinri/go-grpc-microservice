package repository

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v2"
	"github.com/stretchr/testify/assert"
)

func TestInventoryRepository_GetByProductID(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()

	repo := NewInventoryRepository(mock)

	t.Run("success", func(t *testing.T) {
		mock.ExpectQuery("SELECT id, name, stock FROM products WHERE id = \\$1::int").
			WithArgs("1").
			WillReturnRows(pgxmock.NewRows([]string{"id", "name", "stock"}).AddRow(int64(1), "Laptop ASUS", int32(10)))

		inv, err := repo.GetByProductID(context.Background(), "1")
		assert.NoError(t, err)
		assert.NotNil(t, inv)
		assert.Equal(t, int64(1), inv.ID)
		assert.Equal(t, int32(10), inv.Stock)
	})

	t.Run("not found", func(t *testing.T) {
		mock.ExpectQuery("SELECT id, name, stock FROM products WHERE id = \\$1::int").
			WithArgs("not-found").
			WillReturnError(pgx.ErrNoRows)

		inv, err := repo.GetByProductID(context.Background(), "not-found")
		assert.Error(t, err)
		assert.Nil(t, inv)
	})
}

func TestInventoryRepository_UpdateStock(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()

	repo := NewInventoryRepository(mock)

	t.Run("success", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec("UPDATE products SET stock =").
			WithArgs(int32(15), 1).
			WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		mock.ExpectCommit()

		err := repo.UpdateStock(context.Background(), 1, int32(15))
		assert.NoError(t, err)
	})

	t.Run("not found", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec("UPDATE products SET stock =").
			WithArgs(int32(15), 99).
			WillReturnResult(pgxmock.NewResult("UPDATE", 0))
		mock.ExpectRollback()

		err := repo.UpdateStock(context.Background(), 99, int32(15))
		assert.Error(t, err)
		assert.Equal(t, "product not found", err.Error())
	})
}
