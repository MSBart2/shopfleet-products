# ShopFleet Products Service

Product catalog and inventory management for ShopFleet. Built with Go and Gin.

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/` | List/search products |
| GET | `/:id` | Get product by ID |
| POST | `/` | Create new product |
| PUT | `/:id` | Update product |
| DELETE | `/:id` | Delete product |
| GET | `/health` | Service health check |

## Query Parameters

- `query` — Search product names
- `category` — Filter by category
- `limit` — Results per page (default: 20)
- `offset` — Pagination offset

## Development

```bash
go mod download
go run .
```

Runs on port 3002 by default.

## Part of ShopFleet

This Go service demonstrates cross-language coordination in the ShopFleet microservices demo.
