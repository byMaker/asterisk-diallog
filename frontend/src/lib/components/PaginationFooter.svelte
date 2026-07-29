<script lang="ts">
	import { t } from '$lib/stores/i18n.svelte';
	import { onMount, onDestroy } from 'svelte';

	let { itemsPerPage = $bindable(100), currentPage = $bindable(1), totalCalls = 0, loadCalls } = $props<{
		itemsPerPage: number;
		currentPage: number;
		totalCalls: number;
		loadCalls: () => void;
	}>();

	let isPaginationDropdownOpen = $state(false);
	let paginationDropdownRef = $state<HTMLElement | null>(null);

	function handleOutsideClick(event: MouseEvent) {
		if (paginationDropdownRef && !paginationDropdownRef.contains(event.target as Node)) {
			isPaginationDropdownOpen = false;
		}
	}

	onMount(() => {
		document.addEventListener('click', handleOutsideClick);
	});

	onDestroy(() => {
		if (typeof document !== 'undefined') {
			document.removeEventListener('click', handleOutsideClick);
		}
	});

	function prevPage() {
		if (currentPage > 1) {
			currentPage -= 1;
			loadCalls();
		}
	}

	function nextPage() {
		if (currentPage * itemsPerPage < totalCalls) {
			currentPage += 1;
			loadCalls();
		}
	}
</script>

<div class="flex items-center flex-wrap justify-center xl:justify-end gap-3 sm:gap-6 w-full">
	<div class="flex items-center gap-2 sm:gap-3 text-xs sm:text-sm text-slate-600 dark:text-slate-400 font-medium">
		<div class="relative" bind:this={paginationDropdownRef}>
			<button 
				class="bg-white dark:bg-[#09090b] border border-slate-200 dark:border-[#27272a] rounded-lg pl-3 pr-2 py-1 text-sm font-semibold text-slate-800 dark:text-slate-200 hover:border-slate-300 dark:hover:border-[#3f3f46] focus:outline-none focus:ring-2 focus:ring-slate-200 dark:focus:ring-[#27272a] transition-all flex items-center justify-between gap-2 min-w-[65px]"
				onclick={() => isPaginationDropdownOpen = !isPaginationDropdownOpen}
			>
				{itemsPerPage}
				<svg class={`w-4 h-4 text-slate-400 transition-transform ${isPaginationDropdownOpen ? 'rotate-180' : ''}`} xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>
			</button>
			{#if isPaginationDropdownOpen}
				<ul class="absolute right-0 bottom-full mb-1 w-full min-w-[70px] bg-white dark:bg-[#18181b] border border-slate-200 dark:border-[#27272a] rounded-lg shadow-[0_-4px_6px_-1px_rgba(0,0,0,0.1)] py-1 z-50 overflow-hidden">
					{#each [10, 50, 100, 250, 500] as size}
						<li>
							<button 
								class={`w-full text-left px-3 py-1.5 text-sm transition-colors ${itemsPerPage === size ? 'bg-teal-50 dark:bg-teal-500/10 text-teal-600 dark:text-teal-400 font-semibold' : 'text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-[#252f43]'}`}
								onclick={() => { 
									itemsPerPage = size; 
									isPaginationDropdownOpen = false;
									currentPage = 1; 
									localStorage.setItem('itemsPerPage', itemsPerPage.toString()); 
									loadCalls(); 
								}}
							>
								{size}
							</button>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	</div>
	
	<div class="text-sm text-slate-600 dark:text-slate-400 font-medium">
		{t('showing')} {(currentPage - 1) * itemsPerPage + 1}-{Math.min(currentPage * itemsPerPage, totalCalls)} {t('of')} {totalCalls}
	</div>
	
	<div class="flex gap-1.5">
		<button 
			type="button"
			class="btn-secondary w-8 h-8 !p-0 flex items-center justify-center disabled:opacity-30 disabled:cursor-not-allowed bg-white dark:bg-[#18181b] border-slate-200 dark:border-[#27272a] text-slate-500 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-100 hover:bg-slate-50" 
			disabled={currentPage === 1}
			onclick={prevPage}
			aria-label={t('prevPage')}>
			<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>
		</button>
		<button 
			type="button"
			class="btn-secondary w-8 h-8 !p-0 flex items-center justify-center disabled:opacity-30 disabled:cursor-not-allowed bg-white dark:bg-[#18181b] border-slate-200 dark:border-[#27272a] text-slate-500 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-100 hover:bg-slate-50" 
			disabled={currentPage * itemsPerPage >= totalCalls}
			onclick={nextPage}
			aria-label={t('nextPage')}>
			<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>
		</button>
	</div>
</div>
