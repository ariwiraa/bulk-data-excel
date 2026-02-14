# Backend Actionable Todos

This document breaks down the backend implementation into atomic, actionable steps. Follow the order to ensure dependencies are met.

## Phase 1: Environment & Infrastructure

- [x] **Initialize Go Module**: Run `go mod init github.com/ariwiraa/bulk-data-excel` in the root.
- [x] **Setup Project Structure**: Create directories: `cmd/server`, `cmd/worker`, `internal/core`, `internal/adapter`, `pkg`.
- [x] **Configure Docker Compose**: Create `docker-compose.yml` with PostgreSQL 16 and Redis 7. Ensure ports 5432 and 6379 are exposed.
- [x] **Environment Configuration**: Create a `config` package using Viper to load `.env` (DB_URL, REDIS_ADDR, SERVER_PORT).
- [x] **Setup Logger**: Initialize Zap logger in `pkg/logger` and ensure it can be injected into services.

## Phase 2: Database Layer

- [x] **Create Methods for DB Connection**: meaningful abstraction for `pgxpool.Connect` in `pkg/database/postgres.go`.
- [x] **Create Migration 001_init_schema**: Write SQL to create `jobs` table (id UUID, status ENUM, etc.).
- [x] **Create Migration 002_job_errors**: Write SQL to create `job_errors` table (job_id FK, row_number, error_message).
- [x] **Create Migration 003_imported_data**: Write SQL to create `imported_data` table (example schema).
- [x] **Implement JobRepository Interface**: Define `JobRepository` interface in `internal/core/ports`.
- [x] **Implement JobRepository Postgres**: distinct struct in `internal/adapter/repository` implementing `Save`, `FindByID`, `UpdateStatus`.
- [x] **Implement BatchInserter**: Create a `BatchInsert` function in repository using `pgx.CopyFrom` for high performance bulk inserts.

## Phase 3: Domain & Core Logic

- [x] **Define Domain Entities**: Create `Job`, `JobError`, `ImportedData` structs in `internal/core/domain`.
- [x] **Define Validator Interface**: Create `RowValidator` interface in `internal/core/ports`.
- [x] **Implement Simple Validator**: Create a `BasicValidator` struct that checks simple rules (e.g., required fields) in `internal/core/service`.

## Phase 4: Async Worker Implementation (The Engine)

*This is the core of the system. Handle with care.*

- [x] **Configure Asynq Server**: Initialize `asynq.Server` in `cmd/worker/main.go` with Redis connection.
- [x] **Define Task Payload**: Create `TaskPayload` struct (JobID, FilePath) in `internal/core/domain`.
- [x] **Implement Task Enqueuer**: Create a function in `internal/adapter/queue` to wrap `asynq.Client.Enqueue`.
- [x] **[HTF] Implement Excel Stream Reader**: Create `ExcelReader` struct in `pkg/excel` using `excelize.Rows` (streaming iterator) to read file row by row without loading entire file to RAM.
- [x] **[HTF] Implement Job Processor Handler**: Write `HandleProcessExcel` function in `internal/adapter/worker`. Logic:
    1. Update Job Status to `processing`.
    2. Initialize `ExcelReader`.
    3. Loop through rows.
- [x] **[HTF] Implement Row Processing Pipeline**: Inside the loop:
    1. Parse row to struct.
    2. Validate struct.
    3. If valid -> Add to Batch Accumulator.
    4. If invalid -> Add to Error Accumulator.
- [x] **Implement Batch Flush Logic**: When Accumulator size >= 1000, call `Repository.BatchInsert`.
- [x] **Implement Progress Update**: Every 100 rows, update `processed_rows` in Redis (using `asynq.Task` progress or separate Redis key).
- [x] **Implement Error Flush Logic**: Batch insert errors to `job_errors` table.
- [x] **Implement Finalization**: On loop finish, flush remaining batches, update Job Status to `completed` or `failed`.

## Phase 5: API Layer

- [x] **Setup Gin Router**: Initialize Gin engine in `cmd/server/main.go`.
- [x] **Implement Upload Handler**:
    1. Parse `multipart/form-data`.
    2. Save file to `./uploads/` (temp storage).
    3. Call `JobRepository.Create`.
    4. Call `Queue.Enqueue`.
    5. Return JSON `{ job_id }`.
- [x] **Implement Job Status Handler**: `GET /jobs/:id` -> Query `JobRepository` + Redis Progress to return current % and status.
- [x] **Implement Error Report Handler**: `GET /jobs/:id/report` -> Query `job_errors` and generate a simple CSV stream response.
- [x] **Wire Dependencies**: In `cmd/server/main.go`, inject Config, Logger, Repository, Queue into Handlers.

## Phase 6: Polish & Verification

- [ ] **Add Graceful Shutdown**: Implement `os.Signal` handling to stop Asynq server and Gin server safely.
- [ ] **End-to-End Test**:
    1. Run `docker-compose up`.
    2. Run `go run cmd/server/main.go` and `go run cmd/worker/main.go`.
    3. Upload a sample Excel file.
    4. Verify data in DB and status in API.
