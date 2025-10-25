# Docker Deployment

This folder contains Docker configuration.

## Quick Start

### 1. Start all services
```bash
cd deployments
docker-compose up -d
```

This will start:
- PostgreSQL (port 5432)
- inventory-service (gRPC on port 50052)
- order-service (REST on port 8800)

**Note**: Database schemas and seed data are automatically created by each service on startup via auto-migrations. No manual database setup required!

### 2. Check service status
```bash
docker-compose ps
```

### 3. View logs
```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f order-service
docker-compose logs -f inventory-service
docker-compose logs -f postgres
```

### 4. Test the API
```bash
# Create an order
curl -X POST http://localhost:8800/api/orders \
  -H "Content-Type: application/json" \
  -d '{"product_id": 1, "quantity": 2}'

# Get order by ID
curl http://localhost:8800/api/orders/1
```

### 5. Stop all services
```bash
docker-compose down
```

### 6. Stop and remove volumes (reset databases)
```bash
docker-compose down -v
```


## Configuration

Environment variables are configured in `docker-compose.yml`. You can override them by creating a `.env` file:

```bash
cp .env.example .env
# Edit .env with your values
```

## Troubleshooting

### Port already in use
If ports 5432, 8800, or 50052 are already in use, you can change them in `docker-compose.yml`:

```yaml
ports:
  - "5433:5432"  # Use 5433 instead of 5432
```

### Database connection issues
Check if PostgreSQL is healthy:
```bash
docker-compose exec postgres pg_isready -U postgres
```

### Rebuild services after code changes
```bash
docker-compose up -d --build
```

### Access PostgreSQL directly
```bash
docker-compose exec postgres psql -U postgres -d order_db
docker-compose exec postgres psql -U postgres -d inventory_db
```

## Development Workflow

1. Make code changes in your editor
2. Rebuild and restart affected service:
   ```bash
   docker-compose up -d --build order-service
   # or
   docker-compose up -d --build inventory-service
   ```
3. View logs to debug:
   ```bash
   docker-compose logs -f order-service
   ```

## Clean Up

Remove all containers, networks, and volumes:
```bash
docker-compose down -v
docker system prune -a
```
