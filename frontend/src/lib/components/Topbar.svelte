<script lang="ts">
	import { t } from '$lib/stores/i18n.svelte';
	import { store } from '$lib/stores/calls.svelte';
	import Tooltip from '$lib/components/Tooltip.svelte';
	import Modal from '$lib/components/Modal.svelte';
	import logo from '$lib/assets/logo.svg';
	import favicon from '$lib/assets/favicon.svg';
	import { fade } from 'svelte/transition';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';

	let {
		activeTab = $bindable(),
		refreshCounter = $bindable(),
		toggleTheme,
		openSettings
	} = $props<{
		activeTab: string;
		refreshCounter: number;
		toggleTheme: (e: MouseEvent) => void;
		openSettings: () => void;
	}>();

	let isExportDropdownOpen = $state(false);
	let exportDropdownRef: HTMLDivElement | undefined = $state();
	let innerWidth = $state(1024);
	let appVersion = $state('');

	onMount(async () => {
		try {
			const res = await api.getSystemVersion();
			if (res && res.version) {
				appVersion = res.version;
			}
		} catch (e) {
			console.error('Failed to get version', e);
		}
	});

	export function handleWindowClick(e: MouseEvent) {
		if (isExportDropdownOpen && exportDropdownRef && !exportDropdownRef.contains(e.target as Node)) {
			isExportDropdownOpen = false;
		}
	}
</script>

<svelte:window bind:innerWidth />

<header class="flex flex-col sm:flex-row items-center justify-between gap-3 sm:gap-4 relative px-2 sm:px-0 z-[100] w-full">
	<!-- Logo -->
	<button class="relative shrink-0 focus:outline-none focus-visible:ring-2 focus-visible:ring-teal-500 rounded-lg transition-transform active:scale-95 sm:mr-4" onclick={toggleTheme} aria-label={t('toggleTheme')} type="button">
		<img src={logo} alt="Asterisk DialLog" class="h-7 sm:h-8 w-auto cursor-pointer block" />
		{#if appVersion}
			<span class="absolute -bottom-1.5 left-0 text-[8px] sm:text-[9px] text-slate-400 dark:text-slate-500 font-medium tracking-wider leading-none">v{appVersion}</span>
		{/if}
	</button>
	
	<!-- Row 2 / Right side -->
	<div class="flex flex-row items-center justify-between sm:justify-between w-full sm:flex-1 gap-2 sm:gap-4">
		<!-- Tabs Navigation -->
		<div class="flex p-1 space-x-1 bg-slate-100 dark:bg-[#1a2234] rounded-xl shrink-0 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)] border border-slate-200/80 dark:border-[#374151]">
			<button class={`px-3 sm:px-4 py-1 sm:py-1.5 text-xs sm:text-sm font-medium rounded-lg transition-all ${activeTab === 'records' ? 'bg-white dark:bg-[#374151] text-teal-700 dark:text-teal-400 shadow-sm border border-slate-200/50 dark:border-[#475569]/50' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 hover:bg-slate-200/50 dark:hover:bg-[#252f43]'}`} onclick={() => activeTab = 'records'}>
				{t('records')}
			</button>
			<button class={`px-3 sm:px-4 py-1 sm:py-1.5 text-xs sm:text-sm font-medium rounded-lg transition-all ${activeTab === 'analytics' ? 'bg-white dark:bg-[#374151] text-teal-700 dark:text-teal-400 shadow-sm border border-slate-200/50 dark:border-[#475569]/50' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 hover:bg-slate-200/50 dark:hover:bg-[#252f43]'}`} onclick={() => activeTab = 'analytics'}>
				{t('analytics')}
			</button>
		</div>
		
		<!-- Actions -->
		<div class="flex space-x-1 items-center shrink-0">
		<div class="relative flex" bind:this={exportDropdownRef}>
			<Tooltip text={t('exportCsv')} position="bottom">
				<button 
					class="btn-ghost w-8 sm:w-9 h-8 sm:h-9 flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors p-0" 
					aria-label={t('exportCsv')}
					onclick={() => isExportDropdownOpen = !isExportDropdownOpen}
				>
					<svg xmlns="http://www.w3.org/2000/svg" class="w-4 h-4 sm:w-5 sm:h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" x2="12" y1="15" y2="3"/></svg>
				</button>
			</Tooltip>

			{#if isExportDropdownOpen}
				{#if innerWidth < 640}
					<Modal bind:isOpen={isExportDropdownOpen} title={t('exportData') || 'Export'} overflowVisible={false}>
						<div class="flex flex-col gap-2 p-0 -mx-3 -mb-3">
							{#if store.hasActiveFilters}
								<a 
									href={`/api/reports/csv?${store.appliedParamsStr}`} 
									target="_blank" 
									class="block px-4 py-3 text-center rounded-lg bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400 font-medium hover:bg-teal-100 dark:hover:bg-teal-900/40 transition-colors"
									onclick={() => isExportDropdownOpen = false}
								>
									{t('exportFilteredData')}
								</a>
							{/if}
							<a 
								href={`/api/reports/csv`} 
								target="_blank" 
								class="block px-4 py-3 text-center rounded-lg bg-slate-100 dark:bg-[#374151] text-slate-700 dark:text-slate-300 font-medium hover:bg-slate-200 dark:hover:bg-[#475569] transition-colors"
								onclick={() => isExportDropdownOpen = false}
							>
								{t('exportAllData')}
							</a>
						</div>
					</Modal>
				{:else}
					<div 
						transition:fade={{duration: 100}} 
						class="absolute top-full right-0 mt-1 w-48 bg-white dark:bg-[#1a2234] border border-slate-200 dark:border-[#374151] rounded-xl shadow-lg z-50 overflow-hidden"
					>
						<div class="py-1">
							{#if store.hasActiveFilters}
								<a 
									href={`/api/reports/csv?${store.appliedParamsStr}`} 
									target="_blank" 
									class="block px-4 py-2 text-sm text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
									onclick={() => isExportDropdownOpen = false}
								>
									{t('exportFilteredData')}
								</a>
							{/if}
							<a 
								href={`/api/reports/csv`} 
								target="_blank" 
								class={`block px-4 py-2 text-sm text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors ${store.hasActiveFilters ? 'border-t border-slate-100 dark:border-[#2a3441]' : ''}`}
								onclick={() => isExportDropdownOpen = false}
							>
								{t('exportAllData')}
							</a>
						</div>
					</div>
				{/if}
			{/if}
		</div>
		
		<Tooltip text={t('refreshData')} position="bottom">
			<button class="btn-ghost w-8 sm:w-9 h-8 sm:h-9 flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors p-0" onclick={() => {  store.currentPage = 1; store.loadCalls(); refreshCounter++; }} aria-label={t('refreshData')}>
				<svg xmlns="http://www.w3.org/2000/svg" class="w-4 h-4 sm:w-5 sm:h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/></svg>
			</button>
		</Tooltip>

		<Tooltip text={t('settings')} position="bottom" align="right">
			<button onclick={openSettings} class="btn-ghost w-8 sm:w-9 h-8 sm:h-9 flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors p-0" aria-label={t('settings')}>
				<svg xmlns="http://www.w3.org/2000/svg" class="w-4 h-4 sm:w-5 sm:h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"/><circle cx="12" cy="12" r="3"/></svg>
			</button>
		</Tooltip>
	</div>
	</div>
</header>
