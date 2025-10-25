package config

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	DBUrl    string
	GRPCPort string
	DB       *pgxpool.Pool
}

func Load() *Config {
	cfg := &Config{
		DBUrl:    os.Getenv("DATABASE_URL"),
		GRPCPort: getEnv("GRPC_PORT", ":50052"),
	}
	return cfg
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func (c *Config) InitDB(ctx context.Context) error {
	if c.DBUrl == "" {
		log.Fatal("DATABASE_URL is not set. Inventory-service requires a database. Set DATABASE_URL and restart.")
	}

	db, err := pgxpool.New(ctx, c.DBUrl)
	if err != nil {
		return err
	}

	if err := db.Ping(ctx); err != nil {
		db.Close()
		return err
	}

	c.DB = db
	log.Println("Database connection established successfully")
	return nil
}

func (c *Config) RunMigrations(ctx context.Context) error {
	migrationSQL := `
	CREATE TABLE IF NOT EXISTS products (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255),
		stock INTEGER NOT NULL DEFAULT 0,
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW()
	);
	`
	if _, err := c.DB.Exec(ctx, migrationSQL); err != nil {
		return err
	}
	log.Println("Migration completed: products table")

	// Seed initial data
	seedStmts := []string{
		`INSERT INTO products (id, name, stock) VALUES (1, 'Product A', 10) ON CONFLICT (id) DO NOTHING;`,
		`INSERT INTO products (id, name, stock) VALUES (2, 'Product B', 20) ON CONFLICT (id) DO NOTHING;`,
		`INSERT INTO products (id, name, stock) VALUES (3, 'Product C', 30) ON CONFLICT (id) DO NOTHING;`,
	}
	for _, stmt := range seedStmts {
		if _, err := c.DB.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	log.Println("Seeded initial products data")

	return nil
}

func (c *Config) Close() {
	if c.DB != nil {
		c.DB.Close()
	}
}
