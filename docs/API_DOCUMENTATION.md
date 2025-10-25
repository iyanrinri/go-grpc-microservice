# API Documentation

## Order Service (REST)

### Create Order
- **Endpoint:** `POST /api/orders`
- **Request Body:**
  ```json
  {
    "product_id": 1,
    "quantity": 2
  }
  ```
- **Curl Example:**
  ```bash
  curl -X POST http://localhost:8800/api/orders \
    -H "Content-Type: application/json" \
    -d '{"product_id": 1, "quantity": 2}'
  ```
- **Response:**
  - `201 Created` (success)
  - `400 Bad Request` (invalid input)
  - `500 Internal Server Error` (server error)
  - `404 Not Found` (if product/order not found)
  - **Body:**
    ```json
    {
      "id": 1,
      "product_id": 1,
      "quantity": 2,
      "status": "confirmed",
      "created_at": "2025-10-20T10:00:00Z",
      "updated_at": "2025-10-20T10:00:00Z"
    }
    ```

### Get Order By ID
- **Endpoint:** `GET /api/orders/{id}`
- **Curl Example:**
  ```bash
  curl http://localhost:8800/api/orders/1
  ```
- **Response:**
  - `200 OK` (found)
  - `404 Not Found` (not found)
  - `500 Internal Server Error` (server error)
  - **Body:**
    ```json
    {
      "id": 1,
      "product_id": 1,
      "quantity": 2,
      "status": "confirmed",
      "created_at": "2025-10-20T10:00:00Z",
      "updated_at": "2025-10-20T10:00:00Z"
    }
    ```

## Inventory Service (gRPC)

See `inventory-service/proto/inventory.proto` for gRPC service and message definitions.

- `CheckStock(CheckStockRequest) returns (CheckStockResponse)`
- `ReserveStock(ReserveStockRequest) returns (ReserveStockResponse)`
- `ReleaseStock(ReleaseStockRequest) returns (ReleaseStockResponse)`

---

## Error Response Format
All errors are returned as JSON:
```json
{
  "error": "error message"
}
```

---

## See Also
- [Swagger/OpenAPI Spec](swagger.json)
