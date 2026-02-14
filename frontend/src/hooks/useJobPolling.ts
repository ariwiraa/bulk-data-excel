import { useQuery } from '@tanstack/react-query';
import { getJob } from '../services/job.service';
import type { JobDetailResponse, JobStatus } from '../types/job';

const POLLING_INTERVAL = 2000;

const isJobActive = (status: JobStatus): boolean => {
    return status === 'pending' || status === 'processing';
};

export const useJobPolling = (id: string) => {
    return useQuery<JobDetailResponse, Error>({
        queryKey: ['job', id],
        queryFn: () => getJob(id),
        enabled: !!id,
        refetchInterval: (query) => {
            const data = query.state.data;
            if (data && isJobActive(data.status)) {
                return POLLING_INTERVAL;
            }
            return false;
        },
    });
};
