<script lang="ts">
	import Icon from '$lib/components/Icon.svelte';
	import { t } from '$lib/stores/i18n.svelte';
	import DateTimePicker from '$lib/components/DateTimePicker.svelte';
	import ClearableInput from '$lib/components/ClearableInput.svelte';
	import Select from '$lib/components/Select.svelte';
	import { tooltip } from '$lib/actions/tooltip';
	import Modal from '$lib/components/Modal.svelte';
	import { onMount, onDestroy } from 'svelte';
	import type { SearchPreset } from '$lib/components/SettingsModal.svelte';

	let {
		filterDateFrom = $bindable(''),
		filterDateTo = $bindable(''),
		dateFormat = 'YYYY-MM-DD',
		filterSrc = $bindable(''),
		filterDst = $bindable(''),
		filterSrcDstOp = $bindable('and'),
		filterStatus = $bindable(''),
		filterSearch = $bindable(''),
		currentPage = $bindable(1),
		searchPresets = [],
		activePresetId = $bindable(null),
		appliedFilters = {},
		loadCalls,
		applyPreset,
		applyDatePreset,
		openCreatePreset,
		openManagePresets
	} = $props<{
		filterDateFrom: string;
		filterDateTo: string;
		dateFormat: string;
		filterSrc: string;
		filterDst: string;
		filterSrcDstOp: 'and' | 'or';
		filterStatus: string;
		filterSearch: string;
		currentPage: number;
		searchPresets: SearchPreset[];
		activePresetId: string | null;
		appliedFilters?: Record<string, string>;
		loadCalls: () => void;
		applyPreset: (p: SearchPreset) => void;
		applyDatePreset: (preset: string) => void;
		openCreatePreset: () => void;
		openManagePresets: () => void;
	}>();

	let isDatePresetDropdownOpen = $state(false);
	let datePresetDropdownRef = $state<HTMLElement | null>(null);
	
	let isSearchHelpOpen = $state(false);
	let searchHelpRef: HTMLDivElement | undefined = $state();
	let innerWidth = $state(1024);

	let isPresetDropdownOpen = $state(false);
	let presetDropdownRef = $state<HTMLElement | null>(null);

	function handleOutsideClick(event: MouseEvent) {
		if (datePresetDropdownRef && !datePresetDropdownRef.contains(event.target as Node)) {
			isDatePresetDropdownOpen = false;
		}
		if (searchHelpRef && !searchHelpRef.contains(event.target as Node)) {
			isSearchHelpOpen = false;
		}
		if (presetDropdownRef && !presetDropdownRef.contains(event.target as Node)) {
			isPresetDropdownOpen = false;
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

	function clearFilters() {
		currentPage = 1;
		filterSrc = '';
		filterDst = '';
		filterSrcDstOp = 'and';
		filterStatus = '';
		filterDateFrom = '';
		filterDateTo = '';
		filterSearch = '';
		activePresetId = null;
		loadCalls();
	}

	function onSubmit(e: Event) {
		e.preventDefault();
		currentPage = 1;
		loadCalls();
	}
	function getHighlightClass(val: string, appliedVal: string | undefined) {
		if (appliedVal && val === appliedVal) {
			return ' !bg-teal-50 !border-teal-200 dark:!bg-teal-900/20 dark:!border-teal-700/50 !text-teal-900 dark:!text-teal-100';
		}
		return '';
	}

	let hasActiveFilters = $derived(
		filterSrc !== '' || 
		filterDst !== '' || 
		filterStatus !== '' || 
		filterDateFrom !== '' || 
		filterDateTo !== '' || 
		filterSearch !== '' || 
		activePresetId !== null
	);
</script>

<svelte:window bind:innerWidth />

<form class="flex flex-col gap-4 bg-white dark:bg-[#1a2234] sm:bg-transparent sm:dark:bg-transparent border-y sm:border-none border-slate-200 dark:border-[#374151] p-3 sm:p-0 shadow-sm sm:shadow-none z-30 relative" onsubmit={onSubmit}>
	<div class="grid grid-cols-2 md:grid-cols-4 2xl:grid-cols-7 gap-3 items-end overflow-visible">
		<div class="form-group col-span-2 flex items-center gap-1.5">
			<div class="relative flex-1 min-w-0">
				<DateTimePicker class="form-input w-full pl-3 pr-10 ${getHighlightClass(filterDateFrom, appliedFilters.dateFrom)}" bind:value={filterDateFrom} placeholder={t('fromDate')} {dateFormat} />
			</div>
			
			<div class="relative flex items-center justify-center shrink-0" bind:this={datePresetDropdownRef}>
					<button type="button" class="px-1.5 py-1 flex items-center justify-center rounded-md bg-slate-100 text-slate-500 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-400 dark:hover:bg-slate-700 transition-colors w-10 sm:w-11 shrink-0" onclick={() => isDatePresetDropdownOpen = !isDatePresetDropdownOpen} aria-label={t('datePresets')} use:tooltip={{ text: t('datePresets'), position: 'top' }}>
						<Icon name="icon_12" class="w-4 h-4" />
					</button>
				{#if isDatePresetDropdownOpen}
					{#if innerWidth < 640}
						<Modal bind:isOpen={isDatePresetDropdownOpen} title={t('datePresets')} overflowVisible={false}>
							<div class="flex flex-col py-1 p-0 -mx-3 -mb-3">
								<button type="button" class="w-full text-left px-4 py-3 hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200 rounded-lg" onclick={() => { applyDatePreset('today'); isDatePresetDropdownOpen = false; }}>{t('presetToday')}</button>
								<button type="button" class="w-full text-left px-4 py-3 hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200 rounded-lg" onclick={() => { applyDatePreset('yesterday'); isDatePresetDropdownOpen = false; }}>{t('presetYesterday')}</button>
								<button type="button" class="w-full text-left px-4 py-3 hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200 rounded-lg" onclick={() => { applyDatePreset('7_days'); isDatePresetDropdownOpen = false; }}>{t('preset7Days')}</button>
								<button type="button" class="w-full text-left px-4 py-3 hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200 rounded-lg" onclick={() => { applyDatePreset('10_days'); isDatePresetDropdownOpen = false; }}>{t('preset10Days')}</button>
								<button type="button" class="w-full text-left px-4 py-3 hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200 rounded-lg" onclick={() => { applyDatePreset('30_days'); isDatePresetDropdownOpen = false; }}>{t('preset30Days')}</button>
								<div class="my-1 border-t border-slate-100 dark:border-[#27272a]"></div>
								<button type="button" class="w-full text-left px-4 py-3 hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200 rounded-lg" onclick={() => { applyDatePreset('this_week'); isDatePresetDropdownOpen = false; }}>{t('presetThisWeek')}</button>
								<button type="button" class="w-full text-left px-4 py-3 hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200 rounded-lg" onclick={() => { applyDatePreset('last_week'); isDatePresetDropdownOpen = false; }}>{t('presetLastWeek')}</button>
								<button type="button" class="w-full text-left px-4 py-3 hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200 rounded-lg" onclick={() => { applyDatePreset('this_month'); isDatePresetDropdownOpen = false; }}>{t('presetThisMonth')}</button>
								<button type="button" class="w-full text-left px-4 py-3 hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200 rounded-lg" onclick={() => { applyDatePreset('last_month'); isDatePresetDropdownOpen = false; }}>{t('presetLastMonth')}</button>
								<button type="button" class="w-full text-left px-4 py-3 hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200 rounded-lg" onclick={() => { applyDatePreset('this_year'); isDatePresetDropdownOpen = false; }}>{t('presetThisYear')}</button>
								<button type="button" class="w-full text-left px-4 py-3 hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200 rounded-lg" onclick={() => { applyDatePreset('last_year'); isDatePresetDropdownOpen = false; }}>{t('presetLastYear')}</button>
								<div class="my-1 border-t border-slate-100 dark:border-[#27272a]"></div>
								<button type="button" class="w-full text-left px-4 py-3 hover:bg-red-50 dark:hover:bg-red-900/20 transition-colors text-red-600 dark:text-red-400 rounded-lg" onclick={() => { filterDateFrom = ''; filterDateTo = ''; isDatePresetDropdownOpen = false; }}>{t('clearDate')}</button>
							</div>
						</Modal>
					{:else}
						<div class="absolute top-full left-1/2 -translate-x-1/2 mt-1 w-44 bg-white dark:bg-[#18181b] border border-slate-200 dark:border-[#27272a] rounded-xl shadow-lg z-[110] overflow-hidden flex flex-col py-1">
							<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => { applyDatePreset('today'); isDatePresetDropdownOpen = false; }}>{t('presetToday')}</button>
							<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => { applyDatePreset('yesterday'); isDatePresetDropdownOpen = false; }}>{t('presetYesterday')}</button>
							<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => { applyDatePreset('7_days'); isDatePresetDropdownOpen = false; }}>{t('preset7Days')}</button>
							<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => { applyDatePreset('10_days'); isDatePresetDropdownOpen = false; }}>{t('preset10Days')}</button>
							<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => { applyDatePreset('30_days'); isDatePresetDropdownOpen = false; }}>{t('preset30Days')}</button>
							<div class="my-1 border-t border-slate-100 dark:border-[#27272a]"></div>
							<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => { applyDatePreset('this_week'); isDatePresetDropdownOpen = false; }}>{t('presetThisWeek')}</button>
							<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => { applyDatePreset('last_week'); isDatePresetDropdownOpen = false; }}>{t('presetLastWeek')}</button>
							<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => { applyDatePreset('this_month'); isDatePresetDropdownOpen = false; }}>{t('presetThisMonth')}</button>
							<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => { applyDatePreset('last_month'); isDatePresetDropdownOpen = false; }}>{t('presetLastMonth')}</button>
							<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => { applyDatePreset('this_year'); isDatePresetDropdownOpen = false; }}>{t('presetThisYear')}</button>
							<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => { applyDatePreset('last_year'); isDatePresetDropdownOpen = false; }}>{t('presetLastYear')}</button>
							<div class="my-1 border-t border-slate-100 dark:border-[#27272a]"></div>
							<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-red-900/20 transition-colors text-red-600 dark:text-red-400" onclick={() => { filterDateFrom = ''; filterDateTo = ''; isDatePresetDropdownOpen = false; }}>{t('clearDate')}</button>
						</div>
					{/if}
				{/if}
			</div>

			<div class="relative flex-1 min-w-0">
				<DateTimePicker class="form-input w-full pl-3 pr-10 ${getHighlightClass(filterDateTo, appliedFilters.dateTo)}" bind:value={filterDateTo} placeholder={t('toDate')} {dateFormat} />
			</div>
		</div>
		<div class="form-group col-span-2 flex items-center gap-1.5">
			<ClearableInput class="form-input flex-1 min-w-0 ${getHighlightClass(filterSrc, appliedFilters.src)}" bind:value={filterSrc} placeholder={t('source')} />
			
				<button type="button" class="px-2 py-1 text-[10px] sm:text-xs font-bold rounded-md bg-slate-100 text-slate-500 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-400 dark:hover:bg-slate-700 transition-colors w-10 sm:w-11 shrink-0 text-center" onclick={() => filterSrcDstOp = filterSrcDstOp === 'and' ? 'or' : 'and'} aria-label={t('toggleLogic')} use:tooltip={{ text: t('toggleLogic'), position: 'top' }}>
					{filterSrcDstOp === 'and' ? t('opAnd') : t('opOr')}
				</button>

			<ClearableInput class="form-input flex-1 min-w-0 ${getHighlightClass(filterDst, appliedFilters.dst)}" bind:value={filterDst} placeholder={t('destination')} />
		</div>
		<div class="form-group relative">
			<Select 
				title={t('colStatus')}
				bind:value={filterStatus} 
				options={[
					{ value: '', label: t('allStatuses'), iconName: 'icon_13', iconClass: 'text-slate-400 w-4 h-4' },
					{ value: 'ANSWERED', label: t('answered'), iconName: 'icon_14', iconClass: 'text-green-500 w-4 h-4' },
					{ value: 'AUTOANSWER', label: t('autoAnswer'), iconName: 'icon_73', iconClass: 'text-blue-500 w-4 h-4' },
					{ value: 'NO ANSWER', label: t('noAnswer'), iconName: 'icon_15', iconClass: 'text-slate-400 w-4 h-4' },
					{ value: 'BUSY', label: t('busy'), iconName: 'icon_16', iconClass: 'text-amber-500 w-4 h-4' },
					{ value: 'FAILED', label: t('failed'), iconName: 'icon_17', iconClass: 'text-red-500 w-4 h-4' }
				]} 
				class="w-full sm:w-[220px] ${getHighlightClass(filterStatus, appliedFilters.status)}"
				multiple={true}
			/>
		</div>
		<div class="form-group">
			<ClearableInput class="form-input ${getHighlightClass(filterSearch, appliedFilters.search)}" bind:value={filterSearch} placeholder={t('additionalDetails')} />
		</div>
		<div class="flex gap-2 justify-end w-full col-span-2 md:col-span-2 2xl:col-span-1 2xl:col-start-7">
			<!-- Search Help -->
			<div class="relative flex" bind:this={searchHelpRef}>
					<button type="button" class="btn-ghost w-8 h-8 !p-0 flex items-center justify-center shrink-0 hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-teal-600 dark:text-slate-400 dark:hover:text-teal-400 transition-colors" aria-label={t('searchHelp')} onclick={() => isSearchHelpOpen = !isSearchHelpOpen} use:tooltip={{ text: t('searchHelpTitle'), position: 'bottom' }}>
						<Icon name="icon_18" class="w-4 h-4" />
					</button>
				{#if isSearchHelpOpen}
					{#if innerWidth < 640}
						<Modal bind:isOpen={isSearchHelpOpen} title={t('searchHelpTitle')} overflowVisible={false}>
							<div class="p-0 -mx-3 -mb-3 space-y-3">
								<div class="px-4 pt-2">
									<p class="text-[13px] text-slate-500 dark:text-slate-400 leading-relaxed mb-3">{t('searchHelpAppliesTo')}</p>
									<div class="space-y-2">
										<p class="font-mono text-xs text-slate-700 dark:text-slate-300">{t('searchHelpExact')}</p>
										<p class="font-mono text-xs text-slate-700 dark:text-slate-300">{t('searchHelpAny')}</p>
										<p class="font-mono text-xs text-slate-700 dark:text-slate-300">{t('searchHelpStarts')}</p>
										<p class="font-mono text-xs text-slate-700 dark:text-slate-300">{t('searchHelpEnds')}</p>
										<p class="font-mono text-xs text-slate-700 dark:text-slate-300">{t('searchHelpOne')}</p>
										<p class="font-mono text-xs text-slate-700 dark:text-slate-300">{t('searchHelpTwo')}</p>
									</div>
								</div>
								
								<div class="pt-3 pb-3 px-4 border-t border-slate-100 dark:border-[#27272a]">
									<h4 class="font-semibold text-slate-800 dark:text-slate-100 mb-2">{t('searchHelpLogicTitle')}</h4>
									<div class="space-y-2">
										<p class="text-[13px] text-slate-600 dark:text-slate-300 leading-relaxed">{t('searchHelpLogicAnd')}</p>
										<p class="text-[13px] text-slate-600 dark:text-slate-300 leading-relaxed">{t('searchHelpLogicOr')}</p>
									</div>
								</div>
								<div class="pt-3 pb-3 px-4 border-t border-slate-100 dark:border-[#27272a]">
									<h4 class="font-semibold text-slate-800 dark:text-slate-100 mb-2">{t('searchHelpNegationTitle')}</h4>
									<div class="space-y-2">
										<p class="text-[13px] text-slate-600 dark:text-slate-300 leading-relaxed">{t('searchHelpNegation')}</p>
									</div>
								</div>
							</div>
						</Modal>
					{:else}
						<div class="absolute left-0 sm:left-auto right-auto sm:right-0 top-full mt-1 w-72 sm:w-80 bg-white dark:bg-[#18181b] border border-slate-200 dark:border-[#27272a] rounded-xl shadow-lg z-50 overflow-hidden flex flex-col text-sm text-slate-600 dark:text-slate-300">
							<div class="px-4 py-3 bg-slate-50 dark:bg-[#1f1f22] border-b border-slate-100 dark:border-[#27272a] flex items-center justify-between">
								<span class="text-xs font-semibold text-slate-500 uppercase tracking-wide">{t('searchHelpTitle')}</span>
							</div>
							<div class="p-4 space-y-3">
								<div>
									<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-relaxed mb-2">{t('searchHelpAppliesTo')}</p>
									<div class="space-y-1.5">
										<p class="font-mono text-[11px] text-slate-700 dark:text-slate-300">{t('searchHelpExact')}</p>
										<p class="font-mono text-[11px] text-slate-700 dark:text-slate-300">{t('searchHelpAny')}</p>
										<p class="font-mono text-[11px] text-slate-700 dark:text-slate-300">{t('searchHelpStarts')}</p>
										<p class="font-mono text-[11px] text-slate-700 dark:text-slate-300">{t('searchHelpEnds')}</p>
										<p class="font-mono text-[11px] text-slate-700 dark:text-slate-300">{t('searchHelpOne')}</p>
										<p class="font-mono text-[11px] text-slate-700 dark:text-slate-300">{t('searchHelpTwo')}</p>
									</div>
								</div>
								
								<div class="pt-2 border-t border-slate-100 dark:border-[#27272a]">
									<h4 class="font-semibold text-slate-800 dark:text-slate-100 mb-1.5">{t('searchHelpLogicTitle')}</h4>
									<div class="space-y-1.5">
										<p class="text-[11px] leading-relaxed">{t('searchHelpLogicAnd')}</p>
										<p class="text-[11px] leading-relaxed">{t('searchHelpLogicOr')}</p>
									</div>
								</div>
								<div class="pt-2 border-t border-slate-100 dark:border-[#27272a]">
									<h4 class="font-semibold text-slate-800 dark:text-slate-100 mb-1.5">{t('searchHelpNegationTitle')}</h4>
									<div class="space-y-1.5">
										<p class="text-[11px] font-mono leading-relaxed">{t('searchHelpNegation')}</p>
									</div>
								</div>
							</div>
						</div>
					{/if}
				{/if}
			</div>

			<!-- Presets Dropdown -->
			<div class="relative flex" bind:this={presetDropdownRef}>
					<button type="button" class="btn-ghost w-8 h-8 !p-0 flex items-center justify-center shrink-0 rounded-lg transition-colors ${activePresetId ? 'bg-teal-50 dark:bg-teal-900/30 text-teal-600 dark:text-teal-400 hover:bg-teal-100 dark:hover:bg-teal-900/50' : 'hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-500 hover:text-teal-600 dark:text-slate-400 dark:hover:text-teal-400'}" aria-label={t('presets')} onclick={() => isPresetDropdownOpen = !isPresetDropdownOpen} use:tooltip={{ text: t('savedPresets'), position: 'bottom' }}>
						<Icon name="icon_19" class="w-4 h-4" />
					</button>
				{#if isPresetDropdownOpen}
					{#if innerWidth < 640}
						<Modal bind:isOpen={isPresetDropdownOpen} title={t('savedPresets')} overflowVisible={false}>
							<div class="flex flex-col p-0 -mx-3 -mb-3 h-[60vh] max-h-[400px]">
								<div class="overflow-y-auto flex-1 p-2 space-y-1.5">
									{#if searchPresets.length === 0}
										<div class="px-3 py-6 text-base text-center text-slate-500 italic">{t('noPresetsSaved')}</div>
									{:else}
										{#each searchPresets as preset (preset.id)}
											<button type="button" class="w-full text-left px-4 py-3 text-base rounded-xl hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors group flex items-center gap-3" onclick={() => { applyPreset(preset); isPresetDropdownOpen = false; }}>
												<div class="w-5 h-5 shrink-0 flex items-center justify-center">
													{#if activePresetId === preset.id}
														<Icon name="icon_20" class="w-5 h-5 text-teal-500" />
													{/if}
												</div>
												<span class="font-medium truncate ${activePresetId === preset.id ? 'text-teal-600 dark:text-teal-400' : 'text-slate-700 dark:text-slate-200'}">{preset.name}</span>
											</button>
										{/each}
									{/if}
								</div>
								<div class="border-t border-slate-100 dark:border-[#27272a] p-2 bg-slate-50 dark:bg-slate-900/50 rounded-b-2xl">
									<div class="flex flex-col gap-2">
										{#if searchPresets.length >= 10}
											<div class="px-4 py-2 text-sm text-center text-slate-500">
																		{t('presetsLimitReached')}
											</div>
										{:else}
											<button type="button" class="w-full text-center justify-center px-4 py-3 text-base rounded-xl text-teal-600 dark:text-teal-400 bg-teal-50 dark:bg-teal-500/10 hover:bg-teal-100 dark:hover:bg-teal-500/20 font-semibold transition-colors flex items-center gap-2" onclick={() => { openCreatePreset(); isPresetDropdownOpen = false; }}>
												<Icon name="icon_21" class="w-5 h-5" />
												{t('createPreset')}
											</button>
										{/if}
										<button type="button" class="w-full text-center justify-center px-4 py-3 text-base rounded-xl text-slate-600 dark:text-slate-400 bg-white dark:bg-transparent border border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800 font-semibold transition-colors flex items-center gap-2" onclick={() => { openManagePresets(); isPresetDropdownOpen = false; }}>
											<Icon name="icon_22" class="w-5 h-5" />
											{t('managePresets')}
										</button>
									</div>
								</div>
							</div>
						</Modal>
					{:else}
						<div class="absolute left-0 sm:left-auto right-auto sm:right-0 top-full mt-1 w-64 bg-white dark:bg-[#18181b] border border-slate-200 dark:border-[#27272a] rounded-xl shadow-lg z-50 overflow-hidden flex flex-col max-h-[400px]">
							<div class="px-4 py-3 bg-slate-50 dark:bg-[#1f1f22] border-b border-slate-100 dark:border-[#27272a] flex items-center justify-between">
								<span class="text-xs font-semibold text-slate-500 uppercase tracking-wide">{t('savedPresets')}</span>
									<button type="button" class="p-1 -mr-1 text-slate-400 hover:text-teal-600 dark:hover:text-teal-400 transition-colors rounded-lg hover:bg-slate-200/50 dark:hover:bg-[#27272a]" onclick={() => { openManagePresets(); isPresetDropdownOpen = false; }} aria-label={t('managePresets')} use:tooltip={{ text: t('managePresets'), position: 'top' }}>
										<Icon name="icon_22" class="w-4 h-4" />
									</button>
							</div>
							<div class="overflow-y-auto flex-1 p-1 space-y-1">
								{#if searchPresets.length === 0}
									<div class="px-3 py-4 text-sm text-center text-slate-500 italic">{t('noPresetsSaved')}</div>
								{:else}
									{#each searchPresets as preset (preset.id)}
										<button type="button" class="w-full text-left px-3 py-2 text-sm rounded-lg hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors group flex items-center gap-2" onclick={() => { applyPreset(preset); isPresetDropdownOpen = false; }}>
											<div class="w-3.5 h-3.5 shrink-0 flex items-center justify-center">
												{#if activePresetId === preset.id}
													<Icon name="icon_20" class="w-3.5 h-3.5 text-teal-500" />
												{/if}
											</div>
											<span class="font-medium truncate ${activePresetId === preset.id ? 'text-teal-600 dark:text-teal-400' : 'text-slate-700 dark:text-slate-200'}">{preset.name}</span>
										</button>
									{/each}
								{/if}
							</div>
							<div class="border-t border-slate-100 dark:border-[#27272a] p-1">
								{#if searchPresets.length >= 10}
									<div class="px-3 py-2 text-xs text-center text-slate-500">
																{t('presetsLimitReached')}
									</div>
								{:else}
									<button type="button" class="w-full text-left px-3 py-2 text-sm rounded-lg text-teal-600 dark:text-teal-400 hover:bg-teal-50 dark:hover:bg-teal-500/10 font-medium transition-colors flex items-center gap-2" onclick={() => { openCreatePreset(); isPresetDropdownOpen = false; }}>
										<Icon name="icon_21" class="w-4 h-4" />
										{t('createPreset')}
									</button>
								{/if}
							</div>
						</div>
					{/if}
				{/if}
			</div>

				<button type="button" class="btn-ghost w-8 h-8 !p-0 flex items-center justify-center shrink-0 rounded-lg transition-colors ${hasActiveFilters ? 'bg-red-50 dark:bg-red-900/20 text-red-500 hover:text-red-600 dark:text-red-400 dark:hover:text-red-300 hover:bg-red-100 dark:hover:bg-red-900/40' : 'hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100'}" aria-label={t('clearFilters')} onclick={clearFilters} use:tooltip={{ text: t('reset'), position: 'bottom' }}>
					<Icon name="icon_23" class="w-4 h-4" />
				</button>
			<button type="submit" class="btn-primary flex-1 max-w-none md:max-w-[120px]">
				<Icon name="icon_24" class="w-4 h-4" />
				{t('search')}
			</button>
		</div>
	</div>
</form>
