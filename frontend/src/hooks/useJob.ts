import { useQuery } from '@tanstack/react-query';
import { getJob, getJobs, getJobErrors } from '../services/job.service';
import type { JobDetailResponse, JobListResponse, JobErrorsResponse } from '../types/job';

export const useJob = (id: string) => {
    return useQuery<JobDetailResponse, Error>({
        queryKey: ['job', id],
        queryFn: () => getJob(id),
        enabled: !!id,
    });
};

export const useJobs = (limit: number = 20, offset: number = 0) => {
    return useQuery<JobListResponse, Error>({
        queryKey: ['jobs', { limit, offset }],
        queryFn: () => getJobs(limit, offset),
        refetchInterval: (query) => {
            const data = query.state.data;
            if (!data?.jobs) return false;

            const hasActiveJobs = data.jobs.some(
                (job) => job.status === 'pending' || job.status === 'processing'
            );

            return hasActiveJobs ? 3000 : false;
        },
    });
};

export const useJobErrors = (
    id: string,
    options?: { limit?: number; offset?: number; enabled?: boolean }
) => {
    const limit = options?.limit ?? 100;
    const offset = options?.offset ?? 0;
    const enabled = options?.enabled ?? true;

    return useQuery<JobErrorsResponse, Error>({
        queryKey: ['job-errors', id, { limit, offset }],
        queryFn: () => getJobErrors(id, limit, offset),
        enabled: enabled && !!id,
    });
};
