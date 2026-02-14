import React, { useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { JobDetailCard } from '@/components/features/dashboard/JobDetailCard';
import { JobErrorModal } from '@/components/features/dashboard/JobErrorModal';
import { Button } from '@/components/ui/button';
import { ArrowLeft, AlertCircle } from 'lucide-react';
import { downloadFile } from '@/utils/download';
import { toast } from 'sonner';
import api from '@/services/api';

export const JobDetailPage: React.FC = () => {
    const { id } = useParams<{ id: string }>();
    const navigate = useNavigate();
    const [isErrorModalOpen, setIsErrorModalOpen] = useState(false);

    if (!id) {
        return (
            <div className="text-center py-12">
                <AlertCircle className="w-12 h-12 text-destructive mx-auto mb-4" />
                <h3 className="text-lg font-semibold mb-2">Invalid Job ID</h3>
                <p className="text-sm text-muted-foreground mb-4">
                    The job ID is missing or invalid
                </p>
                <Button onClick={() => navigate('/')}>
                    <ArrowLeft className="w-4 h-4 mr-2" />
                    Back to Dashboard
                </Button>
            </div>
        );
    }

    const handleViewErrors = () => {
        setIsErrorModalOpen(true);
    };

    const handleDownloadReport = async () => {
        try {
            const response = await api.get(`/jobs/${id}/download-report`, {
                responseType: 'blob'
            });
            downloadFile(response.data, `job-${id}-report.csv`);
            toast.success('Report downloaded successfully');
        } catch (error) {
            console.error('Failed to download report:', error);
            toast.error('Failed to download report');
        }
    };

    return (
        <div className="space-y-6">
            <div>
                <Button
                    variant="outline"
                    onClick={() => navigate('/')}
                    className="mb-4"
                >
                    <ArrowLeft className="w-4 h-4 mr-2" />
                    Back to Dashboard
                </Button>
                <h2 className="text-3xl font-bold tracking-tight">Job Details</h2>
                <p className="text-muted-foreground">
                    View detailed information about this import job
                </p>
            </div>

            <JobDetailCard
                jobId={id}
                onViewErrors={handleViewErrors}
                onDownloadReport={handleDownloadReport}
            />

            <JobErrorModal
                jobId={id}
                open={isErrorModalOpen}
                onOpenChange={setIsErrorModalOpen}
            />
        </div>
    );
};
