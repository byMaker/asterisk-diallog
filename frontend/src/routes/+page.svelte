<script lang="ts">
	import Icon from '$lib/components/Icon.svelte';
	import { onMount, untrack } from 'svelte';
	import { slide, fade } from 'svelte/transition';
	import { browser } from '$app/environment';
	import { addToast } from '$lib/stores/toast.svelte.js';
	import Analytics from '$lib/components/Analytics.svelte';
	import Select from '$lib/components/Select.svelte';
	import DateTimePicker from '$lib/components/DateTimePicker.svelte';
	import AudioPlayer from '$lib/components/AudioPlayer.svelte';
	import InfoPopover from '$lib/components/InfoPopover.svelte';
	import CommentPopover from '$lib/components/CommentPopover.svelte';
	import Modal from '$lib/components/Modal.svelte';
	import { tooltip } from '$lib/actions/tooltip';
	import ClearableInput from '$lib/components/ClearableInput.svelte';
	import logo from '$lib/assets/logo.svg';
	import favicon from '$lib/assets/favicon.svg';
	import SettingsModal from '$lib/components/SettingsModal.svelte';
	import { t } from '$lib/stores/i18n.svelte';
	import CallFilters from '$lib/components/CallFilters.svelte';
	import CallsTable from '$lib/components/CallsTable.svelte';
	import PaginationFooter from '$lib/components/PaginationFooter.svelte';
	import AudioOverlay from '$lib/components/AudioOverlay.svelte';
	import Topbar from '$lib/components/Topbar.svelte';
	import { store } from '$lib/stores/calls.svelte';
	import { settings } from '$lib/stores/settings.svelte';
	import { api } from '$lib/api';
	import type { SearchPreset, CallRecord } from '$lib/types';

	let isPaginationDropdownOpen = $state(false);
	let paginationDropdownRef = $state<HTMLElement | null>(null);
	let isSettingsModalOpen = $state(false);

	let isPresetDropdownOpen = $state(false);
	let presetDropdownRef = $state<HTMLElement | null>(null);
	let isSearchHelpOpen = $state(false);
	let searchHelpRef = $state<HTMLElement | null>(null);
	let newPresetTemplate = $state<Partial<SearchPreset> | null>(null);
	let settingsStartTab = $state<'general' | 'presets'>('general');

	let isDatePresetDropdownOpen = $state(false);
	let datePresetDropdownRef = $state<HTMLElement | null>(null);

	function applyDatePreset(preset: string) {
		let start = new Date();
		let end = new Date();

		start.setHours(0, 0, 0, 0);
		end.setHours(23, 59, 59, 999);

		if (preset === 'today') {
		} else if (preset === 'yesterday') {
			start.setDate(start.getDate() - 1);
			end.setDate(end.getDate() - 1);
		} else if (preset === '7_days') {
			start.setDate(start.getDate() - 6);
		} else if (preset === '10_days') {
			start.setDate(start.getDate() - 9);
		} else if (preset === '30_days') {
			start.setDate(start.getDate() - 29);
		} else if (preset === 'this_week') {
			const day = start.getDay() || 7; 
			start.setDate(start.getDate() - (day - 1));
		} else if (preset === 'last_week') {
			const day = start.getDay() || 7;
			start.setDate(start.getDate() - (day - 1) - 7);
			end.setDate(end.getDate() - day);
		} else if (preset === 'this_month') {
			start.setDate(1);
		} else if (preset === 'last_month') {
			start.setDate(1);
			start.setMonth(start.getMonth() - 1);
			end.setDate(1);
			end.setDate(0);
		} else if (preset === 'this_year') {
			start.setMonth(0, 1);
		} else if (preset === 'last_year') {
			start.setMonth(0, 1);
			start.setFullYear(start.getFullYear() - 1);
			end.setMonth(0, 1);
			end.setDate(0);
		}

		const pad = (n: number) => n.toString().padStart(2, '0');
		const toStr = (d: Date) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;

		store.filterDateFrom = toStr(start);
		store.filterDateTo = toStr(end);
		isDatePresetDropdownOpen = false;
	}

	function openCreatePreset() {
		isPresetDropdownOpen = false;
		settingsStartTab = 'presets';
		newPresetTemplate = {
			src: store.filterSrc,
			dst: store.filterDst,
			srcDstOp: store.filterSrcDstOp,
			disposition: store.filterStatus,
			search: store.filterSearch
		};
		isSettingsModalOpen = true;
	}

	function openManagePresets() {
		isPresetDropdownOpen = false;
		newPresetTemplate = null;
		settingsStartTab = 'presets';
		isSettingsModalOpen = true;
	}
	
	let allowDelete = $state(false);
	let isDeleteModalOpen = $state(false);
	let callToDelete = $state<any>(null);
	let deleteFileCheckbox = $state(false);

	let topbarRef: ReturnType<typeof Topbar> | undefined = $state();

	function handleWindowClick(e: MouseEvent) {
		if (isPaginationDropdownOpen && paginationDropdownRef && !paginationDropdownRef.contains(e.target as Node)) {
			isPaginationDropdownOpen = false;
		}
		if (isPresetDropdownOpen && presetDropdownRef && !presetDropdownRef.contains(e.target as Node)) {
			isPresetDropdownOpen = false;
		}
		if (isDatePresetDropdownOpen && datePresetDropdownRef && !datePresetDropdownRef.contains(e.target as Node)) {
			isDatePresetDropdownOpen = false;
		}
		if (isSearchHelpOpen && searchHelpRef && !searchHelpRef.contains(e.target as Node)) {
			isSearchHelpOpen = false;
		}
		if (topbarRef && typeof topbarRef.handleWindowClick === 'function') {
			topbarRef.handleWindowClick(e);
		}
	}

	let refreshCounter = $state(0);
	
	function toggleTheme(event: MouseEvent) {
		const newTheme = document.documentElement.classList.contains('dark') ? 'light' : 'dark';
		
		const toggle = () => {
			if (newTheme === 'dark') {
				document.documentElement.classList.add('dark');
			} else {
				document.documentElement.classList.remove('dark');
			}
			settings.theme = newTheme;
		};

		// @ts-ignore
		if (!document.startViewTransition || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
			toggle();
			return;
		}

		document.documentElement.classList.add('theme-transitioning');
		// @ts-ignore
		const transition = document.startViewTransition(() => toggle());
		transition.finished.finally(() => {
			document.documentElement.classList.remove('theme-transitioning');
		});
	}



	onMount(async () => {
		await fetchConfig();
		await store.loadCalls();
	});

	async function fetchConfig() {
		try {
			const config = await api.getSystemConfig();
			allowDelete = config.allow_delete;
		} catch (err) {
			console.error('Failed to fetch config', err);
		}
	}

	async function deleteCall() {
		if (!callToDelete) return;
		try {
			const data = await api.deleteCall(callToDelete.id, deleteFileCheckbox);
			
			if (data.warning_code) {
				const translatedWarning = (t as any)(data.warning_code) || data.warning_code;
				addToast(`${t('recordDeleted')} (${translatedWarning})` as any, 'info' as any);
			} else {
				addToast(t('recordDeleted') as any, 'success' as any);
			}
			
			if (store.activeAudioCall?.id === callToDelete.id) {
				store.activeAudioCall = null;
				store.globalAudioPlaying = false;
			}
			
			store.loadCalls();
			isDeleteModalOpen = false;
		} catch (err: any) {
			addToast(err.message, 'error');
		}
	}

	function handleKeyPress(e: KeyboardEvent) {
		if (e.key === 'Enter') {
			store.currentPage = 1;
			store.loadCalls();
		}
	}

	async function saveComment(call: any) {
		try {
			await api.saveComment(call.id, call.comment);
			
			addToast((t as any)('commentSaved'), 'success' as any);
			
			const idx = store.calls.findIndex(c => c.id === call.id);
			if (idx !== -1) {
				store.calls[idx] = { ...store.calls[idx], comment: call.comment };
			}
		} catch (err: any) {
			addToast(err.message, 'error');
		}
	}

	import { parseDateTime, formatTime } from '$lib/utils/formatters';
	import { formatChannel } from '$lib/utils/channel';
	import { formatCallerId } from '$lib/utils/callerId';
	
	const formatDateTime = (ds: string) => parseDateTime(ds, settings.dateFormat, settings.convertTimezone);
