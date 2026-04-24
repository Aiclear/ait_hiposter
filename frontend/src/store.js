import { writable, derived } from 'svelte/store';

export const folders = writable([]);
export const selectedFolder = writable(null);
export const selectedRequest = writable(null);
export const executionResults = writable(null);
export const isExecuting = writable(false);

export const selectedFolderRequests = derived(
    [selectedFolder, folders],
    ([$selectedFolder, $folders]) => {
        if (!$selectedFolder) return [];
        const folder = $folders.find(f => f.id === $selectedFolder.id);
        return folder ? folder.requests || [] : [];
    }
);

export const executionSummary = derived(
    executionResults,
    ($executionResults) => {
        if (!$executionResults) return null;
        return {
            totalRequests: $executionResults.totalRequests,
            successCount: $executionResults.successCount,
            failureCount: $executionResults.failureCount,
            totalDuration: $executionResults.totalDurationMs,
            executedAt: $executionResults.executedAt,
            successRate: $executionResults.totalRequests > 0 
                ? Math.round(($executionResults.successCount / $executionResults.totalRequests) * 100) 
                : 0
        };
    }
);
