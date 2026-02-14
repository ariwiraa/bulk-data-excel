import React, { useState } from 'react';
import { JobTable } from '@/components/features/dashboard/JobTable';
import { JobErrorModal } from '@/components/features/dashboard/JobErrorModal';
import { UploadModal } from '@/components/features/upload/UploadModal';
import { Button } from '@/components/ui/button';
import { Upload } from 'lucide-react';
import { downloadFile } from '@/utils/download';
import { toast } from 'sonner';
import api from '@/services/api';

export const Dashboard: React.FC = () => {
    const [isUploadModalOpen, setIsUploadModalOpen] = useState(false);
    const [selectedJobId, setSelectedJobId] = useState<string | null>(null);

    const handleViewErrors = (jobId: string) => {
        setSelectedJobId(jobId);
    };

    const handleCloseErrorModal = () => {
        setSelectedJobId(null);
    };

    const handleDownloadReport = async (jobId: string) => {
        try {
            const response = await api.get(`/jobs/${jobId}/download-report`, {
                responseType: 'blob'
            });
            downloadFile(response.data, `job-${jobId}-report.csv`);
            toast.success('Report downloaded successfully');
        } catch (error) {
            console.error('Failed to download report:', error);
            toast.error('Failed to download report');
        }
    };

    return (
        <div className="space-y-6">
            <div className="flex justify-between items-center">
                <div>
                    <h2 className="text-3xl font-bold tracking-tight">Dashboard</h2>
                    <p className="text-muted-foreground">
                        Manage your Excel data import jobs
                    </p>
                </div>
                <Button onClick={() => setIsUploadModalOpen(true)}>
                    <Upload className="w-4 h-4 mr-2" />
                    Upload File
                </Button>
            </div>

            <JobTable
                onViewErrors={handleViewErrors}
                onDownloadReport={handleDownloadReport}
            />

            <UploadModal
                open={isUploadModalOpen}
                onOpenChange={setIsUploadModalOpen}
            />

            {selectedJobId && (
                <JobErrorModal
                    jobId={selectedJobId}
                    open={!!selectedJobId}
                    onOpenChange={handleCloseErrorModal}
                />
            )}
        </div>
    );
};
