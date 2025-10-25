package model

type Product struct {
	ID        int64  `db:"id"`
	Name      string `db:"name"`
	Stock     int32  `db:"stock"`
	CreatedAt int64  `db:"created_at"`
	UpdatedAt int64  `db:"updated_at"`
}
