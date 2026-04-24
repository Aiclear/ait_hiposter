<script>
    import "carbon-components-svelte/css/white.css";
    import {
        Button,
        TextInput,
        Modal,
        Select,
        SelectItem,
        NumberInput,
        InlineNotification,
    } from "carbon-components-svelte";
    import Add from "carbon-icons-svelte/lib/AddFilled.svelte";
    import Edit from "carbon-icons-svelte/lib/Edit.svelte";
    import Delete from "carbon-icons-svelte/lib/TrashCan.svelte";
    import Play from "carbon-icons-svelte/lib/PlayFilled.svelte";
    import FolderIcon from "carbon-icons-svelte/lib/Folder.svelte";
    import {
        CreateFolder,
        UpdateFolder,
        DeleteFolder,
        GetFolders,
        ExecuteFolder,
    } from "../../wailsjs/go/main/App.js";
    import {
        folders,
        selectedFolder,
        executionResults,
        isExecuting,
    } from "../store.js";

    let isCreateModalOpen = false;
    let isEditModalOpen = false;
    let isDeleteModalOpen = false;
    let newFolderName = "";
    let editFolderName = "";
    let editExecutionMode = "sequential";
    let editParallelCount = 5;
    let notificationMessage = "";
    let notificationKind = "success";
    let showNotification = false;

    async function loadFolders() {
        try {
            const result = await GetFolders();
            folders.set(result);
        } catch (e) {
            console.error("Failed to load folders:", e);
        }
    }

    async function handleCreateFolder() {
        if (!newFolderName.trim()) return;
        try {
            const folder = await CreateFolder(newFolderName.trim());
            folders.update(fs => [...fs, folder]);
            selectedFolder.set(folder);
            newFolderName = "";
            isCreateModalOpen = false;
            showNotificationMessage("Folder created successfully", "success");
        } catch (e) {
            showNotificationMessage("Failed to create folder: " + e.message, "error");
        }
    }

    async function handleEditFolder() {
        if (!$selectedFolder) return;
        try {
            const updated = await UpdateFolder(
                $selectedFolder.id,
                editFolderName,
                editExecutionMode,
                editParallelCount
            );
            folders.update(fs =>
                fs.map(f => (f.id === updated.id ? updated : f))
            );
            selectedFolder.set(updated);
            isEditModalOpen = false;
            showNotificationMessage("Folder updated successfully", "success");
        } catch (e) {
            showNotificationMessage("Failed to update folder: " + e.message, "error");
        }
    }

    async function handleDeleteFolder() {
        if (!$selectedFolder) return;
        try {
            await DeleteFolder($selectedFolder.id);
            folders.update(fs => fs.filter(f => f.id !== $selectedFolder.id));
            selectedFolder.set(null);
            isDeleteModalOpen = false;
            showNotificationMessage("Folder deleted successfully", "success");
        } catch (e) {
            showNotificationMessage("Failed to delete folder: " + e.message, "error");
        }
    }

    async function handleExecuteFolder() {
        if (!$selectedFolder) return;
        isExecuting.set(true);
        try {
            const result = await ExecuteFolder($selectedFolder.id);
            executionResults.set(result);
            showNotificationMessage(
                `Execution completed: ${result.successCount} success, ${result.failureCount} failed`,
                result.failureCount > 0 ? "warning" : "success"
            );
        } catch (e) {
            showNotificationMessage("Execution failed: " + e.message, "error");
        } finally {
            isExecuting.set(false);
        }
    }

    function selectFolder(folder) {
        selectedFolder.set(folder);
    }

    function openEditModal() {
        if (!$selectedFolder) return;
        editFolderName = $selectedFolder.name;
        editExecutionMode = $selectedFolder.executionMode || "sequential";
        editParallelCount = $selectedFolder.parallelCount || 5;
        isEditModalOpen = true;
    }

    function openDeleteModal() {
        if (!$selectedFolder) return;
        isDeleteModalOpen = true;
    }

    function showNotificationMessage(message, kind) {
        notificationMessage = message;
        notificationKind = kind;
        showNotification = true;
        setTimeout(() => {
            showNotification = false;
        }, 5000);
    }

    $: $selectedFolder;
    $: $folders;

    loadFolders();
</script>

