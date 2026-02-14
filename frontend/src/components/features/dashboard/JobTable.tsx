import React from 'react';
import { useNavigate } from 'react-router-dom';
import { useJobs } from '@/hooks/useJob';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { JobProgressBar } from '@/components/ui/JobProgressBar';
import { Button } from '@/components/ui/button';
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from '@/components/ui/table';
import { FileText, Download, AlertCircle, Loader2 } from 'lucide-react';
import { formatRelativeTime } from '@/utils/date';

interface JobTableProps {
    onViewErrors?: (jobId: string) => void;
    onDownloadReport?: (jobId: string) => void;
}

export const JobTable: React.FC<JobTableProps> = ({ onViewErrors, onDownloadReport }) => {
    const { data: jobs, isLoading, isError, error } = useJobs();
    const navigate = useNavigate();

    if (isLoading) {
        return (
            <div className="space-y-3">
                {[...Array(3)].map((_, i) => (
                    <div key={i} className="h-16 bg-muted animate-pulse rounded-lg" />
                ))}
            </div>
        );
    }

    if (isError) {
        return (
            <div className="text-center py-12">
                <AlertCircle className="w-12 h-12 text-destructive mx-auto mb-4" />
                <h3 className="text-lg font-semibold mb-2">Failed to load jobs</h3>
                <p className="text-sm text-muted-foreground">{error?.message || 'An error occurred'}</p>
            </div>
        );
    }

    if (!jobs || !jobs.jobs || jobs.jobs.length === 0) {
        return (
            <div className="text-center py-12 border-2 border-dashed rounded-lg">
                <FileText className="w-12 h-12 text-muted-foreground mx-auto mb-4" />
                <h3 className="text-lg font-semibold mb-2">No jobs yet</h3>
                <p className="text-sm text-muted-foreground mb-4">
                    Upload your first Excel file to get started
                </p>
            </div>
        );
    }

    return (
        <div className="border rounded-lg">
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Filename</TableHead>
                        <TableHead>Status</TableHead>
                        <TableHead>Progress</TableHead>
                        <TableHead>Created</TableHead>
                        <TableHead className="text-right">Actions</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {jobs.jobs.map((job) => (
                        <TableRow key={job.id}>
                            <TableCell className="font-medium">
                                <div className="flex items-center gap-2">
                                    <FileText className="w-4 h-4 text-muted-foreground" />
                                    {job.filename}
                                </div>
                            </TableCell>
                            <TableCell>
                                <StatusBadge status={job.status} />
                            </TableCell>
                            <TableCell>
                                <div className="min-w-[200px]">
                                    <JobProgressBar
                                        processedRows={job.processed_rows}
                                        totalRows={job.total_rows}
                                    />
                                </div>
                            </TableCell>
                            <TableCell className="text-sm text-muted-foreground">
                                {formatRelativeTime(job.created_at)}
                            </TableCell>
                            <TableCell className="text-right">
                                <div className="flex gap-2 justify-end">
                                    <Button
                                        variant="outline"
                                        size="sm"
                                        onClick={() => navigate(`/jobs/${job.id}`)}
                                    >
                                        View Details
                                    </Button>
                                    {job.error_count > 0 && onViewErrors && (
                                        <Button
                                            variant="outline"
                                            size="sm"
                                            onClick={() => onViewErrors(job.id)}
                                        >
                                            <AlertCircle className="w-4 h-4 mr-1" />
                                            Errors ({job.error_count})
                                        </Button>
                                    )}
                                    {job.status === 'completed' && job.error_count > 0 && onDownloadReport && (
                                        <Button
                                            variant="outline"
                                            size="sm"
                                            onClick={() => onDownloadReport(job.id)}
                                        >
                                            <Download className="w-4 h-4 mr-1" />
                                            Report
                                        </Button>
                                    )}
                                    {job.status === 'processing' && (
                                        <Loader2 className="w-4 h-4 animate-spin text-muted-foreground" />
                                    )}
                                </div>
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </div>
    );
};
