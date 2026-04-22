<script>
    import "carbon-components-svelte/css/white.css";
    import { Button, InlineNotification } from "carbon-components-svelte";
    import CodeEditor from "../components/CodeEditor.svelte";

    export let assertions = [];
    export let assertionResults = [];
    export let responseData = null;

    function addAssertion() {
        assertions = [
            ...assertions,
            {
                id: Date.now(),
                name: "",
                expression: "",
                enabled: true,
            },
        ];
    }

    function removeAssertion(id) {
        assertions = assertions.filter((a) => a.id !== id);
    }

    function getAssertionResult(id) {
        return assertionResults.find((r) => r.id === id);
    }

    function toggleEnabled(assertion) {
        assertion.enabled = !assertion.enabled;
        assertions = [...assertions];
    }
</script>

<div class="assertions-container">
    <div class="assertions-header">
        <h5>响应断言</h5>
        <Button on:click={addAssertion} size="small" kind="primary">
            添加断言
        </Button>
    </div>

    {#if assertions.length === 0}
        <div class="empty-state">
            <p>暂无断言，点击"添加断言"按钮创建</p>
            <p class="hint">
                使用方式: 可以通过 <code>response.json</code> 访问响应数据，
                通过 <code>response.status</code> 访问状态码
            </p>
            <p class="hint">
                示例: <code>response.json.code == 200</code> 或 <code>response.status != 404</code>
            </p>
        </div>
    {/if}

    {#each assertions as assertion (assertion.id)}
        {@const result = getAssertionResult(assertion.id)}
        <div class="assertion-item" class:failed={result && !result.passed} class:passed={result && result.passed}>
            <div class="assertion-header">
                <input
                    type="checkbox"
                    class="enable-checkbox"
                    checked={assertion.enabled}
                    on:change={() => toggleEnabled(assertion)}
                    title="启用/禁用断言"
                />
                <input
                    type="text"
                    class="assertion-name"
                    bind:value={assertion.name}
                    placeholder="断言名称 (可选)"
                />
                <Button
                    on:click={() => removeAssertion(assertion.id)}
                    size="small"
                    kind="danger--ghost"
                    class="remove-btn"
                >
                    删除
                </Button>
            </div>

            <div class="assertion-expression">
                <CodeEditor
                    bind:value={assertion.expression}
                    langtype="javascript"
                />
            </div>

            {#if result}
                <div class="assertion-result">
                    {#if result.passed}
                        <InlineNotification
                            lowContrast
                            kind="success"
                            title="✓ 通过"
                            subtitle={result.message || "断言执行成功"}
                            timeout={0}
                        />
                    {:else}
                        <InlineNotification
                            lowContrast
                            kind="error"
                            title="✗ 失败"
                            subtitle={result.error || result.message || "断言执行失败"}
                            timeout={0}
                        />
                    {/if}
                </div>
            {/if}
        </div>
    {/each}
</div>

<style>
    .assertions-container {
        height: 100%;
        overflow-y: auto;
        padding: 8px;
    }

    .assertions-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        margin-bottom: 10px;
    }

    .assertions-header h5 {
        margin: 0;
    }

    .empty-state {
        text-align: center;
        padding: 40px;
        color: #666;
    }

    .empty-state .hint {
        font-size: 12px;
        color: #888;
        margin: 5px 0;
    }

    .empty-state code {
        background: #f5f5f5;
        padding: 2px 6px;
        border-radius: 4px;
        font-family: monospace;
    }

    .assertion-item {
        border: 1px solid #e0e0e0;
        border-radius: 4px;
        margin-bottom: 10px;
        padding: 10px;
        transition: border-color 0.2s;
    }

    .assertion-item.passed {
        border-color: #4caf50;
        background-color: rgba(76, 175, 80, 0.05);
    }

    .assertion-item.failed {
        border-color: #f44336;
        background-color: rgba(244, 67, 54, 0.05);
    }

    .assertion-header {
        display: flex;
        align-items: center;
        gap: 8px;
        margin-bottom: 8px;
    }

    .enable-checkbox {
        width: 16px;
        height: 16px;
        cursor: pointer;
    }

    .assertion-name {
        flex: 1;
        padding: 6px 10px;
        border: 1px solid #ddd;
        border-radius: 4px;
        font-size: 14px;
    }

    .assertion-name:focus {
        outline: none;
        border-color: #4c9fe9;
    }

    .remove-btn {
        min-width: auto;
    }

    .assertion-expression {
        height: 100px;
        margin-bottom: 8px;
    }

    .assertion-result {
        margin-top: 8px;
    }
</style>
