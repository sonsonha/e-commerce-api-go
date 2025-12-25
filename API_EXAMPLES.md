# API Documentation

Complete API reference with examples for the e-commerce backend.

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication

### 1. Register
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "full_name": "John Doe"
  }'
```

**Response:**
```json
{
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "full_name": "John Doe",
    "role": "user",
    "created_at": "2024-01-01T00:00:00Z"
  },
  "token": {
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc...",
    "expires_in": 900
  }
}
```

### 2. Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### 3. Get Current User
```bash
curl -X GET http://localhost:8080/api/v1/auth/me \
  -H "Authorization: Bearer <access_token>"
```

### 4. Refresh Token
```bash
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "<refresh_token>"
  }'
```

## Products

### 1. List Products (with Pagination, Filtering, Sorting)
```bash
# Get all products
curl -X GET "http://localhost:8080/api/v1/products"

# Pagination
curl -X GET "http://localhost:8080/api/v1/products?page=1&page_size=10"

# Filter by category
curl -X GET "http://localhost:8080/api/v1/products?category=electronics"

# Sort by price (ascending)
curl -X GET "http://localhost:8080/api/v1/products?sort_by=price&sort_order=asc"

# Combine: pagination + filter + sort
curl -X GET "http://localhost:8080/api/v1/products?page=1&page_size=20&category=electronics&sort_by=price&sort_order=desc"
```

**Response:**
```json
{
  "data": [
    {
      "id": "uuid",
      "name": "Product Name",
      "description": "Description",
      "price": 99.99,
      "stock": 100,
      "category": "electronics",
      "image_url": "https://...",
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 100,
    "total_pages": 5
  }
}
```

### 2. Get Product by ID
```bash
curl -X GET http://localhost:8080/api/v1/products/{product_id}
```

### 3. Create Product (Admin only)
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Authorization: Bearer <admin_access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "New Product",
    "description": "Product description",
    "price": 199.99,
    "stock": 50,
    "category": "electronics",
    "image_url": "https://example.com/image.jpg"
  }'
```

**Status Code:** `201 Created`

### 4. Update Product (Admin only)
```bash
curl -X PUT http://localhost:8080/api/v1/products/{product_id} \
  -H "Authorization: Bearer <admin_access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Product Name",
    "price": 249.99,
    "stock": 75
  }'
```

**Note:** PUT replaces the entire resource. Fields not provided will be set to zero values.

### 5. Delete Product (Admin only)
```bash
curl -X DELETE http://localhost:8080/api/v1/products/{product_id} \
  -H "Authorization: Bearer <admin_access_token>"
```

**Status Code:** `200 OK`

### 6. Get Top Products (Leaderboard)
```bash
curl -X GET "http://localhost:8080/api/v1/products/top?limit=10"
```

## Orders

### 1. Create Order
```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {
        "product_id": "product-uuid-1",
        "quantity": 2
      },
      {
        "product_id": "product-uuid-2",
        "quantity": 1
      }
    ],
    "shipping_address": "123 Main St, City, Country"
  }'
```

**Status Code:** `201 Created`

**Note:** 
- Order is created within a transaction
- Stock is automatically decremented
- If stock is insufficient, transaction will rollback

### 2. List Orders (current user)
```bash
curl -X GET "http://localhost:8080/api/v1/orders?page=1&page_size=10" \
  -H "Authorization: Bearer <access_token>"
```

**Response:**
```json
{
  "data": [
    {
      "id": "uuid",
      "user_id": "uuid",
      "total_amount": 299.98,
      "status": "pending",
      "shipping_address": "123 Main St",
      "created_at": "2024-01-01T00:00:00Z",
      "items": [
        {
          "id": "uuid",
          "product_id": "uuid",
          "quantity": 2,
          "price": 99.99,
          "product": {
            "id": "uuid",
            "name": "Product Name",
            ...
          }
        }
      ]
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 10,
    "total": 5,
    "total_pages": 1
  }
}
```

### 3. Get Order by ID
```bash
curl -X GET http://localhost:8080/api/v1/orders/{order_id} \
  -H "Authorization: Bearer <access_token>"
```

### 4. Update Order Status
```bash
curl -X PATCH http://localhost:8080/api/v1/orders/{order_id}/status \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "processing"
  }'
```

**Valid statuses:**
- `pending` → `processing` or `cancelled`
- `processing` → `completed` or `cancelled`
- `completed` and `cancelled` cannot be updated

## Health Check

```bash
curl -X GET http://localhost:8080/health
```

**Response:**
```json
{
  "status": "ok",
  "database": true,
  "redis": true
}
```

## Error Responses

### 400 Bad Request
```json
{
  "error": "invalid request body",
  "details": "validation error message"
}
```

### 401 Unauthorized
```json
{
  "error": "invalid or expired token"
}
```

### 403 Forbidden
```json
{
  "error": "forbidden: admin access required"
}
```

### 404 Not Found
```json
{
  "error": "product with id xxx not found"
}
```

### 500 Internal Server Error
```json
{
  "error": "internal server error"
}
```

## Notes

1. **Authentication**: Most endpoints (except register, login, list products) require Bearer token
2. **Admin Routes**: Some routes are admin-only (create/update/delete products)
3. **Pagination**: Default page=1, page_size=20, max page_size=100
4. **Transactions**: Order creation uses transactions to ensure atomicity
5. **Caching**: Product details are cached in Redis with 5-minute TTL
