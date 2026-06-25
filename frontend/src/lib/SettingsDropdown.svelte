<script lang="ts">
	let { dateFormat = $bindable() } = $props<{
		dateFormat: string;
	}>();

	let showSettings = $state(false);

	function closeDropdown(e: MouseEvent) {
		const target = e.target as HTMLElement;
		if (!target.closest('.settings-dropdown-container')) {
			showSettings = false;
		}
	}
</script>

<svelte:window onclick={closeDropdown} />

<div class="relative settings-dropdown-container">
	<button class="p-1.5 text-slate-500 hover:text-slate-800 rounded transition-colors" onclick={() => showSettings = !showSettings}>
		<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-settings"><path d="M12.22 2h-.44a2 2 0 0 0-2 1.69l-.14 1a2 2 0 0 1-1.32 1.32l-1 .14a2 2 0 0 0-1.69 2v.44a2 2 0 0 0 1.69 2l1 .14a2 2 0 0 1 1.32 1.32l.14 1a2 2 0 0 0 2 1.69h.44a2 2 0 0 0 2-1.69l.14-1a2 2 0 0 1 1.32-1.32l1-.14a2 2 0 0 0 1.69-2v-.44a2 2 0 0 0-1.69-2l-1-.14a2 2 0 0 1-1.32-1.32l-.14-1A2 2 0 0 0 12.22 2z"/><circle cx="12" cy="12" r="3"/></svg>
	</button>

	{#if showSettings}
		<div class="absolute right-0 top-full mt-2 w-64 bg-white border border-slate-200 rounded-lg shadow-lg p-4 z-50">
			<h3 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-2">Настройки</h3>
			<div class="space-y-3">
				<div>
					<label class="block text-[10px] font-semibold text-slate-500 uppercase tracking-wide mb-1">Формат дат</label>
					<select class="w-full border-slate-300 rounded text-xs focus:ring-indigo-500 focus:border-indigo-500 py-1.5 px-2" bind:value={dateFormat}>
						<option value="DD.MM.YYYY">ДД.ММ.ГГГГ (31.12.2025)</option>
						<option value="YYYY-MM-DD">ГГГГ-ММ-ДД (2025-12-31)</option>
					</select>
				</div>
			</div>
		</div>
	{/if}
</div>
