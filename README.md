# Multi-Branch Inventory & Order Management System

A Go + Gin + GORM + MySQL + Redis starter backend. Kafka and RabbitMQ are not used.

## Requirements
- Docker Desktop, or Go 1.24+, MySQL 8+, Redis 7+

## Run with Docker
```bash
cp .env.example .env
docker compose up --build
```
API: http://localhost:8080  
Health: `GET /health`

## Run locally without Docker
Set `.env` to use `127.0.0.1` for MySQL and Redis, then:
```bash
go mod tidy
go run ./cmd/api
```

## API quick start

### 1. Register
`POST /api/v1/auth/register`
```json
{"name":"Admin","email":"admin@example.com","password":"password123"}
```

### 2. Login
`POST /api/v1/auth/login`
```json
{"email":"admin@example.com","password":"password123"}
```
Copy `access_token`. Send it as `Authorization: Bearer <token>` for protected endpoints.

### 3. Create branch
`POST /api/v1/branches`
```json
{"name":"Chennai","code":"CHN","location":"Chennai"}
```

### 4. Create product
`POST /api/v1/products`
```json
{"sku":"IPHONE-15","name":"iPhone 15","description":"128GB","price":69999}
```

### 5. Set branch stock
`POST /api/v1/inventory`
```json
{"branch_id":1,"product_id":1,"quantity":10}
```

### 6. Create order
`POST /api/v1/orders`
```json
{"branch_id":1,"items":[{"product_id":1,"quantity":2}]}
```

### 7. Check inventory
`GET /api/v1/branches/1/inventory`

### 8. List orders
`GET /api/v1/orders`

### 9. Cancel order
`POST /api/v1/orders/1/cancel`

## Important starter-version notes
- This is a runnable learning MVP, not production-hardened software.
- Registration currently creates an admin user for local learning. Add admin-only authorization before exposing this publicly.
- Order creation uses a MySQL transaction and row-level locking to prevent overselling for the same inventory row.
- Redis caches the product list for 60 seconds and processes notification messages through a background worker.
- Add proper migrations, structured logging, pagination, idempotency keys, audit/stock movement records, rate limiting, graceful shutdown, and tests in later iterations.
- Monetary values are floats in this starter; use integer minor units (e.g. paise) or a decimal type before production.
