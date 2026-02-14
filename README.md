# Bulk Excel Data Importer

A production-grade **asynchronous bulk data processing system** designed to handle large-scale Excel file imports (up to 100MB, hundreds of thousands of rows) with real-time progress tracking and comprehensive error reporting.

![Tech Stack](https://img.shields.io/badge/Backend-Go-00ADD8?logo=go)
![Frontend](https://img.shields.io/badge/Frontend-React-61DAFB?logo=react)
![Database](https://img.shields.io/badge/Database-PostgreSQL-4169E1?logo=postgresql)
![Queue](https://img.shields.io/badge/Queue-Redis-DC382D?logo=redis)

## 📋 Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Architecture](#architecture)
- [Tech Stack](#tech-stack)
- [Getting Started](#getting-started)
- [Project Structure](#project-structure)
- [Development](#development)
- [Documentation](#documentation)

## 🎯 Overview

This system provides a robust solution for importing massive Excel files without blocking server threads. Using a **job queue architecture** with background workers, it ensures server stability while providing real-time feedback to users.

### Key Capabilities

- ✅ **Large File Support**: Handle Excel files up to 100MB (`.xlsx`, `.xls`, `.csv`)
- ✅ **Asynchronous Processing**: Non-blocking architecture using Redis job queue
- ✅ **Real-time Progress**: Live progress bar (0-100%) during file processing
- ✅ **Smart Validation**: Data format, duplicate detection, and business rule validation
- ✅ **Error Resilience**: Continue processing even when individual rows fail
- ✅ **Detailed Reporting**: Download error reports with failed rows and reasons
- ✅ **Auto Retry**: Retry mechanism for transient failures

## ✨ Features

### Upload & Processing
- Drag-and-drop file upload with instant validation
- Background job processing with Redis/Asynq
- Streaming parser for memory-efficient processing
- Batch insert operations for optimal database performance

### Monitoring & Feedback
- Real-time progress tracking via polling
- Job status dashboard with filtering
- Detailed job statistics (total, processed, success, errors)
- Job detail page with comprehensive metrics

### Error Handling
- Non-blocking error logging (continue on individual row failures)
- Detailed error reports with row numbers and reasons
- Downloadable CSV error reports
- Error count tracking per job

## 🏗️ Architecture

```
┌─────────────┐
│   Browser   │
│   (React)   │
└──────┬──────┘
       │
       │ HTTP/REST
       │
┌──────▼──────────────────────────────────────────┐
│           Go API Server (Gin)                   │
│  ┌──────────────────────────────────────────┐  │
│  │  Upload Handler → Save Job → Queue Task  │  │
│  │  Job Status API ← Query DB               │  │
│  └──────────────────────────────────────────┘  │
└──────┬───────────────────────────┬──────────────┘
       │                           │
       │                           │
┌──────▼─────┐            ┌────────▼────────┐
│ PostgreSQL │            │  Redis Queue    │
│            │            │   (Asynq)       │
│ Jobs Table │            │                 │
│ Data Table │            └────────┬────────┘
│ Errors Log │                     │
└────────────┘                     │
                          ┌────────▼────────┐
                          │  Worker Server  │
                          │                 │
                          │  • Fetch File   │
                          │  • Parse Excel  │
                          │  • Validate     │
                          │  • Batch Insert │
                          │  • Update Job   │
                          └─────────────────┘
```

## 🛠️ Tech Stack

### Backend
- **Language**: Go 1.21+
- **Framework**: Gin (API server)
- **Queue**: Asynq (Redis-based job queue)
- **Database**: PostgreSQL 15+
- **Excel Parser**: Excelize (streaming mode)
- **Validation**: go-playground/validator

### Frontend
- **Framework**: React 18 + TypeScript
- **Build Tool**: Vite
- **UI Components**: shadcn/ui + Tailwind CSS
- **State Management**: TanStack Query (React Query)
- **HTTP Client**: Axios
- **Routing**: React Router

### Infrastructure
- **Cache/Queue**: Redis 7+
- **Container**: Docker & Docker Compose
- **Migration**: golang-migrate

## 🚀 Getting Started

### Prerequisites

- **Go**: 1.21 or higher
- **Node.js**: 18 or higher
- **Docker**: 20+ (for PostgreSQL & Redis)
- **Make**: Optional, for convenience commands

### Quick Start

#### 1. Clone the repository

```bash
git clone <repository-url>
cd bulk-data-excel
```

#### 2. Start infrastructure (PostgreSQL & Redis)

```bash
cd backend
docker-compose up -d
```

#### 3. Setup backend

```bash
cd backend

# Copy environment file
cp .env.example .env

# Install dependencies
go mod download

# Run migrations
make migrate-up

# Start API server (terminal 1)
go run ./cmd/server/main.go

# Start worker (terminal 2)
go run ./cmd/worker/main.go
```

Backend will run on `http://localhost:8080`

#### 4. Setup frontend

```bash
cd frontend

# Copy environment file
cp .env.example .env

# Install dependencies
npm install

# Start dev server
npm run dev
```

Frontend will run on `http://localhost:5173`

#### 5. Access the application

Open your browser and navigate to:
```
http://localhost:5173
```

## 📁 Project Structure

```
bulk-data-excel/
├── backend/                 # Go backend application
│   ├── cmd/                # Entry points (server, worker)
│   ├── internal/           # Private application code
│   │   ├── handler/        # HTTP handlers
│   │   ├── service/        # Business logic
│   │   ├── repository/     # Database layer
│   │   ├── worker/         # Background job workers
│   │   └── model/          # Data models
│   ├── pkg/                # Public libraries
│   ├── migrations/         # Database migrations
│   └── docker-compose.yml  # PostgreSQL & Redis setup
│
├── frontend/               # React frontend application
│   ├── src/
│   │   ├── components/     # Reusable UI components
│   │   ├── pages/          # Page components
│   │   ├── hooks/          # Custom React hooks
│   │   ├── services/       # API client
│   │   └── types/          # TypeScript types
│   └── public/             # Static assets
│
├── PLAN.md                 # Project master plan
├── BACKEND_PLAN.md         # Backend technical details
└── FRONTEND_PLAN.md        # Frontend technical details
```

## 💻 Development

### Backend Development

See [backend/README.md](./backend/README.md) for detailed backend development guide including:
- API endpoints documentation
- Database schema
- Worker architecture
- Testing guide

### Frontend Development

See [frontend/README.md](./frontend/README.md) for detailed frontend development guide including:
- Component structure
- State management patterns
- UI component library
- Build & deployment

### Running Tests

```bash
# Backend tests
cd backend
go test ./...

# Frontend tests
cd frontend
npm run test
```

## 📚 Documentation

- **[PLAN.md](./PLAN.md)**: High-level project overview and roadmap
- **[BACKEND_PLAN.md](./BACKEND_PLAN.md)**: Backend architecture and implementation details
- **[FRONTEND_PLAN.md](./FRONTEND_PLAN.md)**: Frontend architecture and UX flow
- **[backend/README.md](./backend/README.md)**: Backend setup and API documentation
- **[frontend/README.md](./frontend/README.md)**: Frontend setup and component guide

### Phase Completion Docs

- [PHASE1_COMPLETE.md](./backend/PHASE1_COMPLETE.md): Database & Infrastructure Setup
- [PHASE2_COMPLETE.md](./backend/PHASE2_COMPLETE.md): File Upload API
- [PHASE3_COMPLETE.md](./backend/PHASE3_COMPLETE.md): Job Status Tracking
- [PHASE4_COMPLETE.md](./backend/PHASE4_COMPLETE.md): Background Worker Implementation
- [PHASE5_COMPLETE.md](./backend/PHASE5_COMPLETE.md): Error Reporting

## 🔧 Environment Variables

### Backend (.env)

```env
# Server
PORT=8080
GIN_MODE=release

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=bulk_data_excel

# Redis
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=

# File Upload
UPLOAD_DIR=./uploads
MAX_FILE_SIZE=104857600  # 100MB
```

### Frontend (.env)

```env
VITE_API_BASE_URL=http://localhost:8080
```

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 🙏 Acknowledgments

- Built with [Gin](https://github.com/gin-gonic/gin)
- Job queue powered by [Asynq](https://github.com/hibiken/asynq)
- Excel parsing with [Excelize](https://github.com/qax-os/excelize)
- UI components from [shadcn/ui](https://ui.shadcn.com/)
