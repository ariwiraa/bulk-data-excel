import React, { Component, type ReactNode } from 'react';
import { AlertCircle, RefreshCw } from 'lucide-react';
import { Button } from './ui/button';

interface ErrorBoundaryProps {
    children: ReactNode;
}

interface ErrorBoundaryState {
    hasError: boolean;
    error: Error | null;
}

export class ErrorBoundary extends Component<ErrorBoundaryProps, ErrorBoundaryState> {
    constructor(props: ErrorBoundaryProps) {
        super(props);
        this.state = { hasError: false, error: null };
    }

    static getDerivedStateFromError(error: Error): ErrorBoundaryState {
        return { hasError: true, error };
    }

    componentDidCatch(error: Error, errorInfo: React.ErrorInfo) {
        console.error('Error Boundary caught an error:', error, errorInfo);
    }

    handleReset = () => {
        this.setState({ hasError: false, error: null });
        window.location.href = '/';
    };

    render() {
        if (this.state.hasError) {
            return (
                <div className="min-h-screen flex items-center justify-center p-4">
                    <div className="max-w-md w-full space-y-6 text-center">
                        <AlertCircle className="w-16 h-16 text-destructive mx-auto" />
                        <div>
                            <h1 className="text-2xl font-bold mb-2">Oops! Something went wrong</h1>
                            <p className="text-muted-foreground mb-4">
                                An unexpected error occurred. Please try refreshing the page.
                            </p>
                            {this.state.error && (
                                <details className="text-left text-sm bg-muted p-4 rounded-lg">
                                    <summary className="cursor-pointer font-medium mb-2">Error Details</summary>
                                    <pre className="whitespace-pre-wrap break-words text-xs">
                                        {this.state.error.toString()}
                                    </pre>
                                </details>
                            )}
                        </div>
                        <Button onClick={this.handleReset} className="w-full">
                            <RefreshCw className="w-4 h-4 mr-2" />
                            Return to Dashboard
                        </Button>
                    </div>
                </div>
            );
        }

        return this.props.children;
    }
}
