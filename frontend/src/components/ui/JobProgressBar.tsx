import React from 'react';
import { Progress } from './progress';

interface JobProgressBarProps {
    processedRows: number;
    totalRows: number;
}

export const JobProgressBar: React.FC<JobProgressBarProps> = ({ processedRows, totalRows }) => {
    const percentage = totalRows > 0
        ? Math.round((processedRows / totalRows) * 100)
        : processedRows > 0 ? 100 : 0;

    return (
        <div className="space-y-2">
            <div className="flex justify-between text-sm">
                <span className="text-muted-foreground">
                    {processedRows.toLocaleString()} / {totalRows.toLocaleString()} rows
                </span>
                <span className="font-medium">{percentage}%</span>
            </div>
            <Progress value={percentage} className="h-2" />
        </div>
    );
};
