## System Overview

A backend microservices system for order and inventory management using:
- HTTP REST (order-service) for client-facing APIs
- gRPC (inventory-service) for inter-service communication
- PostgreSQL for persistence

### Key Design Decisions

#### 1. Communication Protocol
- **REST for external clients**: Provides a simple, widely-adopted interface for client applications
- **gRPC for inter-service communication**: Offers high performance, type safety via Protocol Buffers, and built-in support for streaming and bidirectional communication

#### 2. Data Consistency
- **Pessimistic Locking**: Uses `SELECT ... FOR UPDATE` in inventory-service to prevent race conditions during concurrent stock operations
- **Database Transactions**: order-service wraps order creation and stock reservation in a transaction to ensure atomicity
- **Product Row Locking**: During order creation, the product row is locked until the order is committed, preventing overselling

#### 3. Error Handling & Resilience
- **Per-request timeouts**: Each gRPC call has a 2-second timeout to prevent indefinite waiting
- **Retry logic with exponential backoff**: Failed gRPC calls are retried up to 3 times (100ms, 200ms, 400ms backoff)
- **Graceful degradation**: Orders are saved as "rejected" if stock checks or reservations fail, maintaining audit trail

#### 4. Clean Architecture
Each service follows clean architecture principles:
- **Handler layer**: HTTP/gRPC request handling
- **Service layer**: Business logic
- **Repository layer**: Data persistence abstraction
- **Model layer**: Domain entities
- **Config layer**: Environment and infrastructure setup

#### 5. Database Migrations
- Automatic schema creation on startup
- Seed data for demo/testing purposes

### Trade-offs

#### Chosen: Synchronous gRPC over Event-Driven
- **Pro**: Simpler flow, immediate feedback, easier debugging
- **Pro**: Strong consistency guarantees
- **Con**: Tighter coupling between services
- **Con**: Potential for cascading failures (mitigated with timeouts and retries)

#### Chosen: Pessimistic Locking over Optimistic
- **Pro**: Prevents race conditions completely
- **Pro**: Simpler conflict resolution
- **Con**: Reduced concurrency under high load
- **Con**: Potential for lock contention


### Architecture

- order-service (REST)
  - Receives client requests to create and query orders
  - Calls inventory-service via gRPC to check and reserve stock
  - Persists orders with status: "confirmed" or "rejected"

- inventory-service (gRPC)
  - Manages products and stock levels
  - Performs atomic stock reserve/release with row-level locking

High-level flow for Create Order:
1) Client → POST /api/orders (order-service)
2) order-service → gRPC CheckStock to inventory-service
3) If sufficient: order-service → gRPC ReserveStock
4) order-service → Save order with status confirmed; otherwise save as rejected

## Services

### Order Service
Tech Stack: Go, net/http, pgx/v5, PostgreSQL

Responsibilities:
- Accept order creation via REST
- Call inventory-service (gRPC) to check/reserve stock
- Persist orders and expose query endpoint

Endpoints:
- POST `/api/orders` — Create a new order
  - Request JSON: `{ "product_id": number, "quantity": number }`
  - Response JSON: Order with fields `{ id, product_id, quantity, status, created_at, updated_at }`
- GET `/api/orders/{id}` — Retrieve order by numeric id

Environment Variables:
```env
# Required
DATABASE_URL=postgresql://<user>:<pass>@localhost:5432/order_db

# Optional with defaults
INVENTORY_GRPC_ADDR=localhost:50052
HTTP_PORT=:8800
```

---

### Inventory Service
Technology: Go, gRPC, pgx/v5, PostgreSQL

Responsibilities:
- Manage product inventory (stock levels)
- Expose gRPC endpoints for stock operations
- Use SELECT FOR UPDATE for row-level locks during Reserve/Release

gRPC Methods (see `inventory-service/proto/inventory.proto`):
- `CheckStock(CheckStockRequest) returns (CheckStockResponse)`
- `ReserveStock(ReserveStockRequest) returns (ReserveStockResponse)`
- `ReleaseStock(ReleaseStockRequest) returns (ReleaseStockResponse)`

Environment Variables:
```env
# Required
DATABASE_URL=postgresql://<user>:<pass>@localhost:5432/inventory_db

# Optional with defaults
GRPC_PORT=:50052
```

Database (auto-migrated on startup):
- products(id SERIAL PK, name TEXT, stock INT, created_at, updated_at)
- Seeds: three demo products (IDs 1..3)

---

## Quick Start

### Prerequisites
- Go 1.20+
- Docker & Docker Compose (recommended)
- PostgreSQL 14+ (if not using Docker)

### Option 1: Docker Compose (Recommended)

The easiest way to run the entire stack locally:

```bash
cd deployments
docker-compose up -d
```

This will start:
- PostgreSQL with both databases (order_db, inventory_db)
- inventory-service (gRPC on port 50052)
- order-service (REST on port 8800)

Check status:
```bash
docker-compose ps
docker-compose logs -f
```

Test the API:
```bash
# Create order
curl -X POST http://localhost:8800/api/orders \
  -H "Content-Type: application/json" \
  -d '{"product_id": 1, "quantity": 2}'

# Get order
curl http://localhost:8800/api/orders/1
```

Stop services:
```bash
docker-compose down
```

For more details, see [deployments/README.md](deployments/README.md)

---

### Option 2: Manual Setup (Development)

#### Database

Ensure Postgres is running and databases exist:
- order DB: order_db
- inventory DB: inventory_db

Example (Docker):
```bash
# Start a local Postgres
docker run --name pg -e POSTGRES_PASSWORD=secret123 -p 5432:5432 -d postgres:15

# Create DBs
docker exec -it pg psql -U postgres -c 'CREATE DATABASE order_db;'
docker exec -it pg psql -U postgres -c 'CREATE DATABASE inventory_db;'
```

#### Running Services

1) Run inventory-service (gRPC):
```bash
cd inventory-service
export DATABASE_URL=postgresql://postgres:secret123@localhost:5432/inventory_db
export GRPC_PORT=:50052
go run ./cmd/main.go
```

2) Run order-service (REST):
```bash
cd order-service
export DATABASE_URL=postgresql://postgres:secret123@localhost:5432/order_db
export INVENTORY_GRPC_ADDR=localhost:50052
export HTTP_PORT=:8800
go run ./cmd/main.go
```

3) Try the API:
```bash
# Create order
curl -s -X POST http://localhost:8800/api/orders \
  -H "Content-Type: application/json" \
  -d '{"product_id": 1, "quantity": 2}' | jq

# Get order by id (replace 1 with returned id)
curl -s http://localhost:8800/api/orders/1 | jq
```

---

## Testing

Run all tests:
```bash
# Order service
cd order-service
go test ./... -v

# Inventory service
cd inventory-service
go test ./... -v
```

---

### gRPC Protocol Buffers

Regenerate gRPC code after modifying `.proto` files:

```bash
cd inventory-service
protoc --go_out=. --go-grpc_out=. proto/inventory.proto
```

---

## Monitoring & Debugging

### Database
Connect to PostgreSQL for debugging:
```bash
docker exec -it pg psql -U postgres -d order_db
docker exec -it pg psql -U postgres -d inventory_db
```

---

## Additional Documentation

See `docs/` for detailed specifications:
- `API_DOCUMENTATION.md` — REST endpoints with curl examples
- `SYSTEM_DESIGN_DIAGRAM.md` — Architecture diagram and flow
- `ERD.md` — Entity relationship diagrams
- `swagger.json` — OpenAPI 3.0 specification
