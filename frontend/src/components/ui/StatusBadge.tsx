import React from 'react';
import { Badge } from './badge';
import type { JobStatus } from '@/types/job';

interface StatusBadgeProps {
    status: JobStatus;
}

const statusConfig: Record<JobStatus, { label: string; variant: 'default' | 'secondary' | 'destructive' | 'outline' }> = {
    pending: {
        label: 'Pending',
        variant: 'secondary',
    },
    processing: {
        label: 'Processing',
        variant: 'default',
    },
    completed: {
        label: 'Completed',
        variant: 'outline',
    },
    failed: {
        label: 'Failed',
        variant: 'destructive',
    },
};

export const StatusBadge: React.FC<StatusBadgeProps> = ({ status }) => {
    const config = statusConfig[status];

    return (
        <Badge variant={config.variant} className={status === 'completed' ? 'bg-green-100 text-green-800 border-green-300' : ''}>
            {config.label}
        </Badge>
    );
};
