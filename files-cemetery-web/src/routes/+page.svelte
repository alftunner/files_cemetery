<script lang="ts">
    import { onMount } from "svelte";
    let healthStatus = '',
        error = '',
        total = 0,
        itemsCount = 0,
        filesError = '',
        selectedFile: File | null = null,
        selectedFileName = 'Файл не выбран',
        uploading = false,
        uploadError = '',
        uploadedId = '';

    onMount(async () => {
        try {
            const result = await fetch('/health');
            if (!result.ok) {
                throw new Error(`HTTP ${result.status}`);
            }
            const data = await result.json();
            healthStatus = data.status;
        } catch (e) {
            error = e instanceof Error ? e.message : String(e)
            return;
        }

        try {
            const result2 = await fetch('/api/files?page=1&pageSize=50');
            if (!result2.ok) {
                throw new Error(`HTTP ${result2.status}`);
            }
            const data2 = await result2.json();
            total = data2.total;
            itemsCount = data2.items.length;
        } catch (e) {
            filesError = e instanceof Error ? e.message : String(e)
        }
    });
    
    async function onUpload() {
        if (!selectedFile) return;
        try {
            const fd = new FormData();
            fd.append('file', selectedFile)

            const result = await fetch('/api/files', {
                method: 'POST',
                body: fd
            });

            if (result.status === 413) {
                const e = await result.json().catch(() => null);
                throw new Error(e?.error?.message ?? 'Файл слишком большой');
            }

            if (!result.ok) {
                const e = await result.json().catch(() => null);
                throw new Error(e?.error?.message ?? `HTTP ${result.status}`);
            }

            const created = await result.json();
            uploadedId = created.id;

            selectedFile = null;
            selectedFileName = 'Файл не выбран';

            const result2 = await fetch('/api/files?page=1&pageSize=50');
            if (result2.ok) {
                const data2 = await result2.json();
                total = data2.total;
                itemsCount = data2.items.length;
            }
        } catch (e) {
            uploadError = e instanceof Error ? e.message : String(e);
        } finally {
            uploading = false;
        }
    } 
</script>

<div class="min-h-screen bg-zinc-950 text-zinc-100 flex">
    <div class="mx-auto max-w-3xl p-6 text-center">
        <div class="rounded-2xl bg-zinc-900/60 shadow-lg ring-1 ring-white/10 p-6">
            <h1 class="text-2xl font-semibold tracking-tight">File Cemetery</h1>
            {#if error}
                <p style="color: red;" class="text-sm text-zinc-400">Error: {error}</p>
            {:else if filesError}
                <p class="text-sm text-zinc-400">Backend /api/files: Error: {filesError}</p>
            {:else if healthStatus}
                <p class="text-sm {healthStatus === 'ok' ? 'text-emerald-400' : 'text-red-400'}">Backend health: {healthStatus}</p>
                <p class="text-sm text-zinc-400">Files: {itemsCount} (total: {total})</p>
            {:else}
                <p class="text-sm text-zinc-400">Checking backend…</p>
            {/if}
            <div class="mt-6 flex flex-col items-center gap-3">
                <input
                        type="file"
                        id="file"
                        class="sr-only"
                        on:change={(e)=>{
                            const input = e.currentTarget as HTMLInputElement;
                            selectedFile = input.files?.[0] ?? null;
                            selectedFileName = selectedFile ? selectedFile.name : 'Файл не выбран'
                        }}
                />
                <label for="file" class="cursor-pointer rounded-xl bg-zinc-800 hover:bg-zinc-700 px-4 py-2 text-sm font-medium ring-1 ring-white/10">Выбрать файл</label>
                <p class="text-sm text-zinc-400">
                    {selectedFileName}
                </p>
                <button
                        class="rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-sm font-medium disabled:opacity-50 disabled:cursor-not-allowed"
                        disabled={!selectedFile || uploading}
                        on:click={onUpload}
                >
                    {uploading ? 'Загрузка…' : 'Загрузить'}
                </button>
                {#if uploadError}
                    <p class="mt-3 text-sm text-red-400">Upload error: {uploadError}</p>
                {/if}

                {#if uploadedId}
                    <p class="mt-3 text-sm text-emerald-400">Uploaded: {uploadedId}</p>
                {/if}
            </div>
        </div>
    </div>
</div>