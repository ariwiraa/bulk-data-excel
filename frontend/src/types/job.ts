export type JobStatus = 'pending' | 'processing' | 'completed' | 'failed';

export interface Job {
    id: string;
    filename: string;
    total_rows: number;
    processed_rows: number;
    status: JobStatus;
    error_summary?: string | null;
    error_count: number;
    success_count: number;
    created_at: string;
    updated_at: string;
}

export interface JobError {
    id: number;
    job_id: string;
    row_number: number;
    field_name: string;
    error_message: string;
    raw_data?: Record<string, any>;
    created_at: string;
}

export interface UploadResponse {
    job_id: string;
    filename: string;
    status: JobStatus;
}

export interface JobDetailResponse {
    id: string;
    filename: string;
    total_rows: number;
    processed_rows: number;
    status: JobStatus;
    error_summary?: string | null;
    error_count: number;
    success_count: number;
    progress: number;
    created_at: string;
    updated_at: string;
}

export interface JobListResponse {
    jobs: Job[];
}

export interface JobErrorsResponse {
    errors: JobError[];
}
