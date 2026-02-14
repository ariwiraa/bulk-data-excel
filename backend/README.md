# Backend - Bulk Excel Data Importer

Go-based backend server for asynchronous bulk data processing with job queue architecture.

## 📋 Overview

This backend provides REST APIs for file upload, job management, and a background worker system for processing Excel files asynchronously using Redis/Asynq.

## 🛠️ Tech Stack

- **Go**: 1.21+
- **Web Framework**: Gin
- **Job Queue**: Asynq (Redis)
- **Database**: PostgreSQL 15+
- **ORM**: database/sql (native)
- **Excel Parser**: Excelize (streaming mode)
- **Migration**: golang-migrate
- **Validation**: go-playground/validator

## 🏗️ Architecture

```
cmd/
├── server/     # HTTP API server
└── worker/     # Background job processor

internal/
├── handler/    # HTTP request handlers
├── service/    # Business logic layer
├── repository/ # Database access layer
├── worker/     # Job processing logic
├── model/      # Data structures
└── config/     # Configuration

pkg/
├── database/   # DB connection utilities
├── redis/      # Redis client utilities
└── validator/  # Custom validators
```

## 🚀 Getting Started

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- Make (optional)

### Setup

#### 1. Start infrastructure

```bash
docker-compose up -d
```

This starts:
- PostgreSQL on `localhost:5432`
- Redis on `localhost:6379`

#### 2. Configure environment

```bash
cp .env.example .env
```

Edit `.env` with your configuration:

```env
PORT=8080
GIN_MODE=debug

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=bulk_data_excel

REDIS_ADDR=localhost:6379
REDIS_PASSWORD=

UPLOAD_DIR=./uploads
MAX_FILE_SIZE=104857600
```

#### 3. Install dependencies

```bash
go mod download
```

#### 4. Run migrations

```bash
# Using migrate CLI
migrate -path migrations -database "postgresql://postgres:postgres@localhost:5432/bulk_data_excel?sslmode=disable" up

# Or using make
make migrate-up
```

#### 5. Start servers

```bash
# Terminal 1: API Server
go run ./cmd/server/main.go

# Terminal 2: Worker
go run ./cmd/worker/main.go
```

API server runs on `http://localhost:8080`

## 📡 API Endpoints

### File Upload

```http
POST /api/upload
Content-Type: multipart/form-data

{
  "file": <excel-file>
}
```

**Response:**
```json
{
  "job_id": "uuid-string",
  "filename": "data.xlsx",
  "status": "pending"
}
```

### Get All Jobs

```http
GET /api/jobs
```

**Response:**
```json
{
  "jobs": [
    {
      "id": "uuid",
      "filename": "data.xlsx",
      "status": "completed",
      "total_rows": 1000,
      "processed_rows": 1000,
      "success_count": 950,
      "error_count": 50,
      "created_at": "2024-01-01T10:00:00Z",
      "updated_at": "2024-01-01T10:05:00Z"
    }
  ],
  "total": 1
}
```

### Get Job Details

```http
GET /api/jobs/:id
```

**Response:**
```json
{
  "id": "uuid",
  "filename": "data.xlsx",
  "status": "completed",
  "total_rows": 1000,
  "processed_rows": 1000,
  "success_count": 950,
  "error_count": 50,
  "created_at": "2024-01-01T10:00:00Z",
  "updated_at": "2024-01-01T10:05:00Z"
}
```

### Get Job Errors

```http
GET /api/jobs/:id/errors?page=1&limit=20
```

**Response:**
```json
{
  "errors": [
    {
      "id": "uuid",
      "job_id": "uuid",
      "row_number": 15,
      "error_message": "Invalid email format",
      "row_data": "{\"name\":\"John\",\"email\":\"invalid\"}",
      "created_at": "2024-01-01T10:02:00Z"
    }
  ],
  "total": 50,
  "page": 1,
  "limit": 20
}
```

### Download Error Report

```http
GET /api/jobs/:id/download-report
```

