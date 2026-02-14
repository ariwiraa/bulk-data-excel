import React, { useState, useRef, type DragEvent, type ChangeEvent } from 'react';
import { Upload } from 'lucide-react';
import { cn } from '@/lib/utils';

interface FileDropZoneProps {
    onFileSelect: (file: File) => void;
    error?: string;
    disabled?: boolean;
}

const ALLOWED_EXTENSIONS = ['.xlsx', '.xls', '.csv'];
const MAX_FILE_SIZE = 50 * 1024 * 1024; // 50MB

const formatFileSize = (bytes: number): string => {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return Math.round((bytes / Math.pow(k, i)) * 100) / 100 + ' ' + sizes[i];
};

export const FileDropZone: React.FC<FileDropZoneProps> = ({ onFileSelect, error, disabled }) => {
    const [isDragging, setIsDragging] = useState(false);
    const [selectedFile, setSelectedFile] = useState<File | null>(null);
    const [validationError, setValidationError] = useState<string>('');
    const fileInputRef = useRef<HTMLInputElement>(null);

    const validateFile = (file: File): string | null => {
        const fileName = file.name.toLowerCase();
        const isValidType = ALLOWED_EXTENSIONS.some(ext => fileName.endsWith(ext));

        if (!isValidType) {
            return `Invalid file type. Please upload ${ALLOWED_EXTENSIONS.join(', ')} files only.`;
        }

        if (file.size > MAX_FILE_SIZE) {
            return `File size exceeds ${formatFileSize(MAX_FILE_SIZE)} limit.`;
        }

        return null;
    };

    const handleFile = (file: File) => {
        const error = validateFile(file);

        if (error) {
            setValidationError(error);
            setSelectedFile(null);
            return;
        }

        setValidationError('');
        setSelectedFile(file);
        onFileSelect(file);
    };

    const handleDragEnter = (e: DragEvent<HTMLDivElement>) => {
        e.preventDefault();
        e.stopPropagation();
        if (!disabled) {
            setIsDragging(true);
        }
    };

    const handleDragLeave = (e: DragEvent<HTMLDivElement>) => {
        e.preventDefault();
        e.stopPropagation();
        setIsDragging(false);
    };

    const handleDragOver = (e: DragEvent<HTMLDivElement>) => {
        e.preventDefault();
        e.stopPropagation();
    };

    const handleDrop = (e: DragEvent<HTMLDivElement>) => {
        e.preventDefault();
        e.stopPropagation();
        setIsDragging(false);

        if (disabled) return;

        const files = e.dataTransfer.files;
        if (files && files.length > 0) {
            handleFile(files[0]);
        }
    };

    const handleFileInputChange = (e: ChangeEvent<HTMLInputElement>) => {
        const files = e.target.files;
        if (files && files.length > 0) {
            handleFile(files[0]);
        }
    };

    const handleClick = () => {
        if (!disabled) {
            fileInputRef.current?.click();
        }
    };

    const displayError = error || validationError;

    return (
        <div className="w-full">
            <div
                onClick={handleClick}
                onDragEnter={handleDragEnter}
                onDragOver={handleDragOver}
                onDragLeave={handleDragLeave}
                onDrop={handleDrop}
                className={cn(
                    'relative border-2 border-dashed rounded-lg p-8 text-center cursor-pointer transition-colors',
                    isDragging && 'border-primary bg-primary/5',
                    !isDragging && !displayError && 'border-muted-foreground/25 hover:border-muted-foreground/50',
                    displayError && 'border-destructive bg-destructive/5',
                    disabled && 'opacity-50 cursor-not-allowed'
                )}
            >
                <input
                    ref={fileInputRef}
                    type="file"
                    accept={ALLOWED_EXTENSIONS.join(',')}
                    onChange={handleFileInputChange}
                    disabled={disabled}
                    className="hidden"
                />

                <div className="flex flex-col items-center gap-2">
                    <Upload className={cn(
                        'w-12 h-12',
                        displayError ? 'text-destructive' : 'text-muted-foreground'
                    )} />

                    {selectedFile ? (
                        <div className="space-y-1">
                            <p className="text-sm font-medium">{selectedFile.name}</p>
                            <p className="text-xs text-muted-foreground">{formatFileSize(selectedFile.size)}</p>
                        </div>
                    ) : (
                        <div className="space-y-1">
                            <p className="text-sm font-medium">
                                {isDragging ? 'Drop file here' : 'Drag and drop your file here'}
                            </p>
                            <p className="text-xs text-muted-foreground">
                                or click to browse • {ALLOWED_EXTENSIONS.join(', ')} • Max {formatFileSize(MAX_FILE_SIZE)}
                            </p>
                        </div>
                    )}
                </div>
            </div>

            {displayError && (
                <p className="mt-2 text-sm text-destructive">{displayError}</p>
            )}
        </div>
    );
};
