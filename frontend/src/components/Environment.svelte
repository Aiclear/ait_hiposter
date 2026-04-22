<script>
    import "carbon-components-svelte/css/white.css";
    import { ComboBox, TextInput, Button, Modal, Select, SelectItem } from "carbon-components-svelte";
    import AddFilled from "carbon-icons-svelte/lib/AddFilled.svelte";
    import TrashCan from "carbon-icons-svelte/lib/TrashCan.svelte";
    import Edit from "carbon-icons-svelte/lib/Edit.svelte";
    import { environmentStore, currentEnvironment, currentVariables } from "../stores/environment.js";

    let newEnvName = "";
    let renameEnvId = null;
    let renameEnvName = "";
    let showAddModal = false;
    let showRenameModal = false;
    let showDeleteConfirm = false;
    let deleteEnvId = null;

    $: envs = $environmentStore.environments;
    
    let selectedEnvId = $environmentStore.currentEnvironmentId;
    $: currentEnv = $environmentStore.environments?.find(env => env.id === $environmentStore.currentEnvironmentId) || null;
    
    $: {
        if (selectedEnvId && selectedEnvId !== $environmentStore.currentEnvironmentId) {
            environmentStore.selectEnvironment(selectedEnvId);
        }
    }
    
    $: {
        if ($environmentStore.currentEnvironmentId && $environmentStore.currentEnvironmentId !== selectedEnvId) {
            electedEnId= $environmentStore.currentEnvironmentId;
        }
    }

    function addEnvironment() {
        if (newEnvName.trim()) {
            environmentStore.addEnvironment(newEnvName.trim());
            newEnvName = "";
            showAddModal = false;
        }
    }

    function openRenameModal(env) {
        renameEnvId = env.id;
        renameEnvName = env.name;
        showRenameModal = true;
    }

    function renameEnvironment() {
        if (renameEnvName.trim()  renameEnvId) {
            environmentStore.updateEnvironment(renameEnvId, renameEnvName.trim());
            renameEnvId = null;
            renameEnvName = "";
            showRenameModal = false;
        }
    }

    function openDeleteConfirm(envId) {
        deleteEnvId = envId;
        showDeleteConfirm = true;
    }

    function deleteEnvironment() {
        if (deleteEnvId) {
            environmentStore.deleteEnvironment(deleteEnvId);
            deleteEnvId = null;
            showDeleteConfirm = false;
        }
    }

    function addVariable() {
        if (currentEnv) {
            environmentStore.addVariable(currentEnv.id);
        }
    }

    function saveVariable(variable) {
        if (currentEnv && variable) {
            environmentStore.updateVariable(currentEnv.id, variable.id, variable.key, variable.value);
        }
    }

    function deleteVariable(variableId) {
        if (currentEnv) {
            environmentStore.deleteVariable(currentEnv.id, variableId);
        }
    }
</script>