</script>


<svelte:window onclick={handleWindowClick} />

	<div class="w-full space-y-4 lg:h-[calc(100vh-32px)] lg:flex lg:flex-col">
		<Topbar 
			bind:this={topbarRef}
			bind:activeTab={settings.activeTab} 
			bind:refreshCounter 
			{toggleTheme} 
			openSettings={() => { settingsStartTab = 'general'; newPresetTemplate = null; isSettingsModalOpen = true; }} 
		/>

		{#if store.error}
			<div class="p-3 bg-red-50 border border-red-200 text-red-800 rounded-lg shadow-sm text-sm flex gap-1.5 font-medium"><span class="font-bold">{t('errorLoadingData')}</span> {store.error}</div>
		{/if}

		<!-- Filters -->
		<CallFilters
			bind:filterDateFrom={store.filterDateFrom}
			bind:filterDateTo={store.filterDateTo}
			dateFormat={settings.dateFormat}
			bind:filterSrc={store.filterSrc}
			bind:filterDst={store.filterDst}
			bind:filterSrcDstOp={store.filterSrcDstOp}
			bind:filterStatus={store.filterStatus}
			bind:filterSearch={store.filterSearch}
			bind:currentPage={store.currentPage}
			bind:activePresetId={store.activePresetId}
			appliedFilters={store.appliedFilters}
			searchPresets={settings.searchPresets}
			loadCalls={store.loadCalls}
			applyPreset={store.applyPreset}
			{applyDatePreset}
			{openCreatePreset}
			{openManagePresets}
		/>

		{#if settings.activeTab === 'records'}
			<!-- Table View -->
			<div class="card lg:flex-1 lg:grid lg:grid-rows-[1fr_auto] lg:min-h-0" style="contain: content;">
				<CallsTable 
					calls={store.calls} 
					loading={store.loading} 
					sortBy={store.sortBy} 
					sortDir={store.sortDir} 
					showTechDetails={settings.showTechDetails} 
					{allowDelete} 
					activeAudioCall={store.activeAudioCall} 
					globalAudioPlaying={store.globalAudioPlaying}
					handleSort={store.handleSort} 
					{formatDateTime} 
					{formatCallerId} 
					{formatTime} 
					{formatChannel} 
					deleteCall={(call) => { callToDelete = call; deleteFileCheckbox = !!call.hidden_filename; isDeleteModalOpen = true; }} 
					playAudio={store.handlePlayAudio} 
					addComment={saveComment} 
				/>
			
				{#if settings.activeTab === 'records' && store.calls.length > 0}
					<div class="px-4 py-3 border-t border-slate-200 dark:border-[#27272a] flex flex-wrap items-center justify-center lg:justify-between gap-4 sm:gap-6 bg-white dark:bg-[#18181b]">
						
						<!-- Summary Left Side -->
						{#if store.callSummary && store.totalSummaryCalls > 0}
							<div class="flex items-center shrink-0 w-full lg:w-auto justify-center lg:justify-start border-b border-slate-100 dark:border-slate-800/50 lg:border-b-0 pb-4 lg:pb-0 mb-1 lg:mb-0">
								<div class="flex flex-wrap items-center justify-center lg:justify-start gap-4 sm:gap-5 py-0.5 w-full">
									<!-- Status Bar -->
									<div class="flex flex-col w-full lg:w-auto min-w-[280px] sm:min-w-[300px] max-w-[600px] border-b lg:border-b-0 lg:border-r border-slate-200 dark:border-slate-700/50 pb-3 lg:pb-0 lg:pr-6 gap-1.5">
										<div class="h-4 flex flex-wrap justify-center lg:justify-start items-center gap-3 sm:gap-5 text-[11px] font-medium text-slate-600 dark:text-slate-400 leading-none">
											<span class="flex items-center gap-1.5 cursor-default" use:tooltip={{ text: t('answered'), position: 'top' }}><span class="w-1.5 h-1.5 rounded-full bg-green-500 mb-[1px]"></span>{t('statAns')}: {store.callSummary.answered_count}</span>
											<span class="flex items-center gap-1.5 cursor-default" use:tooltip={{ text: t('autoAnswer'), position: 'top' }}><span class="w-1.5 h-1.5 rounded-full bg-blue-500 mb-[1px]"></span>{t('statAutoAns')}: {store.callSummary.auto_answer_count || 0}</span>
											<span class="flex items-center gap-1.5 cursor-default" use:tooltip={{ text: t('noAnswer'), position: 'top' }}><span class="w-1.5 h-1.5 rounded-full bg-slate-400 mb-[1px]"></span>{t('statNoA')}: {store.callSummary.no_answer_count}</span>
											<span class="flex items-center gap-1.5 cursor-default" use:tooltip={{ text: t('busy'), position: 'top' }}><span class="w-1.5 h-1.5 rounded-full bg-amber-500 mb-[1px]"></span>{t('statBsy')}: {store.callSummary.busy_count}</span>
											<span class="flex items-center gap-1.5 cursor-default" use:tooltip={{ text: t('failed'), position: 'top' }}><span class="w-1.5 h-1.5 rounded-full bg-red-500 mb-[1px]"></span>{t('statFld')}: {store.callSummary.failed_count}</span>
										</div>
										<div class="h-5 flex items-end pb-[3px] mt-0.5">
											<div class="flex h-2 w-full rounded-full overflow-hidden bg-slate-200 dark:bg-slate-700 gap-[1px]">
												{#if store.callSummary.answered_count > 0}
													<div use:tooltip={{ text: `${t('answered')}: ${store.callSummary.answered_count}`, position: 'top' }} class="h-full transition-all bg-green-500" style={`width: ${(store.callSummary.answered_count / store.totalSummaryCalls) * 100}%`}></div>
												{/if}
												{#if store.callSummary.auto_answer_count > 0}
													<div use:tooltip={{ text: `${t('autoAnswer')}: ${store.callSummary.auto_answer_count}`, position: 'top' }} class="h-full transition-all bg-blue-500" style={`width: ${(store.callSummary.auto_answer_count / store.totalSummaryCalls) * 100}%`}></div>
												{/if}
												{#if store.callSummary.no_answer_count > 0}
													<div use:tooltip={{ text: `${t('noAnswer')}: ${store.callSummary.no_answer_count}`, position: 'top' }} class="h-full transition-all bg-slate-400" style={`width: ${(store.callSummary.no_answer_count / store.totalSummaryCalls) * 100}%`}></div>
												{/if}
												{#if store.callSummary.busy_count > 0}
													<div use:tooltip={{ text: `${t('busy')}: ${store.callSummary.busy_count}`, position: 'top' }} class="h-full transition-all bg-amber-500" style={`width: ${(store.callSummary.busy_count / store.totalSummaryCalls) * 100}%`}></div>
												{/if}
												{#if store.callSummary.failed_count > 0}
													<div use:tooltip={{ text: `${t('failed')}: ${store.callSummary.failed_count}`, position: 'top' }} class="h-full transition-all bg-red-500" style={`width: ${(store.callSummary.failed_count / store.totalSummaryCalls) * 100}%`}></div>
												{/if}
											</div>
										</div>
									</div>

									<!-- Total Calls -->
									<div class="flex flex-col items-center lg:items-start">
										<div class="h-4 flex items-center">
											<span class="text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500 leading-none">{t('statTotal')}</span>
										</div>
										<div class="h-5 flex items-end mt-0.5">
											<span class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none">{store.totalSummaryCalls}</span>
										</div>
									</div>



									<!-- ASR -->
									<div class="flex flex-col items-center lg:items-start">
										<div class="h-4 flex items-center">
											<span class="text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500 leading-none">{t('statAsr')}</span>
										</div>
										<div class="h-5 flex items-end mt-0.5">
											<span class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none">{store.asrPercentage}%</span>
										</div>
									</div>

									<!-- Talk Time -->
									<div class="flex flex-col items-center lg:items-start">
										<div class="h-4 flex items-center">
											<span use:tooltip={{ text: t('avgTotalTime'), position: 'top' }} class="text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500 leading-none cursor-default">{t('avgTotalTime')}</span>
										</div>
										<div class="h-5 flex items-end mt-0.5 gap-1.5">
											<span class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none">{formatTime(store.acdSeconds)}</span>
											<span use:tooltip={{ text: t('totalTalkTimeTooltip'), position: 'top' }} class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none cursor-default">/ {formatTime(store.callSummary.total_talk_time)}</span>
										</div>
									</div>
								</div>
							</div>
						{/if}

						<!-- Pagination Right Side -->
						<div class="w-full lg:w-auto flex justify-center lg:justify-end">
							<PaginationFooter 
								bind:itemsPerPage={settings.itemsPerPage}
								bind:currentPage={store.currentPage}
								totalCalls={store.totalCalls}
								loadCalls={store.loadCalls}
							/>
						</div>
					</div>
				{/if}
			</div>
		{:else if settings.activeTab === 'analytics'}
			<!-- Analytics View -->
			<Analytics params={store.appliedParamsStr} refreshCounter={refreshCounter} />
		{/if}


	</div>

	<AudioOverlay 
		bind:activeAudioCall={store.activeAudioCall} 
		bind:globalAudioPlaying={store.globalAudioPlaying} 
		formattedDate={store.activeAudioCall ? formatDateTime(store.activeAudioCall.calldate).date : ''}
		formattedTime={store.activeAudioCall ? formatDateTime(store.activeAudioCall.calldate).time : ''}
	/>

	<SettingsModal 
		bind:isOpen={isSettingsModalOpen} 
		bind:dateFormat={settings.dateFormat} 
		bind:convertTimezone={settings.convertTimezone}
		bind:showTechDetails={settings.showTechDetails}
		onclose={() => isSettingsModalOpen = false} 
		onsave={() => {  store.currentPage = 1; store.loadPresets(); store.loadCalls(); }} 
		presetTemplate={newPresetTemplate}
		startTab={settingsStartTab}
	/>

	<Modal bind:isOpen={isDeleteModalOpen} title={t('confirmDeletion')}>
		{#if callToDelete}
			<div class="flex flex-col sm:flex-row items-center sm:items-start text-center sm:text-left gap-4 sm:gap-5 mb-6">
				<div class="w-12 h-12 rounded-full bg-red-100 dark:bg-red-900/30 flex items-center justify-center shrink-0 mx-auto sm:mx-0">
					<Icon name="icon_35" class="w-6 h-6 text-red-600 dark:text-red-400" />
				</div>
				<div class="flex-1 min-w-0 w-full">
					<p class="text-slate-600 dark:text-slate-300 font-medium mb-3 leading-relaxed">
						{t('deleteWarning')}
					</p>
					
					<div class="bg-slate-50 dark:bg-[#1f1f22] border border-slate-200 dark:border-[#27272a] rounded-lg p-3 text-sm flex flex-col gap-1.5 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)]">
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400">{t('date')}:</span>
							<span class="font-medium text-slate-800 dark:text-slate-200">{formatDateTime(callToDelete.calldate).date} {formatDateTime(callToDelete.calldate).time}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400">{t('source')}:</span>
							<span class="font-medium font-mono text-slate-800 dark:text-slate-200">{callToDelete.src}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400">{t('destination')}:</span>
							<span class="font-medium font-mono text-slate-800 dark:text-slate-200">{callToDelete.dst}</span>
						</div>
						{#if callToDelete.filename && callToDelete.filename !== 'none'}
							<div class="mt-1 pt-2 border-t border-slate-200 dark:border-[#374151]">
								<span class="block text-slate-500 dark:text-slate-400 text-xs mb-1">{t('associatedFile')}:</span>
								<span class="font-mono text-xs text-slate-600 dark:text-slate-300 break-all">{callToDelete.filename}</span>
							</div>
						{/if}
					</div>

					<label class={`flex items-center gap-3 mt-5 group ${(!callToDelete.filename || callToDelete.filename === 'none') && !callToDelete.hidden_filename ? 'cursor-not-allowed' : 'cursor-pointer'}`}>
						<input type="checkbox" bind:checked={deleteFileCheckbox} disabled={(!callToDelete.filename || callToDelete.filename === 'none') && !callToDelete.hidden_filename} class="w-5 h-5 rounded-lg border-slate-300 accent-red-600 text-red-600 focus:ring-red-500 dark:border-slate-600 dark:bg-slate-700 disabled:opacity-50 disabled:cursor-not-allowed pointer-events-none">
						<span class={`text-sm transition-colors ${(!callToDelete.filename || callToDelete.filename === 'none') && !callToDelete.hidden_filename ? 'text-slate-400 dark:text-slate-500' : 'text-slate-700 dark:text-slate-200 group-hover:text-slate-900 dark:group-hover:text-white'}`}>
							{t('deleteFileAlso')}
						</span>
					</label>
					{#if callToDelete.hidden_filename}
						<p class="text-xs text-amber-600 dark:text-amber-500 mt-2 ml-8 flex items-center gap-1.5">
							<Icon name="icon_71" class="w-3.5 h-3.5 shrink-0" />
							{(t('smallFileWarning') as string).replace('{size}', callToDelete.min_size_limit)}
						</p>
					{/if}
				</div>
			</div>
			
			<div class="flex justify-end gap-3 pt-4 border-t border-slate-200 dark:border-[#374151]">
				<button class="px-4 py-2 text-sm font-medium text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 rounded-lg transition-colors" onclick={() => { isDeleteModalOpen = false; callToDelete = null; }}>{t('cancel')}</button>
				<button class="px-4 py-2 text-sm font-medium text-white bg-red-600 hover:bg-red-700 rounded-lg transition-colors shadow-sm" onclick={deleteCall}>{t('delete')}</button>
			</div>
		{/if}
	</Modal>
