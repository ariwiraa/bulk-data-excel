# Frontend Implementation Plan

## 1. Technology Stack
- **Framework:** React 18+ (Vite)
- **Language:** TypeScript
- **State Management:**
  - **Server State:** React Query (TanStack Query) - For fetching jobs, uploading, polling/caching.
  - **Global State:** Zustand (if complex client-only state is needed, usually minimal for this).
- **UI Library:** Shadcn UI (based on Radix UI + Tailwind CSS) or Ant Design.
- **Networking:** Axios or Fetch.
- **Real-time:** Native `EventSource` (SSE) or `socket.io-client` (if using WS).

## 2. Project Structure
```text
src/
  components/
    ui/           # Helper components (Button, Input, ProgressBar)
    layout/       # MainLayout, Sidebar, Header
    features/
      upload/     # Upload related components
      dashboard/  # Job list and status
  hooks/          # Custom hooks (useUpload, useJobStatus)
  services/       # API call definitions
  pages/          # Route pages
  types/          # TS Interfaces
  utils/          # Helpers (date formatting, file size)
```

## 3. Key Components

### 1. File Upload Area
- **Drag & Drop Zone**: Visual cue for dropping files.
- **Validation**: Check file extension (.xlsx, .csv) and size (max 50MB) client-side before upload.
- **Upload Progress**: Show percentage of byte transfer during the POST request.

### 2. Job Progress Tracker
- **Progress Bar**: Visual indicator of processed rows vs total rows.
- **Status Badge**: Pending (Gray), Processing (Blue), Completed (Green), Failed (Red).
- **Time Estimation**: (Optional) "Estimated time remaining".

### 3. Job History Dashboard
- **Table View**: List of past uploads.
- **Columns**: Filename, Date, Status, Processed/Total, Error Count, Actions.
- **Pagination**: Handle large history lists.

### 4. Error Report Viewer
- **Modal/Drawer**: View errors for a specific job without leaving the page.
- **Export Button**: "Download Error Report" which calls the backend endpoint.

## 4. UX Workflow

1.  **Initial State**: User sees the Dashboard with an "Upload New" button.
2.  **Upload Action**:
    *   Click "Upload New" -> Opens Modal or Page.
    *   Select File -> POST starts.
    *   Response -> Receive `job_id`.
    *   Redirect to "Job Details" or show Toast "Upload Started".
3.  **Processing State**:
    *   UI listens to SSE channel or polls `GET /jobs/:id`.
    *   Update progress bar in real-time.
4.  **Completion**:
    *   Notification: "Processing Complete".
    *   If errors exist -> Show prominent "View Errors" or "Download Report" button.

## 5. State Management Strategy (React Query)
- `useMutation` for the Upload `POST`.
- `useQuery` for fetching Job History (with `staleTime` config).
- `useQuery` with `refetchInterval` (polling) for active jobs IF not using SSE.
- If using SSE, update the query cache manually via `queryClient.setQueryData`.
