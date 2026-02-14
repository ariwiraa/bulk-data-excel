import React from 'react';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import { UploadForm } from './UploadForm';

interface UploadModalProps {
    open: boolean;
    onOpenChange: (open: boolean) => void;
}

export const UploadModal: React.FC<UploadModalProps> = ({ open, onOpenChange }) => {
    const handleSuccess = () => {
        setTimeout(() => {
            onOpenChange(false);
        }, 2000);
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="sm:max-w-md">
                <DialogHeader>
                    <DialogTitle>Upload Excel File</DialogTitle>
                    <DialogDescription>
                        Upload your Excel file (.xlsx, .xls, .csv) to start processing. Maximum file size is 50MB.
                    </DialogDescription>
                </DialogHeader>

                <UploadForm onSuccess={handleSuccess} />
            </DialogContent>
        </Dialog>
    );
};
