package config

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	DatabaseURL       string
	InventoryGRPCAddr string
	HTTPPort          string
	DB                *pgxpool.Pool
}

func Load() *Config {
	return &Config{
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		InventoryGRPCAddr: getEnv("INVENTORY_GRPC_ADDR", "localhost:50052"),
		HTTPPort:          getEnv("HTTP_PORT", ":8800"),
	}
}

func (c *Config) InitDB(ctx context.Context) error {
	if c.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is not set. Order-service requires a database. Set DATABASE_URL and restart.")
	}

	db, err := pgxpool.New(ctx, c.DatabaseURL)
	if err != nil {
		return err
	}

	if err := db.Ping(ctx); err != nil {
		db.Close()
		return err
	}

	c.DB = db
	log.Println("Database connection established")
	return nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func (c *Config) RunMigrations(ctx context.Context) error {
	migrationSQL := `
	CREATE TABLE IF NOT EXISTS orders (
		id SERIAL PRIMARY KEY,
		product_id INTEGER NOT NULL,
		quantity INTEGER NOT NULL,
		status VARCHAR(32) NOT NULL,
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW()
	);
	`
	if _, err := c.DB.Exec(ctx, migrationSQL); err != nil {
		return err
	}
	log.Println("Migration completed: orders table")

	return nil
}

func (c *Config) Close() {
	if c.DB != nil {
		c.DB.Close()
	}
}