Returns CSV file with all failed rows and error messages.

## 🗄️ Database Schema

### jobs

```sql
CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    filename VARCHAR(255) NOT NULL,
    file_path TEXT NOT NULL,
    status VARCHAR(50) NOT NULL,
    total_rows INTEGER DEFAULT 0,
    processed_rows INTEGER DEFAULT 0,
    success_count INTEGER DEFAULT 0,
    error_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### job_errors

```sql
CREATE TABLE job_errors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    row_number INTEGER NOT NULL,
    error_message TEXT NOT NULL,
    row_data JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### customers (example data table)

```sql
CREATE TABLE customers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(50),
    address TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## ⚙️ Background Worker

### Job Processing Flow

1. **Receive Task**: Worker dequeues task from Redis
2. **Fetch File**: Load Excel file from disk/storage
3. **Stream Parse**: Use Excelize streaming API for memory efficiency
4. **Validate**: Check each row against business rules
5. **Batch Insert**: Insert valid rows in batches (100-500 rows)
6. **Log Errors**: Save invalid rows to `job_errors` table
7. **Update Progress**: Update job status and statistics
8. **Cleanup**: Delete uploaded file after processing

### Worker Configuration

```go
// cmd/worker/main.go
srv := asynq.NewServer(
    asynq.RedisClientOpt{Addr: "localhost:6379"},
    asynq.Config{
        Concurrency: 10,  // Number of concurrent workers
        Queues: map[string]int{
            "critical": 6,
            "default":  3,
            "low":      1,
        },
    },
)
```

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests for specific package
go test ./internal/service/...

# Run with verbose output
go test -v ./...
```

## 📝 Development

### Adding New Validation Rules

```go
// internal/worker/validator.go
func (v *RowValidator) Validate(row CustomerRow) error {
    if row.Email == "" {
        return errors.New("email is required")
    }
    
    if !isValidEmail(row.Email) {
        return errors.New("invalid email format")
    }
    
    // Add custom rules here
    
    return nil
}
```

### Adding New API Endpoints

1. Create handler in `internal/handler/`
2. Add route in `cmd/server/main.go`
3. Implement business logic in `internal/service/`
4. Add repository methods if needed

### Database Migrations

```bash
# Create new migration
migrate create -ext sql -dir migrations -seq add_new_table

# Run migrations
migrate -path migrations -database $DATABASE_URL up

# Rollback
migrate -path migrations -database $DATABASE_URL down 1
```

## 🐛 Troubleshooting

### Worker not processing jobs

1. Check Redis connection: `redis-cli ping`
2. Check worker logs for errors
3. Verify job is in Redis queue: `redis-cli LLEN asynq:default`

### Database connection errors

1. Verify PostgreSQL is running: `docker ps`
2. Check credentials in `.env`
3. Test connection: `psql -h localhost -U postgres -d bulk_data_excel`

### File upload fails

1. Check upload directory exists and has write permissions
2. Verify `MAX_FILE_SIZE` in `.env`
3. Check disk space

## 📦 Dependencies

Main dependencies:

```go
github.com/gin-gonic/gin           // Web framework
github.com/hibiken/asynq           // Job queue
github.com/lib/pq                  // PostgreSQL driver
github.com/xuri/excelize/v2        // Excel parser
github.com/go-playground/validator // Validation
github.com/joho/godotenv          // Environment variables
github.com/google/uuid            // UUID generation
```

## 🚀 Deployment

### Build

```bash
# Build API server
go build -o bin/server ./cmd/server

# Build worker
go build -o bin/worker ./cmd/worker
```

### Run in production

```bash
# Set production environment
export GIN_MODE=release

# Run server
./bin/server

# Run worker
./bin/worker
```

### Docker (optional)

```bash
# Build image
docker build -t bulk-excel-backend .

# Run container
docker run -p 8080:8080 --env-file .env bulk-excel-backend
```

## 📄 License

Private and proprietary.
