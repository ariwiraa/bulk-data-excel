# Bulk Excel Data Importer & Job Queue System

**Project:** Sistem import data Excel skala besar dengan arsitektur asynchronous yang andal.

## 📄 Overview
Sistem ini dirancang untuk menangani upload file Excel (ribuan hingga ratusan ribu baris) secara efisien tanpa memblokir thread utama server. Menggunakan pendekatan **Job Queue** untuk memproses data di background, sistem ini menjamin stabilitas server dan memberikan feedback real-time kepada user.

## 🚀 Fitur Utama
1.  **Robust Upload System**: Mendukung file .xlsx, .xls, .csv dengan size besar (50-100MB).
2.  **Asynchronous Processing**: Menggunakan Job Queue untuk memisahkan proses upload dan parsing.
3.  **Real-time Progress Tracking**: User dapat melihat progress bar (0-100%) saat file diproses.
4.  **Comprehensive Validation**: Validasi format data, duplikasi, dan business rules sebelum insert ke database.
5.  **Error Handling & Reporting**: 
    *   Log detail baris yang error tanpa menghentikan seluruh proses.
    *   Fitur download report (Excel) berisi baris yang gagal beserta alasannya.
6.  **Resilience**: Retry mechanism untuk job yang gagal karena masalah sementara (network glitch, db lock).

## 🛠️ Implementation Plans
Untuk detail implementasi teknis yang lebih spesifik, silakan merujuk ke dokumen berikut:

- **[Backend Implementation Plan](./BACKEND_PLAN.md)**
  - Detail tech stack (Go, Gin, Asynq, Redis).
  - Skema Database dan Arsitektur.
  - Alur Job Processing dan API Endpoints.

- **[Frontend Implementation Plan](./FRONTEND_PLAN.md)**
  - Detail tech stack (React, TypeScript, UI Components).
  - State Management dan UX Flow.
  - Integrasi Real-time.

## 🏗️ High-Level Architecture
```mermaid
graph LR
    User[User] -->|Upload File| API[Go API Server]
    API -->|Save Job Info| DB[(PostgreSQL)]
    API -->|Enumerable Task| Redis[(Redis Queue)]
    
    Worker[Go Worker] -->|De-queue Task| Redis
    Worker -->|Fetch File| Storage[Local/S3]
    Worker -->|Process & Validate| Worker
    Worker -->|Insert Data/Log Error| DB
    
    User -->|Subscribe Progress| API
    API <-->|Check Status| DB
```

## 📅 Roadmap Development

### Phase 1: Foundation
- [ ] Setup Basic Go Server (Gin) & React App (Vite).
- [ ] Setup PostgreSQL Data Models (Jobs, Data Tables).
- [ ] Setup Redis & Asynq Worker basic configuration.

### Phase 2: Core Upload & Processing
- [ ] Implement File Upload Endpoint.
- [ ] Implement Worker Consumer untuk parsing Excel.
- [ ] Implement Validation Logic sederhana.
- [ ] Implement Batch Insert ke Database.

### Phase 3: Feedback & Reporting
- [ ] Build Frontend Progress Bar (Polling/SSE).
- [ ] Create Error Reporting Mechanism (Save detailed errors).
- [ ] Generate Error Report Download.

### Phase 4: Optimization & Polish
- [ ] Streaming Parser (Excelize Streaming) untuk memory efficiency.
- [ ] UI/UX Polish (Drag & drop, Animations).
- [ ] Load Testing dengan file besar.