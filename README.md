# Go API

A simple REST API built with Go to study core concepts including clean architecture, database integration, and containerization.

## Tech Stack

- **Go** with Gin framework
- **PostgreSQL** database
- **Docker** & Docker Compose

## Architecture

The project follows clean architecture principles:

```
├── cmd/           # Application entry point
├── controllers/   # HTTP handlers
├── usecases/      # Business logic
├── repositories/  # Data access layer
├── models/        # Data structures
└── db/           # Database connection
```

## Endpoints

- `GET /ping` - Health check
- `GET /products` - List all products
- `POST /products` - Create a new product
- `GET /products/:id` - Get product by ID

## Running

```bash
# Start the application and database
docker-compose up -d

# API will be available at http://localhost:8000
```

## Example Usage

```bash
# Create a product
curl -X POST http://localhost:8000/products \
  -H "Content-Type: application/json" \
  -d '{"product_name": "Sample Product", "price": 29.99}'

# Get all products
curl http://localhost:8000/products
```