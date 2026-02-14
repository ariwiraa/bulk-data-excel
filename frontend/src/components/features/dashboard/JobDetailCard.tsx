import React from 'react';
import { useJob } from '@/hooks/useJob';
import { Card, CardContent } from '@/components/ui/card';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { JobProgressBar } from '@/components/ui/JobProgressBar';
import { Button } from '@/components/ui/button';
import { Database, Activity, CheckCircle2, XCircle, Copy, Download, RefreshCw, Loader2, AlertCircle, FileText, Clock } from 'lucide-react';
import { formatRelativeTime } from '@/utils/date';
import { formatNumber } from '@/utils/format';
import { cn } from '@/lib/utils';
import type { LucideIcon } from 'lucide-react';

interface JobDetailCardProps {
    jobId: string;
    onViewErrors?: () => void;
    onDownloadReport?: () => void;
}

interface StatCardProps {
    label: string;
    value: string;
    icon: LucideIcon;
    color: 'green' | 'red' | 'blue' | 'purple';
}

const StatCard: React.FC<StatCardProps> = ({ label, value, icon: Icon, color }) => {
    const colorClasses = {
        green: {
            border: 'border-emerald-400/30',
            gradient: 'from-emerald-500/10 to-emerald-500/5',
            icon: 'text-emerald-500',
            iconBg: 'bg-emerald-500/10'
        },
        red: {
            border: 'border-red-400/30',
            gradient: 'from-red-500/10 to-red-500/5',
            icon: 'text-red-500',
            iconBg: 'bg-red-500/10'
        },
        blue: {
            border: 'border-blue-400/30',
            gradient: 'from-blue-500/10 to-blue-500/5',
            icon: 'text-blue-500',
            iconBg: 'bg-blue-500/10'
        },
        purple: {
            border: 'border-purple-400/30',
            gradient: 'from-purple-500/10 to-purple-500/5',
            icon: 'text-purple-500',
            iconBg: 'bg-purple-500/10'
        }
    };

    return (
        <div className={cn(
            "relative p-5 rounded-xl border bg-gradient-to-br",
            "transition-all duration-300 hover:shadow-md hover:scale-[1.02]",
            colorClasses[color].border,
            colorClasses[color].gradient
        )}>
            <div className="flex items-center justify-center mb-4">
                <div className={cn(
                    "p-2.5 rounded-lg",
                    colorClasses[color].iconBg
                )}>
                    <Icon className={cn("w-5 h-5", colorClasses[color].icon)} />
                </div>
            </div>
            <div>
                <p className="text-xs font-medium text-muted-foreground uppercase tracking-wider mb-1">
                    {label}
                </p>
                <p className="text-4xl font-bold tracking-tight">{value}</p>
            </div>
        </div>
    );
};

