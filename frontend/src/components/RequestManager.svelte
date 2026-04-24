<script>
    import "carbon-components-svelte/css/white.css";
    import {
        Button,
        TextInput,
        Modal,
        InlineNotification,
        Select,
        SelectItem,
    } from "carbon-components-svelte";
    import Add from "carbon-icons-svelte/lib/AddFilled.svelte";
    import Edit from "carbon-icons-svelte/lib/Edit.svelte";
    import Delete from "carbon-icons-svelte/lib/TrashCan.svelte";
    import Play from "carbon-icons-svelte/lib/PlayFilled.svelte";
    import {
        CreateRequest,
        UpdateRequest,
        DeleteRequest,
        ExecuteRequest,
        GetFolders,
    } from "../../wailsjs/go/main/App.js";
    import {
        folders,
        selectedFolder,
        selectedRequest,
        executionResults,
        isExecuting,
    } from "../store.js";

    let isCreateModalOpen = false;
    let isEditModalOpen = false;
    let isDeleteModalOpen = false;
    let isExecuteModalOpen = false;
    let executingRequest = null;
    let notificationMessage = "";
    let notificationKind = "success";
    let showNotification = false;

    let newRequestName = "";
    let newRequestMethod = "GET";
    let newRequestUrl = "";
    let newRequestBody = "";
    let newRequestContentType = "application/none";
    let newRequestHeaders = [{ id: 0, key: "", value: "" }];
    let newRequestParams = [{ id: 0, key: "", value: "" }];

    let editRequestName = "";
    let editRequestMethod = "GET";
    let editRequestUrl = "";
    let editRequestBody = "";
    let editRequestContentType = "application/none";
    let editRequestHeaders = [{ id: 0, key: "", value: "" }];
    let editRequestParams = [{ id: 0, key: "", value: "" }];

    const methods = ["GET", "POST", "PATCH", "DELETE", "HEAD", "PUT", "OPTIONS"];
    const contentTypes = [
        "application/none",
        "application/json",
        "application/x-www-form-urlencoded",
        "text/xml",
        "text/html",
        "text/plain",
        "application/octet-stream",
    ];

    function showNotificationMessage(message, kind) {
        notificationMessage = message;
        notificationKind = kind;
        showNotification = true;
        setTimeout(() => {
            showNotification = false;
        }, 5000);
    }

    async function refreshFolders() {
        try {
            const result = await GetFolders();
            folders.set(result);
            if ($selectedFolder) {
                const updated = result.find(f => f.id === $selectedFolder.id);
                if (updated) {
                    selectedFolder.set(updated);
                }
            }
        } catch (e) {
            console.error("Failed to refresh folders:", e);
        }
    }

    function openCreateModal() {
        newRequestName = "";
        newRequestMethod = "GET";
        newRequestUrl = "";
        newRequestBody = "";
        newRequestContentType = "application/none";
        newRequestHeaders = [{ id: 0, key: "", value: "" }];
        newRequestParams = [{ id: 0, key: "", value: "" }];
        isCreateModalOpen = true;
    }

    function openEditModal(request) {
        selectedRequest.set(request);
        editRequestName = request.name || "";
        editRequestMethod = request.method || "GET";
        editRequestUrl = request.url || "";
        editRequestBody = request.body || "";
        editRequestContentType = request.contentType || "application/none";
        editRequestHeaders = request.headers?.length > 0 
            ? request.headers.map((h, i) => ({ id: i, key: h.key || "", value: h.value || "" }))
            : [{ id: 0, key: "", value: "" }];
        editRequestParams = request.params?.length > 0 
            ? request.params
            : [{ id: 0, key: "", value: "" }];
        isEditModalOpen = true;
    }

    function openDeleteModal(request) {
        selectedRequest.set(request);
        isDeleteModalOpen = true;
    }

    async function handleCreateRequest() {
        if (!$selectedFolder || !newRequestName.trim() || !newRequestUrl.trim()) return;
        
        try {
            const validHeaders = newRequestHeaders.filter(h => h.key.trim() !== "");
            const validParams = newRequestParams.filter(p => p.key.trim() !== "");
            
            await CreateRequest(
                $selectedFolder.id,
                newRequestName.trim(),
                newRequestMethod,
                newRequestUrl.trim(),
                newRequestBody,
                newRequestContentType,
                validHeaders,
                validParams
            );
            
            await refreshFolders();
            isCreateModalOpen = false;
            showNotificationMessage("Request created successfully", "success");
        } catch (e) {
            showNotificationMessage("Failed to create request: " + e.message, "error");
        }
    }

    async function handleEditRequest() {
        if (!$selectedRequest) return;
        
        try {
            const validHeaders = editRequestHeaders.filter(h => h.key.trim() !== "");
            const validParams = editRequestParams.filter(p => p.key.trim() !== "");
            
            await UpdateRequest(
                $selectedRequest.id,
                editRequestName.trim() || $selectedRequest.name,
                editRequestMethod || $selectedRequest.method,
                editRequestUrl.trim() || $selectedRequest.url,
                editRequestBody,
                editRequestContentType,
                validHeaders,
                validParams
            );
            
            await refreshFolders();
            isEditModalOpen = false;
            showNotificationMessage("Request updated successfully", "success");
        } catch (e) {
            showNotificationMessage("Failed to update request: " + e.message, "error");
        }
    }

    async function handleDeleteRequest() {
        if (!$selectedRequest) return;
        
        try {
            await DeleteRequest($selectedRequest.id);
            await refreshFolders();
            isDeleteModalOpen = false;
            showNotificationMessage("Request deleted successfully", "success");
        } catch (e) {
            showNotificationMessage("Failed to delete request: " + e.message, "error");
        }
    }

    async function handleExecuteRequest(request) {
        executingRequest = request;
        isExecuting.set(true);
        
        try {
            const result = await ExecuteRequest(request.id);
            executionResults.set({
                folderId: $selectedFolder?.id,
                folderName: $selectedFolder?.name,
                totalRequests: 1,
                successCount: result.success ? 1 : 0,
                failureCount: result.success ? 0 : 1,
                totalDurationMs: result.durationMs,
                results: [result],
                executedAt: result.executedAt,
            });
            
            showNotificationMessage(
                result.success 
                    ? `Request succeeded in ${result.durationMs}ms` 
                    : `Request failed: ${result.httpStatus || result.errorContent}`,
                result.success ? "success" : "error"
            );
        } catch (e) {
            showNotificationMessage("Execution failed: " + e.message, "error");
        } finally {
            isExecuting.set(false);
            executingRequest = null;
        }
    }

    function addHeader(list) {
        const newId = list.length;
        list.push({ id: newId, key: "", value: "" });
    }

    function removeHeader(list) {
        if (list.length > 1) {
            list.pop();
        }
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

    $: $selectedFolder;
    $: $selectedRequest;
    $: $folders;
</script>

<div class="request-manager">
    <div class="header">
        <h5>
            {#if $selectedFolder}
                Requests in "{ $selectedFolder.name }"
            {:else}
                Select a folder to view requests
            {/if}
        </h5>
        {#if $selectedFolder}
            <Button
                kind="primary"
                size="small"
                icon={Add}
                on:click={openCreateModal}
                iconDescription="Add request"
            >
                Add Request
            </Button>
        {/if}
    </div>

    <div class="request-list">
        {#if $selectedFolder}
            {#each $selectedFolder.requests || [] as request (request.id)}
                <div class="request-item">
                    <div class="request-info">
                        <span 
                            class="method-badge"
                            style="background-color: {getMethodColor(request.method)}"
                        >
                            {request.method}
                        </span>
                        <span class="request-name">{request.name}</span>
                        <span class="request-url">{request.url}</span>
                    </div>
                    <div class="request-actions">
                        <Button
                            kind="primary"
                            size="small"
                            icon={Play}
                            on:click={() => handleExecuteRequest(request)}
                            disabled={$isExecuting}
                            iconDescription="Execute request"
                            hasIconOnly
                        />
                        <Button
                            kind="tertiary"
                            size="small"
                            icon={Edit}
                            on:click={() => openEditModal(request)}
                            iconDescription="Edit request"
                            hasIconOnly
                        />
                        <Button
                            kind="danger"
                            size="small"
                            icon={Delete}
                            on:click={() => openDeleteModal(request)}
                            iconDescription="Delete request"
                            hasIconOnly
                        />
                    </div>
                </div>
            {:else}
                <div class="empty-state">
                    No requests in this folder. Click "Add Request" to create one.
                </div>
            {/each}
        {:else}
            <div class="empty-state">
                Select a folder from the left panel to view and manage requests.
            </div>
        {/if}
    </div>

    {#if showNotification}
        <InlineNotification
            class="notification"
            kind={notificationKind}
            title={notificationKind === "error" ? "Error" : notificationKind === "warning" ? "Warning" : "Success"}
            subtitle={notificationMessage}
            timeout={5000}
            on:close={() => (showNotification = false)}
        />
    {/if}
</div>

<Modal
    open={isCreateModalOpen}
    on:submit={handleCreateRequest}
    on:close={() => (isCreateModalOpen = false)}
    modalHeading="Create New Request"
    primaryButtonText="Create"
    secondaryButtonText="Cancel"
    size="lg"
>
    <div class="form-section">
        <TextInput
            bind:value={newRequestName}
            labelText="Request Name"
            placeholder="Enter request name"
            required
        />
    </div>
    <div class="form-section">
        <div class="method-url-row">
            <div class="select-wrapper">
                <label class="field-label">Method</label>
                <Select
                    noLabel
                    size="sm"
                    bind:selected={newRequestMethod}
                >
                    {#each methods as m}
                        <SelectItem value={m} />
                    {/each}
                </Select>
            </div>
            <div class="text-input-wrapper">
                <label class="field-label">URL</label>
                <TextInput
                    hideLabel
                    labelText="URL"
                    size="sm"
                    bind:value={newRequestUrl}
                    placeholder="https://example.com/api"
                />
            </div>
        </div>
    </div>
    <div class="form-section">
        <label class="field-label">Content Type</label>
        <Select
            noLabel
            size="sm"
            bind:selected={newRequestContentType}
        >
            {#each contentTypes as ct}
                <SelectItem value={ct} />
            {/each}
        </Select>
    </div>
    {#if newRequestContentType !== "application/none"}
        <div class="form-section">
            <TextInput
                bind:value={newRequestBody}
                labelText="Request Body"
                placeholder="Enter request body"
            />
        </div>
    {/if}
    <div class="form-section">
        <label class="section-label">Query Parameters</label>
        <div class="header-list">
            <div class="header-row header-title">
                <span>KEY</span>
                <span>VALUE</span>
            </div>
            {#each newRequestParams as param (param.id)}
                <div class="header-row">
                    <TextInput
                        bind:value={param.key}
                        placeholder="Key"
                        size="sm"
                        light
                    />
                    <TextInput
                        bind:value={param.value}
                        placeholder="Value"
                        size="sm"
                        light
                    />
                </div>
            {/each}
            <div class="header-actions">
                <Button kind="tertiary" size="small" on:click={() => addHeader(newRequestParams)}>+ Add Param</Button>
                <Button kind="tertiary" size="small" on:click={() => removeHeader(newRequestParams)}>- Remove</Button>
            </div>
        </div>
    </div>
    <div class="form-section">
        <label class="section-label">Headers</label>
        <div class="header-list">
            <div class="header-row header-title">
                <span>KEY</span>
                <span>VALUE</span>
            </div>
            {#each newRequestHeaders as header (header.id)}
                <div class="header-row">
                    <TextInput
                        bind:value={header.key}
                        placeholder="Key"
                        size="sm"
                        light
                    />
                    <TextInput
                        bind:value={header.value}
                        placeholder="Value"
                        size="sm"
                        light
                    />
                </div>
            {/each}
            <div class="header-actions">
                <Button kind="tertiary" size="small" on:click={() => addHeader(newRequestHeaders)}>+ Add Header</Button>
                <Button kind="tertiary" size="small" on:click={() => removeHeader(newRequestHeaders)}>- Remove</Button>
            </div>
        </div>
    </div>
</Modal>

<Modal
    open={isEditModalOpen}
    on:submit={handleEditRequest}
    on:close={() => (isEditModalOpen = false)}
    modalHeading="Edit Request"
    primaryButtonText="Save"
    secondaryButtonText="Cancel"
    size="lg"
>
    <div class="form-section">
        <TextInput
            bind:value={editRequestName}
            labelText="Request Name"
            placeholder="Enter request name"
        />
    </div>
    <div class="form-section">
        <div class="method-url-row">
            <div class="select-wrapper">
                <label class="field-label">Method</label>
                <Select
                    noLabel
                    size="sm"
                    bind:selected={editRequestMethod}
                >
                    {#each methods as m}
                        <SelectItem value={m} />
                    {/each}
                </Select>
            </div>
            <div class="text-input-wrapper">
                <label class="field-label">URL</label>
                <TextInput
                    hideLabel
                    labelText="URL"
                    size="sm"
                    bind:value={editRequestUrl}
                    placeholder="https://example.com/api"
                />
            </div>
        </div>
    </div>
    <div class="form-section">
        <label class="field-label">Content Type</label>
        <Select
            noLabel
            size="sm"
            bind:selected={editRequestContentType}
        >
            {#each contentTypes as ct}
                <SelectItem value={ct} />
            {/each}
        </Select>
    </div>
    {#if editRequestContentType !== "application/none"}
        <div class="form-section">
            <TextInput
                bind:value={editRequestBody}
                labelText="Request Body"
                placeholder="Enter request body"
            />
        </div>
    {/if}
    <div class="form-section">
        <label class="section-label">Query Parameters</label>
        <div class="header-list">
            <div class="header-row header-title">
                <span>KEY</span>
                <span>VALUE</span>
            </div>
            {#each editRequestParams as param (param.id)}
                <div class="header-row">
                    <TextInput
                        bind:value={param.key}
                        placeholder="Key"
                        size="sm"
                        light
                    />
                    <TextInput
                        bind:value={param.value}
                        placeholder="Value"
                        size="sm"
                        light
                    />
                </div>
            {/each}
            <div class="header-actions">
                <Button kind="tertiary" size="small" on:click={() => addHeader(editRequestParams)}>+ Add Param</Button>
                <Button kind="tertiary" size="small" on:click={() => removeHeader(editRequestParams)}>- Remove</Button>
            </div>
        </div>
    </div>
    <div class="form-section">
        <label class="section-label">Headers</label>
        <div class="header-list">
            <div class="header-row header-title">
                <span>KEY</span>
                <span>VALUE</span>
            </div>
            {#each editRequestHeaders as header (header.id)}
                <div class="header-row">
                    <TextInput
                        bind:value={header.key}
                        placeholder="Key"
                        size="sm"
                        light
                    />
                    <TextInput
                        bind:value={header.value}
                        placeholder="Value"
                        size="sm"
                        light
                    />
                </div>
            {/each}
            <div class="header-actions">
                <Button kind="tertiary" size="small" on:click={() => addHeader(editRequestHeaders)}>+ Add Header</Button>
                <Button kind="tertiary" size="small" on:click={() => removeHeader(editRequestHeaders)}>- Remove</Button>
            </div>
        </div>
    </div>
</Modal>

<Modal
    open={isDeleteModalOpen}
    on:submit={handleDeleteRequest}
    on:close={() => (isDeleteModalOpen = false)}
    modalHeading="Delete Request"
    primaryButtonText="Delete"
    secondaryButtonText="Cancel"
    danger
>
    <p>
        Are you sure you want to delete the request "<strong>{$selectedRequest?.name}</strong>"?
    </p>
    <p style="margin-top: 8px; color: #da1e28;">
        This action cannot be undone.
    </p>
</Modal>

<style>
    .request-manager {
        padding: 16px;
        height: 100%;
        display: flex;
        flex-direction: column;
    }

    .header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        margin-bottom: 16px;
    }

    .header h5 {
        margin: 0;
    }

    .request-list {
        flex: 1;
        overflow-y: auto;
    }

    .request-item {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 12px 16px;
        border: 1px solid #e0e0e0;
        border-radius: 4px;
        margin-bottom: 8px;
        transition: border-color 0.2s;
    }

    .request-item:hover {
        border-color: #0f62fe;
    }

    .request-info {
        display: flex;
        align-items: center;
        flex: 1;
        min-width: 0;
    }

    .method-badge {
        padding: 4px 12px;
        border-radius: 4px;
        color: white;
        font-weight: bold;
        font-size: 12px;
        margin-right: 12px;
        min-width: 60px;
        text-align: center;
    }

    .request-name {
        font-weight: 500;
        margin-right: 12px;
        min-width: 100px;
    }

    .request-url {
        color: #6f6f6f;
        font-size: 13px;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .request-actions {
        display: flex;
        gap: 8px;
        margin-left: 16px;
    }

    .empty-state {
        color: #8d8d8d;
        text-align: center;
        padding: 40px 20px;
        font-style: italic;
    }

    .form-section {
        margin-bottom: 20px;
    }

    .method-url-row {
        display: flex;
        gap: 16px;
    }

    .select-wrapper {
        flex-shrink: 0;
        width: 120px;
    }

    .text-input-wrapper {
        flex: 1;
    }

    .field-label {
        display: block;
        font-weight: 600;
        margin-bottom: 8px;
        font-size: 12px;
    }

    .section-label {
        display: block;
        font-weight: 600;
        margin-bottom: 8px;
    }

    .header-list {
        border: 1px solid #e0e0e0;
        border-radius: 4px;
        overflow: hidden;
    }

    .header-row {
        display: flex;
        padding: 8px;
        border-bottom: 1px solid #e0e0e0;
    }

    .header-row:last-child {
        border-bottom: none;
    }

    .header-title {
        background-color: #f4f4f4;
        font-weight: 600;
    }

    .header-title span {
        flex: 1;
        padding: 4px 8px;
    }

    .header-row :global(.bx--text-input-wrapper) {
        flex: 1;
        margin: 0 4px;
    }

    .header-actions {
        padding: 8px;
        display: flex;
        gap: 8px;
        background-color: #f9f9f9;
    }

    .notification {
        position: fixed;
        top: 20px;
        right: 20px;
        z-index: 1000;
    }
</style>