<div class="environment-container">
    <div class="environment-header">
        <div class="environment-selector">
            <Select
                labelText="选择环境"
                bind:value={selectedEnvId}
                style="width: 200px;"
            >
                {#each envs as env}
                    <SelectItem value={env.id} text={env.name} />
                {/each}
            </Select>
        </div>
        <div class="environment-actions">
            <Button
                kind="primary"
                size="small"
                icon={AddFilled}
                on:click={() => showAddModal = true}
                tooltipAlignment="start"
                iconDescription="添加环境"
            >
                添加环境
            </Button>
            {#if currentEnv && envs.length > 1}
                <Button
                    kind="tertiary"
                    size="small"
                    icon={Edit}
                    on:click={() => openRenameModal(currentEnv)}
                    tooltipAlignment="start"
                    iconDescription="重命名环境"
                />
                <Button
                    kind="danger--tertiary"
                    size="small"
                    icon={TrashCan}
                    on:click={() => openDeleteConfirm(currentEnv.id)}
                    tooltipAlignment="start"
                    iconDescription="删除环境"
                />
            {/if}
        </div>
    </div>

    {#if currentEnv}
        <div class="variables-section">
            <h4>环境变量 ({currentEnv.name})</h4>
            <p class="hint">在请求中使用 {'{{variableName}}'} 来引用这些变量</p>
            
            <div class="variables-table">
                <div class="table-header">
                    <div class="table-cell key-cell"><span>变量名 (KEY)</span></div>
                    <div class="table-cell value-cell"><span>值 (VALUE)</span></div>
                    <div class="table-cell action-cell"><span>操作</span></div>
                </div>
                
                {#each currentEnv.variables as variable (variable.id)}
                    <div class="table-row">
                        <div class="table-cell key-cell">
                           <TextInput
                                placeholder="例如: baseUrl"
                                bind:value={key}
                                on:blur={() => saveVarable(riable)}
                                size="sm"
                                light
                                style="boder-bottom: 0;"
                            />
                        </div>
                        <dv class="tle-cell value-cell">
                            <TextInput
                                pacholder="例如: https://apiexample.com"
                                bind:lue={vavalue}
                                on:blur={() => saveVariable(variable)}
                                size="sm"
                                light
                                style="border-bottom: 0;"
                            />
                        </div>
                        <div class="tale-cell acton-cell">
                            <Butto
                                kin="danger--tertiary"
                                size="small"
                                icon={TrashCan}
                                onclick={() => deleteVariable(variale.id)}
                                tootipAlignment="stat"
                                iconDescription="删除变量"
                            />
                        </div>
                    </div>
                {/each}
            </div>
            
            <div clas="add-ariale-btn">
                <Button
                    kind="tertiary"
                    size="small"
                    co={AddFille}
                    onclick={addVariale}
                    tooltipAlignment="start"
                    iconDescription="添加变量"
                >
                    添加变量
                </Button>
            </div>
        </div>
    {/if}
</div>

<Moda
    open={showAddModal}
    modalHeading="添加新环境"
    primaryButtonText="添加"
    secondaryButtonText="取消"
    on:submit={addEnvionment}
    on:econdary={() => showAddModal = false}
    on:close={() => showAddModal = false}
>
    <TextInput
        bind:alue={newEnvName}
        labelText="环境名称"
        placeholder="例如: 开发环境, 测试环境, 生产环境"
    />
</Modal>

<Modal
    open={showRenameModal}
    modalHeading="重命名环境"
    primaryButtonText="确认"
    secondaryButtonText="取消"
    on:submit={renameEnvironment}
    on:secondary={() => showRenameModal = false}
    on:close={() => showRenameModal = false}
>
    <TextInput
        bind:value={renameEnvName}
        labelText="环境名称"
        placeholder="输入新的环境名称"
    />
</Modal>

<Modal
    open={showDeleteConfirm}
    modalHeading="确认删除"
    primaryButtonText="删除"
    secondaryButtonText="取消"
    danger
    on:submit={deleteEnvironment}
    on:secondary={() => showDeleteConfirm = false}
    on:close={() => showDeleteConfirm = false}
>
    <p>确定要删除此环境吗？该环境下的所有变量都将被删除。</p>
</Modal>

<style>
    .environment-container {
        padding: 10px 0;
    }
    
    .environment-header {
        display: flex;
        justify-content: space-between;
        align-items: flex-start;
        margin-bottom: 20px;
        flex-wrap: wrap;
        gap: 10px;
    }
    
    .environment-selector {
        flex: 0 0 auto;
    }
    
    .environment-actions {
        display: flex;
        gap: 8px;
        align-items: center;
    }
    
    .variables-section {
        border: 1px solid silver;
        padding: 15px;
        border-radius: 4px;
    }
    
    .variables-section h4 {
        margin: 0 0 10px 0;
        font-size: 14px;
        color: #333;
    }
    
    .hint {
        margin: 0 0 15px 0;
        font-size: 12px;
        color: #666;
    }
    
    .variables-table {
        margin-bottom: 15px;
    }
    
    .table-header {
        display: flex;
        border: 1px solid silver;
        border-bottom: none;
        background: #f5f5f5;
    }
    
    .table-row {
        display: flex;
        border: 1px solid silver;
        border-bottom: 0.5px solid silver;
    }
    
    .table-cell {
        display: flex;
        align-items: center;
        padding: 8px;
    }
    
    .key-cell {
        width: 40%;
        border-right: 1px solid silver;
    }
    
    .value-cell {
        width: 50%;
        border-right: 1px solid silver;
    }
    
    .action-cell {
        width: 10%;
        justify-content: center;
    }
    
    .table-header .table-cell span {
        font-weight: bold;
        font-size: 12px;
    }
    
    .add-variable-btn {
        margin-top: 10px;
    }
    
    :global(.bx--modal) {
        z-index: 9999;
    }
</style>

    import "carbon-components-svelte/css/white.css";
    import { ComboBox, TextInput, Button, Modal, Select, SelectItem } from "carbon-components-svelte";
    import AddFilled from "carbon-icons-svelte/lib/AddFilled.svelte";
    import TrashCan from "carbon-icons-svelte/lib/TrashCan.svelte";
    import Edit from "carbon-icons-svelte/lib/Edit.svelte";
    import { environmentStore, currentEnvironment, currentVariables } from "../stores/environment.js";

    let newEnvName = "";
    let renameEnvId = null;
    let renameEnvName = "";
    let showAddModal = false;
    let showRenameModal = false;
    let showDeleteConfirm = false;
    let deleteEnvId = null;

    $: envs = $environmentStore.environments;
    
    let selectedEnvId = $environmentStore.currentEnvironmentId;
    $: currentEnv = $environmentStore.environments?.find(env => env.id === $environmentStore.currentEnvironmentId) || null;
    
    $: {
        if (selectedEnvId && selectedEnvId !== $environmentStore.currentEnvironmentId) {
            environmentStore.selectEnvironment(selectedEnvId);
        }
    }
    
    $: {
        if ($environmentStore.currentEnvironmentId && $environmentStore.currentEnvironmentId !== selectedEnvId) {
            selectedEnvId = $environmentStore.currentEnvironmentId;
        }
    }

    function addEnvironment() {
        if (newEnvName.trim()) {
            environmentStore.addEnvironment(newEnvName.trim());
            newEnvName = "";
            showAddModal = false;
        }
    }

    function openRenameModal(env) {
        renameEnvId = env.id;
        renameEnvName = env.name;
        showRenameModal = true;
    }

    function renameEnvironment() {
        if (renameEnvName.trim() && renameEnvId) {
            environmentStore.updateEnvironment(renameEnvId, renameEnvName.trim());
            renameEnvId = null;
            renameEnvName = "";
            showRenameModal = false;
        }
    }

    function openDeleteConfirm(envId) {
        deleteEnvId = envId;
        showDeleteConfirm = true;
    }

    function deleteEnvironment() {
        if (deleteEnvId) {
            environmentStore.deleteEnvironment(deleteEnvId);
            deleteEnvId = null;
            showDeleteConfirm = false;
        }
    }

    function addVariable() {
        if (currentEnv) {
            environmentStore.addVariable(currentEnv.id);
        }
    }

    function updateVariable(variableId, key, value) {
        if (currentEnv) {
            environmentStore.updateVariable(currentEnv.id, variableId, key, value);
        }
    }

    function deleteVariable(variableId) {
        if (currentEnv) {
            environmentStore.deleteVariable(currentEnv.id, variableId);
        }
    }
</script>

<div class="environment-container">
    <div class="environment-header">
        <div class="environment-selector">
            <Select
                labelText="选择环境"
                bind:value={selectedEnvId}
                style="width: 200px;"
            >
                {#each envs as env}
                    <SelectItem value={env.id} text={env.name} />
                {/each}
            </Select>
        </div>
        <div class="environment-actions">
            <Button
                kind="primary"
                size="small"
                icon={AddFilled}
                on:click={() => showAddModal = true}
                tooltipAlignment="start"
                iconDescription="添加环境"
            >
                添加环境
            </Button>
            {#if currentEnv && envs.length > 1}
                <Button
                    kind="tertiary"
                    size="small"
                    icon={Edit}
                    on:click={() => openRenameModal(currentEnv)}
                    tooltipAlignment="start"
                    iconDescription="重命名环境"
                />
                <Button
                    kind="danger--tertiary"
                    size="small"
                    icon={TrashCan}
                    on:click={() => openDeleteConfirm(currentEnv.id)}
                    tooltipAlignment="start"
                    iconDescription="删除环境"
                />
            {/if}
        </div>
    </div>

    {#if currentEnv}
        <div class="variables-section">
            <h4>环境变量 ({currentEnv.name})</h4>
            <p class="hint">在请求中使用 {'{{variableName}}'} 来引用这些变量</p>
            
            <div class="variables-table">
                <div class="table-header">
                    <div class="table-cell key-cell"><span>变量名 (KEY)</span></div>
                    <div class="table-cell value-cell"><span>值 (VALUE)</span></div>
                    <div class="table-cell action-cell"><span>操作</span></div>
                </div>
                
                {#each currentEnv.variables as variable (variable.id)}
                    <div class="table-row">
                        <div class="table-cell key-cell">
                            <TextInput
                                placeholder="例如: baseUrl"
                                bind:value={variable.key}
                                size="sm"
                                light
                                style="border-bottom: 0;"
                            />
                        </div>
                        <div class="table-cell value-cell">
                            <TextInput
                                placeholder="例如: https://api.example.com"
                                bind:value={variable.value}
                                size="sm"
                                light
                                style="border-bottom: 0;"
                            />
                        </div>
                        <div class="table-cell action-cell">
                            <Button
                                kind="danger--tertiary"
                                size="small"
                                icon={TrashCan}
                                on:click={() => deleteVariable(variable.id)}
                                tooltipAlignment="start"
                                iconDescription="删除变量"
                            />
                        </div>
                    </div>
                {/each}
            </div>
            
            <div class="add-variable-btn">
                <Button
                    kind="tertiary"
                    size="small"
                    icon={AddFilled}
                    on:click={addVariable}
                    tooltipAlignment="start"
                    iconDescription="添加变量"
                >
                    添加变量
                </Button>
            </div>
        </div>
    {/if}
</div>

<Modal
    open={showAddModal}
    modalHeading="添加新环境"
    primaryButtonText="添加"
    secondaryButtonText="取消"
    on:submit={addEnvironment}
    on:secondary={() => showAddModal = false}
    on:close={() => showAddModal = false}
>
    <TextInput
        bind:value={newEnvName}
        labelText="环境名称"
        placeholder="例如: 开发环境, 测试环境, 生产环境"
    />
</Modal>

<Modal
    open={showRenameModal}
    modalHeading="重命名环境"
    primaryButtonText="确认"
    secondaryButtonText="取消"
    on:submit={renameEnvironment}
    on:secondary={() => showRenameModal = false}
    on:close={() => showRenameModal = false}
>
    <TextInput
        bind:value={renameEnvName}
        labelText="环境名称"
        placeholder="输入新的环境名称"
    />
</Modal>

<Modal
    open={showDeleteConfirm}
    modalHeading="确认删除"
    primaryButtonText="删除"
    secondaryButtonText="取消"
    danger
    on:submit={deleteEnvironment}
    on:secondary={() => showDeleteConfirm = false}
    on:close={() => showDeleteConfirm = false}
>
    <p>确定要删除此环境吗？该环境下的所有变量都将被删除。</p>
</Modal>

<style>
    .environment-container {
        padding: 10px 0;
    }
    
    .environment-header {
        display: flex;
        justify-content: space-between;
        align-items: flex-start;
        margin-bottom: 20px;
        flex-wrap: wrap;
        gap: 10px;
    }
    
    .environment-selector {
        flex: 0 0 auto;
    }
    
    .environment-actions {
        display: flex;
        gap: 8px;
        align-items: center;
    }
    
    .variables-section {
        border: 1px solid silver;
        padding: 15px;
        border-radius: 4px;
    }
    
    .variables-section h4 {
        margin: 0 0 10px 0;
        font-size: 14px;
        color: #333;
    }
    
    .hint {
        margin: 0 0 15px 0;
        font-size: 12px;
        color: #666;
    }
    
    .variables-table {
        margin-bottom: 15px;
    }
    
    .table-header {
        display: flex;
        border: 1px solid silver;
        border-bottom: none;
        background: #f5f5f5;
    }
    
    .table-row {
        display: flex;
        border: 1px solid silver;
        border-bottom: 0.5px solid silver;
    }
    
    .table-cell {
        display: flex;
        align-items: center;
        padding: 8px;
    }
    
    .key-cell {
        width: 40%;
        border-right: 1px solid silver;
    }
    
    .value-cell {
        width: 50%;
        border-right: 1px solid silver;
    }
    
    .action-cell {
        width: 10%;
        justify-content: center;
    }
    
    .table-header .table-cell span {
        font-weight: bold;
        font-size: 12px;
    }
    
    .add-variable-btn {
        margin-top: 10px;
    }
    
    :global(.bx--modal) {
        z-index: 9999;
    }
</style>
