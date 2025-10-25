# System Design Diagram

```
+-------------------+         gRPC          +----------------------+
|                   |  <----------------->  |                      |
|   order-service   |                       |  inventory-service   |
|                   |                       |                      |
+-------------------+                       +----------------------+
        |   ^                                        |   ^
        |   |                                        |   |
        v   |                                        v   |
     [PostgreSQL]                                  [PostgreSQL]
      order_db                                     inventory_db
```

## Description
- **order-service**: Exposes REST API for clients. Handles order creation and queries. Talks to inventory-service via gRPC for stock checks and reservations. Persists orders in its own PostgreSQL database.
- **inventory-service**: Exposes gRPC API for stock operations. Handles stock checks, reservations, and releases. Persists products and stock in its own PostgreSQL database.

## Flow
1. Client calls `order-service` REST API to create an order.
2. `order-service` calls `inventory-service` via gRPC to check and reserve stock.
3. If successful, order is saved as `confirmed`; otherwise, as `rejected`.
4. Each service manages its own database and schema.

## Concurrency & Consistency
- Pessimistic locking (`SELECT ... FOR UPDATE`) is used in inventory-service to prevent race conditions on stock updates.
- order-service uses DB transactions to ensure order creation and stock reservation are atomic.

## Tech Stack
- Go, gRPC, REST (net/http), PostgreSQL, pgx/v5

---

For more details, see:
- [API Documentation](API_DOCUMENTATION.md)
- [ERD](ERD.md)
- [Swagger Spec](swagger.json)
