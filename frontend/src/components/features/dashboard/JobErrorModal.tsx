import React from 'react';
import { useJobErrors } from '@/hooks/useJob';
import type { JobError } from '@/types/job';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from '@/components/ui/table';
import { AlertCircle, Loader2 } from 'lucide-react';

interface JobErrorModalProps {
    jobId: string;
    open: boolean;
    onOpenChange: (open: boolean) => void;
}

export const JobErrorModal: React.FC<JobErrorModalProps> = ({ jobId, open, onOpenChange }) => {
    const { data: errors, isLoading, isError } = useJobErrors(jobId, { enabled: open });

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-3xl max-h-[80vh] overflow-y-auto">
                <DialogHeader>
                    <DialogTitle>Job Validation Errors</DialogTitle>
                    <DialogDescription>
                        Detailed list of validation errors encountered during processing
                    </DialogDescription>
                </DialogHeader>

                {isLoading && (
                    <div className="flex items-center justify-center py-12">
                        <Loader2 className="w-8 h-8 animate-spin text-muted-foreground" />
                    </div>
                )}

                {isError && (
                    <div className="text-center py-12">
                        <AlertCircle className="w-12 h-12 text-destructive mx-auto mb-4" />
                        <p className="text-sm text-muted-foreground">Failed to load errors</p>
                    </div>
                )}

                {!isLoading && !isError && errors && errors.errors.length === 0 && (
                    <div className="text-center py-12">
                        <AlertCircle className="w-12 h-12 text-muted-foreground mx-auto mb-4" />
                        <p className="text-sm text-muted-foreground">No errors found</p>
                    </div>
                )}

                {!isLoading && !isError && errors && errors.errors.length > 0 && (
                    <div className="border rounded-lg">
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead className="w-24">Row</TableHead>
                                    <TableHead className="w-32">Field</TableHead>
                                    <TableHead>Error Message</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {errors.errors.map((error: JobError, index: number) => (
                                    <TableRow key={index}>
                                        <TableCell className="font-mono text-sm">{error.row_number}</TableCell>
                                        <TableCell className="font-medium">{error.field_name}</TableCell>
                                        <TableCell className="text-sm text-muted-foreground">
                                            {error.error_message}
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                        {errors.errors.length > 0 && (
                            <div className="p-3 border-t bg-muted/50 text-sm text-muted-foreground text-center">
                                Showing {errors.errors.length} error{errors.errors.length !== 1 ? 's' : ''}
                            </div>
                        )}
                    </div>
                )}
            </DialogContent>
        </Dialog>
    );
};
