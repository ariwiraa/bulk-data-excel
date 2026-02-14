import { useMutation, useQueryClient } from '@tanstack/react-query';
import { uploadFile } from '../services/upload.service';
import type { UploadResponse } from '../types/job';

interface UploadFileOptions {
    onProgress?: (progress: number) => void;
}

export const useUploadFile = (options?: UploadFileOptions) => {
    const queryClient = useQueryClient();

    return useMutation<UploadResponse, Error, File>({
        mutationFn: (file: File) => uploadFile(file, options?.onProgress),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['jobs'] });
        },
    });
};
