<script>
    import "carbon-components-svelte/css/white.css";
    import { Button, TextInput, Modal, Select, SelectItem } from "carbon-components-svelte";
    import TrashCan from "carbon-icons-svelte/lib/TrashCan.svelte";
    import Edit from "carbon-icons-svelte/lib/Edit.svelte";
    import Send from "carbon-icons-svelte/lib/Send.svelte";
    import Reset from "carbon-icons-svelte/lib/Reset.svelte";
    import ChevronLeft from "carbon-icons-svelte/lib/ChevronLeft.svelte";
    import ChevronRight from "carbon-icons-svelte/lib/ChevronRight.svelte";
    
    import { getHistory, deleteHistoryItem, updateHistoryItem, clearAllHistory } from "../utils/historyStore.js";
    import { createEventDispatcher } from 'svelte';
    
    const dispatch = createEventDispatcher();
    
    export let onSelectHistory;
    export let onResendHistory;
    export let isOpen = true;
    
    let history = getHistory();
    let editingItem = null;
    let isEditModalOpen = false;
    let isClearConfirmOpen = false;
    
    let editMethod = "";
    let editUrl = "";
    let editBodyContent = "";
    let editContentType = "";
    
    const methods = ["GET", "POST", "PATCH", "DELETE", "HEAD"];
    const contentTypes = [
        { k: "none", v: "application/none" },
        { k: "x-www-from-urlencoded", v: "application/x-www-from-urlencoded" },
        { k: "JSON", v: "application/json" },
        { k: "Text", v: "application/text" },
        { k: "XML", v: "application/xml" },
        { k: "HTML", v: "application/html" },
        { k: "JavaScript", v: "application/javascript" },
    ];
    
    function refreshHistory() {
        history = getHistory();
    }
    
    function formatDate(timestamp) {
        const date = new Date(timestamp);
        return date.toLocaleString('zh-CN', {
            month: '2-digit',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit',
            second: '2-digit'
        });
    }
    
    function handleSelect(item) {
        if (onSelectHistory) {
            onSelectHistory(item);
        }
    }
    
    function handleResend(item) {
        if (onResendHistory) {
            onResendHistory(item);
        }
    }
    
    function handleDelete(item, event) {
        event.stopPropagation();
        if (confirm('确定要删除这条历史记录吗？')) {
            deleteHistoryItem(item.id);
            refreshHistory();
        }
    }
    
    function handleEdit(item, event) {
        event.stopPropagation();
        editingItem = item;
        editMethod = item.method || "";
        editUrl = item.url || "";
        editBodyContent = item.bodyContent || "";
        editContentType = item.contentType || "application/none";
        isEditModalOpen = true;
    }
    
    function saveEdit() {
        if (editingItem) {
            updateHistoryItem(editingItem.id, {
                method: editMethod,
                url: editUrl,
                bodyContent: editBodyContent,
                contentType: editContentType
            });
            refreshHistory();
            isEditModalOpen = false;
            editingItem = null;
        }
    }
    
    function handleClearAll() {
        isClearConfirmOpen = true;
    }
    
    function confirmClearAll() {
        clearAllHistory();
        refreshHistory();
        isClearConfirmOpen = false;
    }
    
    function toggleSidebar() {
        isOpen = !isOpen;
        dispatch('toggle', { isOpen });
    }
</script>

