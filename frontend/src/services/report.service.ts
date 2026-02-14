import api from './api';

export const downloadErrorReport = async (id: string): Promise<void> => {
    const response = await api.get(`/jobs/${id}/download-report`, {
        responseType: 'blob',
    });

    const contentDisposition = response.headers['content-disposition'];
    let filename = `error_report_${id}.csv`;

    if (contentDisposition) {
        const filenameMatch = contentDisposition.match(/filename=(.+)/);
        if (filenameMatch && filenameMatch[1]) {
            filename = filenameMatch[1].replace(/['"]/g, '');
        }
    }

    const url = window.URL.createObjectURL(new Blob([response.data]));
    const link = document.createElement('a');
    link.href = url;
    link.setAttribute('download', filename);
    document.body.appendChild(link);
    link.click();
    link.remove();
    window.URL.revokeObjectURL(url);
};
