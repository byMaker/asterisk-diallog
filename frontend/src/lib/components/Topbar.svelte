<script lang="ts">
	import Icon from '$lib/components/Icon.svelte';
	import { t } from '$lib/stores/i18n.svelte';
	import { store } from '$lib/stores/calls.svelte';
	import { settings } from '$lib/stores/settings.svelte';
import { tooltip } from '$lib/actions/tooltip';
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
		<div class="flex items-center gap-3">
			<!-- Tabs Navigation -->
			<div class="flex p-1 space-x-1 bg-slate-100 dark:bg-[#1a2234] rounded-xl shrink-0 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)] border border-slate-200/80 dark:border-[#374151]">
				<button class="px-3 sm:px-4 py-1 sm:py-1.5 text-xs sm:text-sm font-medium rounded-lg transition-all ${activeTab === 'records' ? 'bg-white dark:bg-[#374151] text-teal-700 dark:text-teal-400 shadow-sm border border-slate-200/50 dark:border-[#475569]/50' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 hover:bg-slate-200/50 dark:hover:bg-[#252f43]'}" onclick={() => activeTab = 'records'}>
					{t('records')}
				</button>
				<button class="px-3 sm:px-4 py-1 sm:py-1.5 text-xs sm:text-sm font-medium rounded-lg transition-all ${activeTab === 'analytics' ? 'bg-white dark:bg-[#374151] text-teal-700 dark:text-teal-400 shadow-sm border border-slate-200/50 dark:border-[#475569]/50' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 hover:bg-slate-200/50 dark:hover:bg-[#252f43]'}" onclick={() => activeTab = 'analytics'}>
					{t('analytics')}
				</button>
			</div>
			
			<!-- Aggregation Toggle -->
				<label use:tooltip={{ text: t('groupLinkedCallsDesc'), position: 'bottom' }} class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg text-xs font-medium border cursor-pointer transition-colors ${settings.groupCallsByLinkedId ? 'bg-indigo-50/80 dark:bg-indigo-500/10 text-indigo-600 dark:text-indigo-400 border-indigo-100 dark:border-indigo-500/20' : 'bg-transparent text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-300 border-slate-200 dark:border-[#374151] hover:bg-slate-50 dark:hover:bg-slate-800'}">
					<Icon name="icon_67" class="w-4 h-4 shrink-0" />
					<span class="hidden sm:inline">{t('aggregationActiveIndicator')}</span>
					<div class="flex items-center ml-1">
						<input 
							type="checkbox" 
							class="sr-only peer" 
							bind:checked={settings.groupCallsByLinkedId}
							onchange={() => {
								if (activeTab === 'records') {
									store.currentPage = 1;
									store.loadCalls();
								}
							}}
						>
						<div class="relative w-7 h-4 bg-slate-200/80 peer-focus:outline-none peer-focus:ring-2 peer-focus:ring-indigo-500/30 rounded-full peer dark:bg-slate-600/50 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-slate-300 after:border after:rounded-full after:h-3 after:w-3 after:transition-all dark:border-slate-600 peer-checked:bg-indigo-400/80"></div>
					</div>
				</label>
		</div>
		
		<!-- Actions -->
		<div class="flex space-x-1 items-center shrink-0">
		<div class="relative flex" bind:this={exportDropdownRef}>
				<button 
					use:tooltip={{ text: t('exportCsv'), position: 'bottom' }}
					class="btn-ghost w-8 sm:w-9 h-8 sm:h-9 flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors p-0" 
					aria-label={t('exportCsv')}
					onclick={() => isExportDropdownOpen = !isExportDropdownOpen}
				>
					<Icon name="icon_68" class="w-4 h-4 sm:w-5 sm:h-5" />
				</button>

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
								class="block px-4 py-2 text-sm text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors ${store.hasActiveFilters ? 'border-t border-slate-100 dark:border-[#2a3441]' : ''}"
								onclick={() => isExportDropdownOpen = false}
							>
								{t('exportAllData')}
							</a>
						</div>
					</div>
				{/if}
			{/if}
		</div>
		
		<button use:tooltip={{ text: t('refreshData'), position: 'bottom' }} class="btn-ghost w-8 sm:w-9 h-8 sm:h-9 flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors p-0" onclick={() => {  store.currentPage = 1; store.loadCalls(); refreshCounter++; }} aria-label={t('refreshData')}>
			<Icon name="icon_69" class="w-4 h-4 sm:w-5 sm:h-5" />
		</button>

		<button use:tooltip={{ text: t('settings'), position: 'bottom' }} onclick={openSettings} class="btn-ghost w-8 sm:w-9 h-8 sm:h-9 flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors p-0" aria-label={t('settings')}>
			<Icon name="icon_70" class="w-4 h-4 sm:w-5 sm:h-5" />
		</button>
	</div>
	</div>
</header>
