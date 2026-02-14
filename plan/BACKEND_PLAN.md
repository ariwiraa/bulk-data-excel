# Backend Implementation Plan

## 1. Technology Stack
- **Language:** Go (Golang) 1.22+
- **Framework:** Gin (HTTP Web Framework)
- **Database:** PostgreSQL (with `pgx` driver)
- **Job Queue:** Asynq (Redis-backed persistent task queue)
- **Caching/Brokering:** Redis
- **Excel Processing:** `github.com/xuri/excelize/v2`
- **Real-time Updates:** Server-Sent Events (SSE) or WebSocket (`github.com/gorilla/websocket`)
- **Logging:** Zap or Logrus (Structured Logging)
- **Configuration:** Viper

## 2. System Architecture
We will follow **Clean Architecture** or **Hexagonal Architecture** principles to separate concerns.

```text
cmd/
  server/       # Main entry point for HTTP server
  worker/       # Main entry point for Async Worker
internal/
  core/
    domain/     # Entities & Business Rules
    ports/      # Interfaces (Repositories, Services)
  adapter/
    handler/    # HTTP Handlers
    repository/ # Database implementations
    worker/     # Asynq task handlers
  service/      # Application logic (Use Cases)
pkg/            # Shared utilities (logger, errors, validator)
```

## 3. Database Schema (PostgreSQL)

### Tables
1.  **jobs**
    *   `id` (UUID, PK)
    *   `filename` (VARCHAR)
    *   `total_rows` (INT)
    *   `processed_rows` (INT)
    *   `status` (ENUM: pending, processing, completed, failed)
    *   `error_summary` (TEXT)
    *   `created_at` (TIMESTAMP)
    *   `updated_at` (TIMESTAMP)

2.  **job_errors**
    *   `id` (BigSerial, PK)
    *   `job_id` (UUID, FK)
    *   `row_number` (INT)
    *   `error_message` (TEXT)
    *   `raw_data` (JSONB) - Snapshot of the failed row data

3.  **imported_data** (Example target table)
    *   `id` (UUID, PK)
    *   `job_id` (UUID, FK) - Traceability
    *   ... (Business columns)

## 4. Job Queue Workflow (Asynq)

1.  **Task Enqueueing**:
    *   Client uploads/posts file.
    *   Server saves file to temp storage (or S3).
    *   Server creates `job` record (Status: `pending`).
    *   Server enqueues `task:process_excel_file` with `job_id` and `file_path`.

2.  **Task Processing (Worker)**:
    *   Worker picks up task.
    *   Updates `job` status to `processing`.
    *   Streams Excel rows (using Excelize Streaming API to keep memory low).
    *   **Validation**: Validate each row against rules.
    *   **Batch Insert**: Valid rows are collected into batches (e.g., 1000 rows).
    *   **Error Logging**: Invalid rows are logged to `job_errors`.
    *   **Progress Update**: Update `processed_rows` in Redis/DB periodically for UI feedback.
    *   **Completion**: Update `job` status to `completed` or `failed`.

## 5. API Endpoints

### Upload
- `POST /api/v1/upload`
  - Body: `multipart/form-data` (`file`)
  - Response: `{ job_id: "...", status: "pending" }`

### Job Management
- `GET /api/v1/jobs` - List recent upload jobs.
- `GET /api/v1/jobs/:id` - Get detail status & progress.
- `GET /api/v1/jobs/:id/errors` - Get validation errors for a job.
- `GET /api/v1/jobs/:id/download-report` - Generate and download error report (Excel/CSV).

### Real-time
- `GET /api/v1/events` (SSE) - Subscribe to job updates.

## 6. Key Considerations
- **Memory Management**: Use Excelize's `GetServerRows` (streaming reader) to handle 100MB+ files without OOM.
- **Transaction Safety**: Use database transactions for batch inserts.
- **Idempotency**: Ensure re-processing a job doesn't duplicate data (if applicable).
