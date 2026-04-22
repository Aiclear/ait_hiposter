<script>
    import "carbon-components-svelte/css/white.css";
    import {
        Button,
        Tabs,
        Tab,
        TabContent,
        InlineNotification,
        ProgressBar,
    } from "carbon-components-svelte";
    import BodyOutput from "./responses/bodyOutput.svelte";
    import HeadersOutput from "./responses/headersOutput.svelte";
    import JsonEditor from "./components/JsonEditor.svelte";

    export let result;
    export let responseStatus = "";
    export let responseHeaders;
    export let responseContentType;
    export let time;
    export let isLoading = false;
    export let isError = false;
    export let errMsg = "";
    export let assertionSummary = null;
    export let assertionResults = [];
    let outputType = "raw";
</script>

<div class="response" style="position:absolute; width: 100%;height: 100%;">
    {#if result}
        <div class="status">
            <span>Status:</span><span class="statusValue">{responseStatus}</span
            >
            <span>Time:</span> <span class="statusValue">{time}</span>
            {#if assertionSummary}
                <span>Assertions:</span>
                <span
                    class:statusSuccess={assertionSummary.allPassed}
                    class:statusFail={!assertionSummary.allPassed}
                >
                    {assertionSummary.passedCount}/{assertionSummary.totalCount}
                </span>
            {/if}
        </div>

        <div style="position:relative;top: -15px;height:100%;width:99.35%">
            <Tabs autoWidth>
                <Tab label="Body" />
                <Tab label="Headers" />
                {#if assertionResults.length > 0}
                    <Tab label="Assertions" />
                {/if}

                <svelte:fragment slot="content">
                    <TabContent style="padding:8px">
                        <Button
                            on:click={() => (outputType = "raw")}
                            kind="tertiary"
                            size="small"
                            style="font-size: small;width:10px;border-radius: 20px;text-align:center"
                            >Raw</Button
                        >
                        <Button
                            on:click={() => (outputType = "pretty")}
                            kind="tertiary"
                            size="small"
                            style="font-size: small;width:10px; margin-bottom: 5px;border-radius: 20px;text-align:center"
                            >Pretty</Button
                        >
                        <div>
                            {#if outputType == "pretty" && responseContentType.startsWith("application/json")}
                                <JsonEditor
                                    value={JSON.stringify(
                                        JSON.parse(result),
                                        null,
                                        4
                                    )}
                                />
                            {:else}
                                <BodyOutput {result} />
                            {/if}
                        </div>
                    </TabContent>
                    <TabContent
                        ><HeadersOutput
                            bind:headers={responseHeaders}
                        /></TabContent
                    >
                    {#if assertionResults.length > 0}
                        <TabContent style="padding:8px">
                            <div class="assertions-results">
                                {#each assertionResults as result (result.id)}
                                    <div
                                        class="assertion-result-item"
                                        class:passed={result.passed}
                                        class:failed={!result.passed}
                                    >
                                        <div class="assertion-result-header">
                                            <span class="assertion-icon">
                                                {#if result.passed}
                                                    <span class="icon-success">✓</span>
                                                {:else}
                                                    <span class="icon-error">✗</span>
                                                {/if}
                                            </span>
                                            <span class="assertion-status">
                                                {#if result.passed}
                                                    <span class="text-success">通过</span>
                                                {:else}
                                                    <span class="text-error">失败</span>
                                                {/if}
                                            </span>
                                        </div>
                                        <div class="assertion-result-message">
                                            {result.message || result.error}
                                        </div>
                                        {#if !result.passed && result.error}
                                            <div class="assertion-result-debug">
                                                <pre>{result.error}</pre>
                                            </div>
                                        {/if}
                                    </div>
                                {/each}
                            </div>
                        </TabContent>
                    {/if}
                </svelte:fragment>
            </Tabs>
        </div>
    {:else if isLoading}
        <ProgressBar size="sm" helperText="Loading..." />
    {:else}<div style="width:100%;">
            <span>Response</span>
            {#if isError}
                <InlineNotification
                    lowContrast
                    kind="error"
                    title="Error:"
                    timeout={5000}
                    subtitle={errMsg}
                />
            {/if}
        </div>
    {/if}
</div>

<style>
    .status {
        text-align: right;
        position: relative;
        top: 10px;
        left: -10px;
    }
    .response {
        border: 1px solid silver;
        text-align: left;
    }
    .statusValue {
        color: green;
        padding: 5px;
    }
    .statusSuccess {
        color: #4caf50;
        padding: 5px;
        font-weight: bold;
    }
    .statusFail {
        color: #f44336;
        padding: 5px;
        font-weight: bold;
    }
    .assertions-results {
        margin-top: 10px;
        max-height: 500px;
        overflow-y: auto;
    }
    .assertion-result-item {
        border: 1px solid #e0e0e0;
        border-radius: 4px;
        margin-bottom: 10px;
        padding: 12px;
        transition: all 0.2s;
    }
    .assertion-result-item.passed {
        border-color: #4caf50;
        background-color: rgba(76, 175, 80, 0.05);
    }
    .assertion-result-item.failed {
        border-color: #f44336;
        background-color: rgba(244, 67, 54, 0.05);
    }
    .assertion-result-header {
        display: flex;
        align-items: center;
        margin-bottom: 8px;
    }
    .assertion-icon {
        margin-right: 8px;
        font-size: 16px;
    }
    .icon-success {
        color: #4caf50;
    }
    .icon-error {
        color: #f44336;
    }
    .assertion-status {
        font-weight: bold;
    }
    .text-success {
        color: #4caf50;
    }
    .text-error {
        color: #f44336;
    }
    .assertion-result-message {
        font-size: 14px;
        color: #333;
        margin-bottom: 8px;
        font-family: monospace;
        background: #f5f5f5;
        padding: 6px 10px;
        border-radius: 4px;
    }
    .assertion-result-debug {
        margin-top: 8px;
        padding: 10px;
        background: #ffebee;
        border-radius: 4px;
        border-left: 3px solid #f44336;
    }
    .assertion-result-debug pre {
        margin: 0;
        font-size: 12px;
        color: #c62828;
        white-space: pre-wrap;
        font-family: monospace;
    }
</style>