export const JobDetailCard: React.FC<JobDetailCardProps> = ({
    jobId,
    onViewErrors,
    onDownloadReport
}) => {
    const { data: job, isLoading, isError, refetch, isRefetching } = useJob(jobId);

    const handleCopyId = () => {
        navigator.clipboard.writeText(jobId);
    };

    if (isLoading) {
        return (
            <Card>
                <CardContent className="pt-6">
                    <div className="flex items-center justify-center py-12">
                        <Loader2 className="w-8 h-8 animate-spin text-muted-foreground" />
                    </div>
                </CardContent>
            </Card>
        );
    }

    if (isError || !job) {
        return (
            <Card>
                <CardContent className="pt-6">
                    <div className="text-center py-12">
                        <AlertCircle className="w-12 h-12 text-destructive mx-auto mb-4" />
                        <p className="text-sm text-muted-foreground">Failed to load job details</p>
                    </div>
                </CardContent>
            </Card>
        );
    }

    const stats = {
        totalRows: job.total_rows || 0,
        processedRows: job.processed_rows || 0,
        successCount: job.success_count || (job.status === 'completed' && !job.error_count ? job.processed_rows || 0 : 0),
        errorCount: job.error_count || 0
    };

    return (
        <div className="space-y-6">
            {/* Hero Header */}
            <Card className="overflow-hidden border-2">
                <CardContent className="p-6">
                    <div className="flex items-start justify-between gap-4">
                        <div className="flex items-start gap-4 flex-1">
                            <div className="p-3 bg-primary/10 rounded-xl">
                                <FileText className="w-6 h-6 text-primary" />
                            </div>
                            <div className="flex-1 min-w-0">
                                <h1 className="text-2xl font-bold mb-2 truncate">{job.filename}</h1>
                                <div className="flex items-center gap-3 flex-wrap">
                                    <div className="flex items-center gap-2 text-sm">
                                        <span className="text-muted-foreground flex items-center gap-1.5">
                                            Job ID:
                                        </span>
                                        <code className="px-2 py-1 bg-muted rounded text-xs font-mono">
                                            {job.id.substring(0, 8)}...
                                        </code>
                                        <button
                                            onClick={handleCopyId}
                                            className="p-1 hover:bg-muted rounded transition-colors flex items-center"
                                            title="Copy full Job ID"
                                        >
                                            <Copy className="w-3.5 h-3.5 text-muted-foreground hover:text-foreground" />
                                        </button>
                                    </div>
                                    <div className="flex items-center gap-1.5 text-sm text-muted-foreground">
                                        <Clock className="w-3.5 h-3.5" />
                                        <span>{formatRelativeTime(job.created_at)}</span>
                                    </div>
                                </div>
                            </div>
                        </div>
                        <StatusBadge status={job.status} />
                    </div>
                </CardContent>
            </Card>

            {/* Stats Grid */}
            <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
                <StatCard
                    label="Total Rows"
                    value={formatNumber(stats.totalRows)}
                    icon={Database}
                    color="blue"
                />
                <StatCard
                    label="Processed"
                    value={formatNumber(stats.processedRows)}
                    icon={Activity}
                    color="purple"
                />
                <StatCard
                    label="Success"
                    value={formatNumber(stats.successCount)}
                    icon={CheckCircle2}
                    color="green"
                />
                <StatCard
                    label="Errors"
                    value={formatNumber(stats.errorCount)}
                    icon={XCircle}
                    color="red"
                />
            </div>

            {/* Progress Section */}
            <Card>
                <CardContent className="p-6">
                    <div className="space-y-4">
                        <div className="flex items-center justify-between">
                            <h3 className="text-sm font-semibold text-muted-foreground uppercase tracking-wider">
                                Processing Progress
                            </h3>
                            <span className="text-sm text-muted-foreground">
                                Updated {formatRelativeTime(job.updated_at)}
                            </span>
                        </div>
                        <JobProgressBar processedRows={stats.processedRows} totalRows={stats.totalRows} />
                    </div>
                </CardContent>
            </Card>

            {/* Action Buttons */}
            {(job.status === 'processing' || stats.errorCount > 0) && (
                <Card>
                    <CardContent className="p-6">
                        <div className="flex flex-wrap gap-3">
                            {job.status === 'processing' && (
                                <Button
                                    variant="outline"
                                    onClick={() => refetch()}
                                    disabled={isRefetching}
                                    className="flex-1 min-w-[160px]"
                                >
                                    {isRefetching ? (
                                        <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                                    ) : (
                                        <RefreshCw className="w-4 h-4 mr-2" />
                                    )}
                                    Refresh Status
                                </Button>
                            )}

                            {stats.errorCount > 0 && onViewErrors && (
                                <Button
                                    variant="outline"
                                    onClick={onViewErrors}
                                    className="flex-1 min-w-[160px]"
                                >
                                    <AlertCircle className="w-4 h-4 mr-2" />
                                    View Errors ({stats.errorCount})
                                </Button>
                            )}

                            {job.status === 'completed' && stats.errorCount > 0 && onDownloadReport && (
                                <Button
                                    variant="default"
                                    onClick={onDownloadReport}
                                    className="flex-1 min-w-[160px]"
                                >
                                    <Download className="w-4 h-4 mr-2" />
                                    Download Report
                                </Button>
                            )}
                        </div>
                    </CardContent>
                </Card>
            )}
        </div>
    );
};
