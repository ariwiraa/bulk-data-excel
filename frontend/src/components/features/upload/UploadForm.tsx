import React, { useState } from 'react';
import { FileDropZone } from './FileDropZone';
import { useUploadFile } from '@/hooks/useUpload';
import { Button } from '@/components/ui/button';
import { Progress } from '@/components/ui/progress';
import { CheckCircle2, XCircle, Loader2 } from 'lucide-react';
import { toast } from 'sonner';

interface UploadFormProps {
    onSuccess?: (jobId: string) => void;
}

export const UploadForm: React.FC<UploadFormProps> = ({ onSuccess }) => {
    const [selectedFile, setSelectedFile] = useState<File | null>(null);
    const [uploadProgress, setUploadProgress] = useState(0);

    const { mutate: uploadFile, isPending, isSuccess, isError, error, data } = useUploadFile({
        onProgress: setUploadProgress,
    });

    const handleFileSelect = (file: File) => {
        setSelectedFile(file);
        setUploadProgress(0);
    };

    const handleUpload = () => {
        if (!selectedFile) return;

        uploadFile(selectedFile, {
            onSuccess: (response) => {
                toast.success('File uploaded successfully!', {
                    description: `Job ID: ${response.job_id}`
                });
                onSuccess?.(response.job_id);
            },
            onError: (err) => {
                toast.error('Upload failed', {
                    description: err.message
                });
            },
        });
    };

    const handleReset = () => {
        setSelectedFile(null);
        setUploadProgress(0);
    };

    return (
        <div className="space-y-4">
            <FileDropZone
                onFileSelect={handleFileSelect}
                disabled={isPending}
            />

            {isPending && (
                <div className="space-y-2">
                    <div className="flex justify-between text-sm">
                        <span>Uploading...</span>
                        <span className="font-medium">{uploadProgress}%</span>
                    </div>
                    <Progress value={uploadProgress} className="h-2" />
                </div>
            )}

            {isSuccess && data && (
                <div className="flex items-center gap-2 p-3 bg-green-50 border border-green-200 rounded-lg">
                    <CheckCircle2 className="w-5 h-5 text-green-600" />
                    <div className="flex-1">
                        <p className="text-sm font-medium text-green-900">Upload successful!</p>
                        <p className="text-xs text-green-700">Job ID: {data.job_id}</p>
                    </div>
                </div>
            )}

            {isError && (
                <div className="flex items-center gap-2 p-3 bg-red-50 border border-red-200 rounded-lg">
                    <XCircle className="w-5 h-5 text-red-600" />
                    <div className="flex-1">
                        <p className="text-sm font-medium text-red-900">Upload failed</p>
                        <p className="text-xs text-red-700">{error?.message || 'An error occurred'}</p>
                    </div>
                </div>
            )}

            <div className="flex gap-2">
                <Button
                    onClick={handleUpload}
                    disabled={!selectedFile || isPending || isSuccess}
                    className="flex-1"
                >
                    {isPending && <Loader2 className="w-4 h-4 mr-2 animate-spin" />}
                    {isPending ? 'Uploading...' : 'Upload File'}
                </Button>

                {(isSuccess || isError) && (
                    <Button onClick={handleReset} variant="outline">
                        Upload Another
                    </Button>
                )}
            </div>
        </div>
    );
};
