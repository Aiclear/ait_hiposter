<script>
    import "carbon-components-svelte/css/white.css";
    import {
        Tabs,
        Tab,
        TabContent,
        ProgressBar,
        StructuredList,
        StructuredListHead,
        StructuredListRow,
        StructuredListCell,
        StructuredListBody,
        Button,
        CopyButton,
        InlineNotification,
    } from "carbon-components-svelte";
    import Copy from "carbon-icons-svelte/lib/Copy.svelte";
    import Checkmark from "carbon-icons-svelte/lib/CheckmarkFilled.svelte";
    import Error from "carbon-icons-svelte/lib/CloseFilled.svelte";
    import JsonEditor from "./JsonEditor.svelte";
    import { executionResults, executionSummary, isExecuting } from "../store.js";

    let selectedResult = null;
    let outputType = "raw";

    function selectResult(result) {
        selectedResult = result;
        outputType = "raw";
    }

    function formatDuration(ms) {
        if (ms < 1000) return `${ms}ms`;
        return `${(ms / 1000).toFixed(2)}s`;
    }

    function getStatusColor(statusCode) {
        if (!statusCode) return "#da1e28";
        if (statusCode >= 200 && statusCode < 300) return "#2ecc71";
        if (statusCode >= 300 && statusCode < 400) return "#f39c12";
        if (statusCode >= 400 && statusCode < 500) return "#e67e22";
        return "#e74c3c";
    }

    function getMethodColor(method) {
        const colors = {
            GET: "#2ecc71",
            POST: "#3498db",
            PUT: "#f39c12",
            PATCH: "#9b59b6",
            DELETE: "#e74c3c",
            HEAD: "#1abc9c",
            OPTIONS: "#34495e",
        };
        return colors[method] || "#6c757d";
    }

    function copyToClipboard(text) {
        navigator.clipboard.writeText(text).then(() => {
            console.log("Copied to clipboard");
        }).catch(err => {
            console.error("Failed to copy:", err);
        });
    }

    function getHeaderValue(headers, key) {
        if (!headers) return "";
        const header = headers.find(h => h.key.toLowerCase() === key.toLowerCase());
        return header ? header.value : "";
    }

    $: $executionResults;
    $: $executionSummary;
    $: $isExecuting;
</script>

