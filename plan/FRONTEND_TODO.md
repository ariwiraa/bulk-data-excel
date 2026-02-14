# Frontend Actionable Todos

This document breaks down the frontend implementation into atomic, actionable steps. Follow the order to ensure dependencies are met.

## Phase 1: Project Setup & Infrastructure

- [x] **Initialize Vite React Project**: Run `npm create vite@latest . -- --template react-ts` in the frontend directory.
- [x] **Install Core Dependencies**: Install React Query, Axios, and utility libraries: `npm install @tanstack/react-query axios date-fns`.
- [x] **Configure Tailwind CSS**: Install and configure Tailwind: `npm install -D tailwindcss postcss autoprefixer && npx tailwindcss init -p`.
- [x] **Setup Shadcn UI**: Initialize Shadcn UI configuration: `npx shadcn-ui@latest init`.
- [x] **Create Project Structure**: Create directories: `src/components/ui`, `src/components/layout`, `src/components/features/upload`, `src/components/features/dashboard`, `src/hooks`, `src/services`, `src/pages`, `src/types`, `src/utils`.
- [x] **Configure Absolute Imports**: Update `tsconfig.json` to enable path aliases (`@/` prefix).

## Phase 2: API Layer & Types

- [x] **Define TypeScript Interfaces**: Create `src/types/job.ts` with `Job`, `JobError`, `JobStatus` interfaces matching backend schema.
- [x] **Create API Client**: Create `src/services/api.ts` with Axios instance configured with base URL `http://localhost:8080/api/v1`.
- [x] **Implement Upload API**: Create `uploadFile` function in `src/services/upload.service.ts` using multipart/form-data POST to `/upload`.
- [x] **Implement Job API**: Create `getJob`, `getJobs`, `getJobErrors` functions in `src/services/job.service.ts`.
- [x] **Implement Report API**: Create `downloadErrorReport` function in `src/services/report.service.ts` to trigger CSV download.


## Phase 3: React Query Setup

- [x] **Create Query Client**: Configure `QueryClient` in `src/lib/query-client.ts` with default options (staleTime, cacheTime).
- [x] **Setup Query Provider**: Wrap app with `QueryClientProvider` in `src/main.tsx`.
- [x] **Create Upload Mutation Hook**: Create `useUploadFile` custom hook in `src/hooks/useUpload.ts` using `useMutation`.
- [x] **Create Job Queries Hook**: Create `useJob`, `useJobs`, `useJobErrors` hooks in `src/hooks/useJob.ts` using `useQuery`.
- [x] **Create Polling Hook**: Create `useJobPolling` hook in `src/hooks/useJobPolling.ts` with `refetchInterval` logic for active jobs.


## Phase 4: UI Components (Base)

- [x] **Install Shadcn Components**: Run `npx shadcn-ui@latest add button card input progress badge table dialog`.
- [x] **Create Layout Component**: Build `MainLayout` in `src/components/layout/MainLayout.tsx` with header and main content area.
- [x] **Create Status Badge**: Create `StatusBadge` component in `src/components/ui/StatusBadge.tsx` with color mapping (pending→gray, processing→blue, completed→green, failed→red).
- [x] **Create Progress Bar**: Create `JobProgressBar` component in `src/components/ui/JobProgressBar.tsx` showing percentage with visual bar.


## Phase 5: Upload Feature

- [x] **[HTF] Create File Drop Zone**: Build `FileDropZone` component in `src/components/features/upload/FileDropZone.tsx` with drag-and-drop handlers using `onDragEnter`, `onDragLeave`, `onDrop`.
- [x] **Implement Client-Side Validation**: Add file type (.xlsx, .xls, .csv) and size (50MB max) validation in `FileDropZone`.
- [x] **Create Upload Form**: Build `UploadForm` component in `src/components/features/upload/UploadForm.tsx` integrating `FileDropZone` and `useUploadFile` hook.
- [x] **Handle Upload Progress**: Display upload percentage using `onUploadProgress` callback in Axios config.
- [x] **Create Upload Modal**: Build `UploadModal` component in `src/components/features/upload/UploadModal.tsx` with dialog open/close state.


## Phase 6: Dashboard Feature

- [x] **Create Job Table**: Build `JobTable` component in `src/components/features/dashboard/JobTable.tsx` displaying jobs list with columns.
- [x] **Implement Table Row Actions**: Add "View Details" and "Download Report" buttons in each table row.
- [x] **Create Job Detail Card**: Build `JobDetailCard` component in `src/components/features/dashboard/JobDetailCard.tsx` showing full job info.
- [x] **[HTF] Implement Real-Time Updates**: Create polling logic in `useJobs` hook with refetchInterval for processing jobs, updating React Query cache.
- [x] **Create Error List Component**: Build error table display in `JobErrorModal` component displaying validation errors.
- [x] **Create Error Viewer Modal**: Build `ErrorViewerModal` component in `src/components/features/dashboard/JobErrorModal.tsx` with error list display.


## Phase 7: Pages & Routing

- [x] **Install React Router**: Install React Router: `npm install react-router-dom`.
- [x] **Create Dashboard Page**: Dashboard component already exists from Phase 6, used as main route.
- [x] **Create Job Detail Page**: Build `JobDetailPage` in `src/pages/JobDetailPage.tsx` showing `JobDetailCard` and error modal.
- [x] **Setup Router**: Configure routes in `src/main.tsx`: `/` (Dashboard), `/jobs/:id` (Job Detail).


## Phase 8: Utilities & Polish

- [x] **Create Date Formatter**: Create `formatDate` utility in `src/utils/date.ts` using `date-fns`.
- [x] **Create File Size Formatter**: Create `formatFileSize` utility in `src/utils/format.ts` to display bytes as KB/MB.
- [x] **Create Download Helper**: Create `downloadFile` utility in `src/utils/download.ts` to trigger browser download from blob response.
- [x] **Add Toast Notifications**: Install `sonner`: `npm install sonner`, integrate in upload success/failure flows.
- [x] **Implement Loading States**: Add skeleton loaders using Shadcn `Skeleton` component for data fetching states.
- [x] **Add Error Boundaries**: Create `ErrorBoundary` component in `src/components/ErrorBoundary.tsx` to catch React errors.


## Phase 9: Integration & Testing

- [x] **Connect to Backend**: Update API base URL to match backend server (default: `http://localhost:8080`).
- [ ] **Test Upload Flow**: Upload a sample Excel file and verify job creation.
- [ ] **Test Job Polling**: Verify real-time progress updates while job is processing.
- [ ] **Test Error Reporting**: Upload invalid data and verify error list display and CSV download.
- [ ] **Test Error Handling**: Verify proper error messages when backend is unavailable.