<div class="folder-manager">
    <div class="header">
        <h5>Folders</h5>
        <Button
            kind="primary"
            size="small"
            icon={Add}
            on:click={() => (isCreateModalOpen = true)}
            iconDescription="Create folder"
        >
            New Folder
        </Button>
    </div>

    <div class="folder-list">
        {#each $folders as folder (folder.id)}
            <div
                class="folder-item {$selectedFolder?.id === folder.id ? 'selected' : ''}"
                on:click={() => selectFolder(folder)}
            >
                <FolderIcon class="folder-icon" />
                <span class="folder-name">{folder.name}</span>
                <span class="folder-count">({folder.requests?.length || 0})</span>
                <span class="execution-mode">
                    {folder.executionMode === "parallel" ? "Parallel" : "Sequential"}
                </span>
            </div>
        {:else}
            <div class="empty-state">No folders yet. Create one to get started.</div>
        {/each}
    </div>

    {#if $selectedFolder}
        <div class="folder-actions">
            <Button
                kind="primary"
                size="small"
                icon={Play}
                on:click={handleExecuteFolder}
                disabled={$isExecuting || $selectedFolder.requests?.length === 0}
                iconDescription="Run all requests"
            >
                {$isExecuting ? "Running..." : "Run All"}
            </Button>
            <Button
                kind="tertiary"
                size="small"
                icon={Edit}
                on:click={openEditModal}
                iconDescription="Edit folder"
            >
                Edit
            </Button>
            <Button
                kind="danger"
                size="small"
                icon={Delete}
                on:click={openDeleteModal}
                iconDescription="Delete folder"
            >
                Delete
            </Button>
        </div>
    {/if}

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
    on:submit={handleCreateFolder}
    on:close={() => (isCreateModalOpen = false)}
    modalHeading="Create New Folder"
    primaryButtonText="Create"
    secondaryButtonText="Cancel"
>
    <TextInput
        bind:value={newFolderName}
        labelText="Folder Name"
        placeholder="Enter folder name"
        required
    />
</Modal>

<Modal
    open={isEditModalOpen}
    on:submit={handleEditFolder}
    on:close={() => (isEditModalOpen = false)}
    modalHeading="Edit Folder"
    primaryButtonText="Save"
    secondaryButtonText="Cancel"
>
    <TextInput
        bind:value={editFolderName}
        labelText="Folder Name"
        placeholder="Enter folder name"
    />
    <div style="margin-top: 16px;">
        <label class="field-label">Execution Mode</label>
        <Select
            noLabel
            size="sm"
            bind:selected={editExecutionMode}
        >
            <SelectItem value="sequential" />
            <SelectItem value="parallel" />
        </Select>
    </div>
    {#if editExecutionMode === "parallel"}
        <div style="margin-top: 16px;">
            <NumberInput
                bind:value={editParallelCount}
                label="Parallel Count"
                helperText="Number of concurrent requests"
                min={1}
                max={20}
            />
        </div>
    {/if}
</Modal>

<Modal
    open={isDeleteModalOpen}
    on:submit={handleDeleteFolder}
    on:close={() => (isDeleteModalOpen = false)}
    modalHeading="Delete Folder"
    primaryButtonText="Delete"
    secondaryButtonText="Cancel"
    danger
>
    <p>
        Are you sure you want to delete the folder "<strong>{$selectedFolder?.name}</strong>"?
    </p>
    <p style="margin-top: 8px; color: #da1e28;">
        This will also delete all requests in this folder. This action cannot be undone.
    </p>
</Modal>

<style>
    .folder-manager {
        padding: 16px;
        border-right: 1px solid #e0e0e0;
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

    .folder-list {
        flex: 1;
        overflow-y: auto;
        margin-bottom: 16px;
    }

    .folder-item {
        display: flex;
        align-items: center;
        padding: 8px 12px;
        border-radius: 4px;
        cursor: pointer;
        margin-bottom: 4px;
        transition: background-color 0.2s;
    }

    .folder-item:hover {
        background-color: #f4f4f4;
    }

    .folder-item.selected {
        background-color: #e8f0fe;
        border-left: 3px solid #0f62fe;
    }

    .folder-icon {
        width: 20px;
        height: 20px;
        margin-right: 8px;
        color: #525252;
    }

    .folder-name {
        flex: 1;
        font-weight: 500;
    }

    .folder-count {
        color: #8d8d8d;
        margin-right: 8px;
        font-size: 12px;
    }

    .execution-mode {
        font-size: 11px;
        color: #6f6f6f;
        background-color: #e0e0e0;
        padding: 2px 8px;
        border-radius: 10px;
    }

    .empty-state {
        color: #8d8d8d;
        text-align: center;
        padding: 40px 20px;
        font-style: italic;
    }

    .folder-actions {
        display: flex;
        gap: 8px;
        flex-wrap: wrap;
    }

    .notification {
        position: fixed;
        top: 20px;
        right: 20px;
        z-index: 1000;
    }

    .field-label {
        display: block;
        font-weight: 600;
        margin-bottom: 8px;
        font-size: 12px;
    }
</style>