<div class="execution-summary">
    {#if $isExecuting}
        <div class="loading-state">
            <ProgressBar 
                size="sm" 
                helperText="Executing requests..." 
                indeterminate 
            />
            <p>Please wait while all requests are being executed...</p>
        </div>
    {:else if $executionResults && $executionResults.results && $executionResults.results.length > 0}
        <div class="summary-header">
            <h5>Execution Summary</h5>
            <div class="summary-stats">
                <div class="stat">
                    <span class="stat-label">Total Requests</span>
                    <span class="stat-value">{$executionSummary.totalRequests}</span>
                </div>
                <div class="stat success">
                    <span class="stat-label">Success</span>
                    <span class="stat-value">{$executionSummary.successCount}</span>
                </div>
                <div class="stat failure">
                    <span class="stat-label">Failed</span>
                    <span class="stat-value">{$executionSummary.failureCount}</span>
                </div>
                <div class="stat">
                    <span class="stat-label">Success Rate</span>
                    <span class="stat-value">{$executionSummary.successRate}%</span>
                </div>
                <div class="stat">
                    <span class="stat-label">Total Duration</span>
                    <span class="stat-value">{formatDuration($executionSummary.totalDuration)}</span>
                </div>
            </div>
        </div>

        <div class="summary-content">
            <Tabs autoWidth>
                <Tab label="Results List" />
                <Tab label="Response Details" disabled={!selectedResult} />

                <svelte:fragment slot="content">
                    <TabContent>
                        <div class="results-list">
                            <StructuredList>
                                <StructuredListHead>
                                    <StructuredListRow head>
                                        <StructuredListCell head>Status</StructuredListCell>
                                        <StructuredListCell head>Method</StructuredListCell>
                                        <StructuredListCell head>Name</StructuredListCell>
                                        <StructuredListCell head>URL</StructuredListCell>
                                        <StructuredListCell head>Duration</StructuredListCell>
                                    </StructuredListRow>
                                </StructuredListHead>
                                <StructuredListBody>
                                    {#each $executionResults.results as result (result.requestId)}
                                        <StructuredListRow 
                                            on:click={() => selectResult(result)}
                                            class={selectedResult?.requestId === result.requestId ? 'selected' : ''}
                                        >
                                            <StructuredListCell>
                                                <div class="status-indicator">
                                                    {#if result.success}
                                                        <Checkmark class="icon success" />
                                                    {:else}
                                                        <Error class="icon error" />
                                                    {/if}
                                                    <span 
                                                        class="status-code"
                                                        style="color: {getStatusColor(result.statusCode)}"
                                                    >
                                                        {result.statusCode || 'Error'}
                                                    </span>
                                                </div>
                                            </StructuredListCell>
                                            <StructuredListCell>
                                                <span 
                                                    class="method-badge"
                                                    style="background-color: {getMethodColor(result.method)}"
                                                >
                                                    {result.method}
                                                </span>
                                            </StructuredListCell>
                                            <StructuredListCell>
                                                <strong>{result.requestName}</strong>
                                            </StructuredListCell>
                                            <StructuredListCell class="url-cell">
                                                {result.URL}
                                            </StructuredListCell>
                                            <StructuredListCell>
                                                {formatDuration(result.durationMs)}
                                            </StructuredListCell>
                                        </StructuredListRow>
                                    {/each}
                                </StructuredListBody>
                            </StructuredList>
                        </div>
                    </TabContent>

                    <TabContent>
                        {#if selectedResult}
                            <div class="response-details">
                                <div class="response-header">
                                    <div class="response-info">
                                        <span class="response-name">{selectedResult.requestName}</span>
                                        <span 
                                            class="method-badge"
                                            style="background-color: {getMethodColor(selectedResult.method)}"
                                        >
                                            {selectedResult.method}
                                        </span>
                                        <span 
                                            class="status-badge"
                                            style="background-color: {getStatusColor(selectedResult.statusCode)}; color: white;"
                                        >
                                            {selectedResult.statusCode || 'Error'}
                                        </span>
                                        <span class="duration">{formatDuration(selectedResult.durationMs)}</span>
                                    </div>
                                    <Button 
                                        kind="tertiary" 
                                        size="small" 
                                        icon={Copy}
                                        on:click={() => copyToClipboard(selectedResult.bodyContent)}
                                    >
                                        Copy Response
                                    </Button>
                                </div>

                                <div class="response-url">
                                    <span class="label">URL:</span>
                                    <span class="value">{selectedResult.URL}</span>
                                    <CopyButton 
                                        on:click={() => copyToClipboard(selectedResult.URL)}
                                        style="margin-left: 8px;"
                                    />
                                </div>

                                {#if selectedResult.errorContent}
                                    <InlineNotification
                                        kind="error"
                                        title="Error"
                                        subtitle={selectedResult.errorContent}
                                    />
                                {/if}

                                <Tabs autoWidth style="margin-top: 16px;">
                                    <Tab label="Body" />
                                    <Tab label="Headers" />

                                    <svelte:fragment slot="content">
                                        <TabContent>
                                            <div class="body-content">
                                                {#if selectedResult.contentType && selectedResult.contentType.startsWith("application/json")}
                                                    <div class="output-controls">
                                                        <Button
                                                            on:click={() => (outputType = "raw")}
                                                            kind={outputType === "raw" ? "primary" : "tertiary"}
                                                            size="small"
                                                        >
                                                            Raw
                                                        </Button>
                                                        <Button
                                                            on:click={() => (outputType = "pretty")}
                                                            kind={outputType === "pretty" ? "primary" : "tertiary"}
                                                            size="small"
                                                        >
                                                            Pretty
                                                        </Button>
                                                    </div>
                                                    {#if outputType === "pretty"}
                                                        <div class="json-editor-wrapper">
                                                            <JsonEditor
                                                                value={JSON.stringify(
                                                                    JSON.parse(selectedResult.bodyContent || '{}'),
                                                                    null,
                                                                    4
                                                                )}
                                                            />
                                                        </div>
                                                    {:else}
                                                        <pre class="raw-output">{selectedResult.bodyContent || '(empty)'}</pre>
                                                    {/if}
                                                {:else}
                                                    <pre class="raw-output">{selectedResult.bodyContent || '(empty)'}</pre>
                                                {/if}
                                            </div>
                                        </TabContent>

                                        <TabContent>
                                            <div class="headers-content">
                                                {#if selectedResult.headers && selectedResult.headers.length > 0}
                                                    <StructuredList>
                                                        <StructuredListHead>
                                                            <StructuredListRow head>
                                                                <StructuredListCell head>Key</StructuredListCell>
                                                                <StructuredListCell head>Value</StructuredListCell>
                                                            </StructuredListRow>
                                                        </StructuredListHead>
                                                        <StructuredListBody>
                                                            {#each selectedResult.headers as header (header.key)}
                                                                <StructuredListRow>
                                                                    <StructuredListCell>
                                                                        <strong>{header.key}</strong>
                                                                    </StructuredListCell>
                                                                    <StructuredListCell>
                                                                        {header.value}
                                                                    </StructuredListCell>
                                                                </StructuredListRow>
                                                            {/each}
                                                        </StructuredListBody>
                                                    </StructuredList>
                                                {:else}
                                                    <p class="empty-text">No headers in response</p>
                                                {/if}
                                            </div>
                                        </TabContent>
                                    </svelte:fragment>
                                </Tabs>
                            </div>
                        {/if}
                    </TabContent>
                </svelte:fragment>
            </Tabs>
        </div>
    {:else}
        <div class="empty-state">
            <p>No execution results yet.</p>
            <p>Select a folder and click "Run All" to execute all requests.</p>
        </div>
    {/if}
</div>

<style>
    .execution-summary {
        padding: 16px;
        height: 100%;
        display: flex;
        flex-direction: column;
    }

    .loading-state {
        text-align: center;
        padding: 40px;
    }

    .loading-state p {
        margin-top: 16px;
        color: #6f6f6f;
    }

    .summary-header {
        margin-bottom: 16px;
    }

    .summary-header h5 {
        margin: 0 0 12px 0;
    }

    .summary-stats {
        display: flex;
        gap: 16px;
        flex-wrap: wrap;
    }

    .stat {
        display: flex;
        flex-direction: column;
        padding: 12px 20px;
        background-color: #f4f4f4;
        border-radius: 4px;
        min-width: 100px;
    }

    .stat.success {
        background-color: #e8f5e9;
    }

    .stat.success .stat-value {
        color: #2ecc71;
    }

    .stat.failure {
        background-color: #ffebee;
    }

    .stat.failure .stat-value {
        color: #e74c3c;
    }

    .stat-label {
        font-size: 12px;
        color: #6f6f6f;
        margin-bottom: 4px;
    }

    .stat-value {
        font-size: 24px;
        font-weight: bold;
    }

    .summary-content {
        flex: 1;
        overflow: hidden;
        display: flex;
        flex-direction: column;
    }

    .results-list {
        max-height: 400px;
        overflow-y: auto;
    }

    .status-indicator {
        display: flex;
        align-items: center;
        gap: 8px;
    }

    .icon {
        width: 16px;
        height: 16px;
    }

    .icon.success {
        color: #2ecc71;
    }

    .icon.error {
        color: #e74c3c;
    }

    .status-code {
        font-weight: bold;
    }

    .method-badge {
        padding: 2px 8px;
        border-radius: 4px;
        color: white;
        font-weight: bold;
        font-size: 11px;
    }

    .url-cell {
        max-width: 300px;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .response-details {
        height: 100%;
        display: flex;
        flex-direction: column;
    }

    .response-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        margin-bottom: 12px;
    }

    .response-info {
        display: flex;
        align-items: center;
        gap: 12px;
    }

    .response-name {
        font-weight: bold;
        font-size: 16px;
    }

    .status-badge {
        padding: 4px 12px;
        border-radius: 4px;
        font-weight: bold;
        font-size: 12px;
    }

    .duration {
        color: #6f6f6f;
        font-size: 14px;
    }

    .response-url {
        display: flex;
        align-items: center;
        padding: 8px 12px;
        background-color: #f9f9f9;
        border-radius: 4px;
        margin-bottom: 12px;
    }

    .response-url .label {
        font-weight: bold;
        margin-right: 8px;
    }

    .response-url .value {
        flex: 1;
        font-family: monospace;
        word-break: break-all;
    }

    .body-content {
        max-height: 300px;
        overflow-y: auto;
    }

    .output-controls {
        margin-bottom: 8px;
        display: flex;
        gap: 8px;
    }

    .json-editor-wrapper {
        height: 280px;
    }

    .raw-output {
        margin: 0;
        padding: 12px;
        background-color: #f4f4f4;
        border-radius: 4px;
        white-space: pre-wrap;
        word-break: break-all;
        font-family: monospace;
        font-size: 13px;
    }

    .headers-content {
        max-height: 300px;
        overflow-y: auto;
    }

    .empty-state {
        text-align: center;
        padding: 60px 20px;
        color: #6f6f6f;
    }

    .empty-state p {
        margin: 8px 0;
    }

    .empty-text {
        color: #8d8d8d;
        text-align: center;
        padding: 20px;
        font-style: italic;
    }

    :global(.bx--structured-list-row) {
        cursor: pointer;
    }

    :global(.bx--structured-list-row:hover) {
        background-color: #f4f4f4;
    }

    :global(.selected.bx--structured-list-row) {
        background-color: #e8f0fe;
    }
</style>
