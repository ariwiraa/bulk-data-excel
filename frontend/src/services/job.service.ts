import api from './api';
import type { JobDetailResponse, JobListResponse, JobErrorsResponse } from '../types/job';

export const getJob = async (id: string): Promise<JobDetailResponse> => {
    const response = await api.get<JobDetailResponse>(`/jobs/${id}`);
    return response.data;
};

export const getJobs = async (limit: number = 20, offset: number = 0): Promise<JobListResponse> => {
    const response = await api.get<JobListResponse>('/jobs', {
        params: { limit, offset },
    });
    return response.data;
};

export const getJobErrors = async (
    id: string,
    limit: number = 100,
    offset: number = 0
): Promise<JobErrorsResponse> => {
    const response = await api.get<JobErrorsResponse>(`/jobs/${id}/errors`, {
        params: { limit, offset },
    });
    return response.data;
};