<div class="sidebar-container" class:open={isOpen}>
    <button class="toggle-btn" on:click={toggleSidebar}>
        {#if isOpen}
            <ChevronLeft />
        {:else}
            <ChevronRight />
        {/if}
    </button>
    
    {#if isOpen}
        <div class="sidebar-content">
            <div class="sidebar-header">
                <h3>历史记录</h3>
                <div class="header-actions">
                    <Button kind="ghost" size="small" icon={Reset} on:click={refreshHistory} iconDescription="刷新" />
                    {#if history.length > 0}
                        <Button kind="danger--ghost" size="small" on:click={handleClearAll}>清空</Button>
                    {/if}
                </div>
            </div>
            
            <div class="history-list">
                {#if history.length === 0}
                    <div class="empty-state">
                        <p>暂无历史记录</p>
                        <p class="hint">发送请求后将自动保存到历史记录</p>
                    </div>
                {:else}
                    {#each history as item (item.id)}
                        <div class="history-item" on:click={() => handleSelect(item)}>
                            <div class="item-header">
                                <span class="method {item.method?.toLowerCase() || 'get'}">
                                    {item.method || 'GET'}
                                </span>
                                <span class="timestamp">{formatDate(item.timestamp)}</span>
                            </div>
                            <div class="item-url" title={item.url}>
                                {item.url || '(无URL)'}
                            </div>
                            <div class="item-actions">
                                <Button 
                                    kind="ghost" 
                                    size="small" 
                                    icon={Send} 
                                    iconDescription="重新发送"
                                    on:click={(e) => {
                                        e.stopPropagation();
                                        handleResend(item);
                                    }}
                                />
                                <Button 
                                    kind="ghost" 
                                    size="small" 
                                    icon={Edit} 
                                    iconDescription="编辑"
                                    on:click={(e) => handleEdit(item, e)}
                                />
                                <Button 
                                    kind="ghost" 
                                    size="small" 
                                    icon={TrashCan} 
                                    iconDescription="删除"
                                    on:click={(e) => handleDelete(item, e)}
                                />
                            </div>
                        </div>
                    {/each}
                {/if}
            </div>
        </div>
    {/if}
</div>

<Modal
    open={isEditModalOpen}
    on:submit={saveEdit}
    on:close={() => { isEditModalOpen = false; editingItem = null; }}
    modalHeading="编辑历史记录"
    primaryButtonText="保存"
    secondaryButtonText="取消"
    danger={false}
>
    <div class="edit-form">
        <div class="form-group">
            <label>请求方法</label>
            <Select bind:selected={editMethod} size="sm">
                {#each methods as m}
                    <SelectItem value={m} text={m} />
                {/each}
            </Select>
        </div>
        
        <div class="form-group">
            <label>URL</label>
            <TextInput
                bind:value={editUrl}
                placeholder="输入请求URL..."
                size="sm"
            />
        </div>
        
        <div class="form-group">
            <label>Content-Type</label>
            <Select bind:selected={editContentType} size="sm">
                {#each contentTypes as { k, v }}
                    <SelectItem value={v} text={k} />
                {/each}
            </Select>
        </div>
        
        <div class="form-group">
            <label>请求体</label>
            <textarea
                bind:value={editBodyContent}
                placeholder="输入请求体内容..."
                rows="5"
            />
        </div>
    </div>
</Modal>

<Modal
    open={isClearConfirmOpen}
    on:submit={confirmClearAll}
    on:close={() => { isClearConfirmOpen = false; }}
    modalHeading="确认清空"
    primaryButtonText="确认清空"
    secondaryButtonText="取消"
    danger={true}
>
    <p>确定要清空所有历史记录吗？此操作不可恢复。</p>
</Modal>

<style>
    .sidebar-container {
        position: fixed;
        left: 0;
        top: 0;
        height: 100vh;
        z-index: 1000;
        display: flex;
        align-items: stretch;
        transition: left 0.3s ease;
    }
    
    .sidebar-container:not(.open) {
        left: -320px;
    }
    
    .toggle-btn {
        position: fixed;
        top: 50%;
        width: 24px;
        height: 60px;
        background: #393939;
        border: none;
        border-radius: 0 4px 4px 0;
        color: white;
        cursor: pointer;
        display: flex;
        align-items: center;
        justify-content: center;
        z-index: 1001;
        transition: background 0.2s, left 0.3s ease;
    }
    
    .sidebar-container.open .toggle-btn {
        left: 320px;
        transform: translateY(-50%);
    }
    
    .sidebar-container:not(.open) .toggle-btn {
        left: 0;
        transform: translateY(-50%);
        border-radius: 0 4px 4px 0;
    }
    
    .toggle-btn:hover {
        background: #4c9fe9;
    }
    
    .sidebar-content {
        width: 320px;
        height: 100%;
        background: #f4f4f4;
        border-right: 1px solid #d0d0d0;
        display: flex;
        flex-direction: column;
        box-shadow: 2px 0 8px rgba(0,0,0,0.1);
    }
    
    .sidebar-header {
        padding: 16px;
        border-bottom: 1px solid #d0d0d0;
        display: flex;
        justify-content: space-between;
        align-items: center;
        background: white;
    }
    
    .sidebar-header h3 {
        margin: 0;
        font-size: 16px;
        font-weight: 600;
        color: #393939;
    }
    
    .header-actions {
        display: flex;
        gap: 8px;
    }
    
    .history-list {
        flex: 1;
        overflow-y: auto;
        padding: 8px;
    }
    
    .empty-state {
        text-align: center;
        padding: 40px 20px;
        color: #8d8d8d;
    }
    
    .empty-state p {
        margin: 0;
    }
    
    .empty-state .hint {
        margin-top: 8px;
        font-size: 12px;
    }
    
    .history-item {
        background: white;
        border: 1px solid #e0e0e0;
        border-radius: 8px;
        padding: 12px;
        margin-bottom: 8px;
        cursor: pointer;
        transition: all 0.2s;
    }
    
    .history-item:hover {
        border-color: #4c9fe9;
        box-shadow: 0 2px 8px rgba(76, 159, 233, 0.2);
    }
    
    .item-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        margin-bottom: 8px;
    }
    
    .method {
        display: inline-block;
        padding: 2px 8px;
        border-radius: 4px;
        font-size: 11px;
        font-weight: 700;
        text-transform: uppercase;
    }
    
    .method.get {
        background: #61affe;
        color: white;
    }
    
    .method.post {
        background: #49cc90;
        color: white;
    }
    
    .method.patch {
        background: #50e3c2;
        color: white;
    }
    
    .method.delete {
        background: #f93e3e;
        color: white;
    }
    
    .method.head {
        background: #9012fe;
        color: white;
    }
    
    .timestamp {
        font-size: 11px;
        color: #8d8d8d;
    }
    
    .item-url {
        font-size: 12px;
        color: #393939;
        word-break: break-all;
        margin-bottom: 8px;
        line-height: 1.4;
    }
    
    .item-actions {
        display: flex;
        gap: 4px;
        padding-top: 8px;
        border-top: 1px solid #f0f0f0;
    }
    
    .edit-form {
        padding: 8px 0;
    }
    
    .form-group {
        margin-bottom: 16px;
    }
    
    .form-group label {
        display: block;
        margin-bottom: 8px;
        font-weight: 600;
        font-size: 12px;
        color: #393939;
    }
    
    .form-group textarea {
        width: 100%;
        padding: 8px;
        border: 1px solid #d0d0d0;
        border-radius: 4px;
        font-family: monospace;
        font-size: 13px;
        resize: vertical;
    }
    
    .form-group textarea:focus {
        outline: none;
        border-color: #4c9fe9;
        box-shadow: 0 0 0 2px rgba(76, 159, 233, 0.2);
    }
</style>
