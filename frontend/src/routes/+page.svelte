<script lang="ts">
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
	import Tooltip from '$lib/components/Tooltip.svelte';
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
	import type { SearchPreset } from '$lib/types';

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
	
	function toggleTheme() {
		if (document.documentElement.classList.contains('dark')) {
			document.documentElement.classList.remove('dark');
			localStorage.setItem('theme', 'light');
		} else {
			document.documentElement.classList.add('dark');
			localStorage.setItem('theme', 'dark');
		}
	}

	let activeTab = $state(browser ? (localStorage.getItem('activeTab') || 'records') : 'records');
	let dateFormat = $state(browser ? (localStorage.getItem('dateFormat') || 'DD.MM.YYYY') : 'DD.MM.YYYY');
	let convertTimezone = $state(browser ? (localStorage.getItem('convertTimezone') !== 'false') : true);
	let showTechDetails = $state(browser ? (localStorage.getItem('showTechDetails') === 'true') : false);

	$effect(() => {
		if (browser) {
			localStorage.setItem('activeTab', activeTab);
			localStorage.setItem('dateFormat', dateFormat);
			localStorage.setItem('convertTimezone', convertTimezone ? 'true' : 'false');
			localStorage.setItem('showTechDetails', showTechDetails ? 'true' : 'false');
		}
	});

	onMount(async () => {
		await fetchConfig();
		await store.loadCalls();
	});

	async function fetchConfig() {
		try {
			const res = await fetch('/api/config');
			if (res.ok) {
				const config = await res.json();
				allowDelete = config.allow_delete;
			}
		} catch (err) {
			console.error('Failed to fetch config', err);
		}
	}

	async function deleteCall() {
		if (!callToDelete) return;
		try {
			const res = await fetch(`/api/calls/${callToDelete.id}?delete_file=${deleteFileCheckbox}`, { method: 'DELETE' });
			if (!res.ok) {
				const errData = await res.json();
				throw new Error(errData.error || 'Failed to delete call');
			}
			
			const data = await res.json();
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
			const res = await fetch(`/api/calls/${call.id}/comment`, {
				method: 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ comment: call.comment })
			});
			if (!res.ok) throw new Error('Failed to save comment');
			
			addToast((t as any)('commentSaved'), 'success' as any);
			
			const idx = store.calls.findIndex(c => c.id === call.id);
			if (idx !== -1) {
				store.calls[idx] = { ...store.calls[idx], comment: call.comment };
			}
		} catch (err: any) {
			addToast(err.message, 'error');
		}
	}

	function parseDateTime(dateString: string) {
		let ds = dateString;
		if (!ds) return { date: '', time: '' };
		if (!convertTimezone) {
			const plusIdx = ds.indexOf('+');
			const zIdx = ds.indexOf('Z');
			if (plusIdx !== -1) {
				ds = ds.substring(0, plusIdx);
			} else if (zIdx !== -1) {
				ds = ds.substring(0, zIdx);
			}
		}
		
		const d = new Date(ds);
		if (isNaN(d.getTime())) return { date: '', time: '' };

		const day = d.getDate().toString().padStart(2, '0');
		const month = (d.getMonth() + 1).toString().padStart(2, '0');
		const year = d.getFullYear();
		const yy = year.toString().slice(2);
		
		const hours = d.getHours().toString().padStart(2, '0');
		const minutes = d.getMinutes().toString().padStart(2, '0');
		const seconds = d.getSeconds().toString().padStart(2, '0');
		
		let datePart = '';
		if (dateFormat === 'DD.MM.YYYY') {
			datePart = `${day}.${month}.${year}`;
		} else if (dateFormat === 'DD.MM.YY') {
			datePart = `${day}.${month}.${yy}`;
		} else if (dateFormat === 'MM/DD/YYYY') {
			datePart = `${month}/${day}/${year}`;
		} else {
			datePart = `${year}-${month}-${day}`;
		}
		
		return { date: datePart, time: `${hours}:${minutes}:${seconds}` };
	}
	
	function formatDateTime(ds: string) {
		return parseDateTime(ds);
	}

	function formatTime(seconds: number) {
		if (seconds == null || isNaN(seconds)) return '-';
		if (seconds === 0) return `0${t('timeSec')}`;
		const h = Math.floor(seconds / 3600);
		const m = Math.floor((seconds % 3600) / 60);
		const s = seconds % 60;
		
		let res = [];
		if (h > 0) res.push(`${h}${t('timeHour')}`);
		if (m > 0 || h > 0) res.push(`${m}${t('timeMin')}`);
		res.push(`${s}${t('timeSec')}`);
		return res.join(' ');
	}

	function formatChannel(channel: string) {
		if (!channel) return '-';
		const parts = channel.split('-');
		return parts[0];
	}

	function formatCallerId(clid: string, src: string) {
		if (!clid) return '';
		let match = clid.match(/^"(.*?)"/);
		if (match && match[1] && match[1] !== src) {
			return match[1];
		}
		return '';
	}
</script>


<svelte:window onclick={handleWindowClick} />

	<div class="w-full space-y-4 lg:h-[calc(100vh-32px)] lg:flex lg:flex-col">
		<Topbar 
			bind:this={topbarRef}
			bind:activeTab 
			bind:refreshCounter 
			{toggleTheme} 
			openSettings={() => { settingsStartTab = 'general'; newPresetTemplate = null; isSettingsModalOpen = true; }} 
		/>

		{#if store.error}
			<div class="p-3 bg-red-50 border border-red-200 text-red-800 rounded-lg shadow-sm text-sm">error={store.error}</div>
		{/if}

		<!-- Filters -->
		<CallFilters
			bind:filterDateFrom={store.filterDateFrom}
			bind:filterDateTo={store.filterDateTo}
			{dateFormat}
			bind:filterSrc={store.filterSrc}
			bind:filterDst={store.filterDst}
			bind:filterSrcDstOp={store.filterSrcDstOp}
			bind:filterStatus={store.filterStatus}
			bind:filterSearch={store.filterSearch}
			bind:currentPage={store.currentPage}
			bind:activePresetId={store.activePresetId}
			appliedFilters={store.appliedFilters}
			searchPresets={store.searchPresets}
			loadCalls={store.loadCalls}
			applyPreset={store.applyPreset}
			{applyDatePreset}
			{openCreatePreset}
			{openManagePresets}
		/>

		{#if activeTab === 'records'}
			<!-- Table View -->
			<div class="card lg:flex-1 lg:grid lg:grid-rows-[1fr_auto] lg:min-h-0" style="contain: content;">
				<CallsTable 
					calls={store.calls} 
					loading={store.loading} 
					sortBy={store.sortBy} 
					sortDir={store.sortDir} 
					{showTechDetails} 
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
			
				{#if activeTab === 'records' && store.calls.length > 0}
					<div class="px-4 py-3 border-t border-slate-200 dark:border-[#27272a] flex flex-wrap items-center justify-center xl:justify-between gap-4 sm:gap-6 bg-white dark:bg-[#18181b]">
						
						<!-- Summary Left Side -->
						{#if store.callSummary && store.totalSummaryCalls > 0}
							<div class="flex items-center shrink-0 w-full xl:w-auto justify-center xl:justify-start border-b border-slate-100 dark:border-slate-800/50 xl:border-b-0 pb-4 xl:pb-0 mb-1 xl:mb-0">
								<div class="flex flex-wrap items-center justify-center xl:justify-start gap-4 sm:gap-5 py-0.5 w-full">
									<!-- Status Bar -->
									<div class="flex flex-col w-full xl:flex-1 min-w-[280px] sm:min-w-[340px] max-w-[600px] border-b xl:border-b-0 xl:border-r border-slate-200 dark:border-slate-700/50 pb-3 xl:pb-0 xl:pr-6 gap-1.5">
										<div class="h-4 flex flex-wrap justify-center xl:justify-start items-center gap-3 sm:gap-5 text-[11px] font-medium text-slate-600 dark:text-slate-400 leading-none">
											<Tooltip text={t('answered')}><span class="flex items-center gap-1.5"><span class="w-1.5 h-1.5 rounded-full bg-teal-500 mb-[1px]"></span>{t('statAns')}: {store.callSummary.answered_count}</span></Tooltip>
											<Tooltip text={t('noAnswer')}><span class="flex items-center gap-1.5"><span class="w-1.5 h-1.5 rounded-full bg-blue-500 mb-[1px]"></span>{t('statNoA')}: {store.callSummary.no_answer_count}</span></Tooltip>
											<Tooltip text={t('busy')}><span class="flex items-center gap-1.5"><span class="w-1.5 h-1.5 rounded-full bg-orange-500 mb-[1px]"></span>{t('statBsy')}: {store.callSummary.busy_count}</span></Tooltip>
											<Tooltip text={t('failed')}><span class="flex items-center gap-1.5"><span class="w-1.5 h-1.5 rounded-full bg-red-500 mb-[1px]"></span>{t('statFld')}: {store.callSummary.failed_count}</span></Tooltip>
										</div>
										<div class="h-5 flex items-end pb-[3px] mt-0.5">
											<div class="flex h-2 w-full rounded-full overflow-hidden bg-slate-200 dark:bg-slate-700 gap-[1px]">
												{#if store.callSummary.answered_count > 0}
													<Tooltip text={`${t('answered')}: ${store.callSummary.answered_count}`} wrapperClass="h-full transition-all" wrapperStyle={`width: ${(store.callSummary.answered_count / store.totalSummaryCalls) * 100}%`}><div class="bg-teal-500 h-full w-full"></div></Tooltip>
												{/if}
												{#if store.callSummary.no_answer_count > 0}
													<Tooltip text={`${t('noAnswer')}: ${store.callSummary.no_answer_count}`} wrapperClass="h-full transition-all" wrapperStyle={`width: ${(store.callSummary.no_answer_count / store.totalSummaryCalls) * 100}%`}><div class="bg-blue-500 h-full w-full"></div></Tooltip>
												{/if}
												{#if store.callSummary.busy_count > 0}
													<Tooltip text={`${t('busy')}: ${store.callSummary.busy_count}`} wrapperClass="h-full transition-all" wrapperStyle={`width: ${(store.callSummary.busy_count / store.totalSummaryCalls) * 100}%`}><div class="bg-orange-500 h-full w-full"></div></Tooltip>
												{/if}
												{#if store.callSummary.failed_count > 0}
													<Tooltip text={`${t('failed')}: ${store.callSummary.failed_count}`} wrapperClass="h-full transition-all" wrapperStyle={`width: ${(store.callSummary.failed_count / store.totalSummaryCalls) * 100}%`}><div class="bg-red-500 h-full w-full"></div></Tooltip>
												{/if}
											</div>
										</div>
									</div>

									<!-- Total Calls -->
									<div class="flex flex-col items-center xl:items-start">
										<div class="h-4 flex items-center">
											<span class="text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500 leading-none">{t('statTotal')}</span>
										</div>
										<div class="h-5 flex items-end mt-0.5">
											<span class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none">{store.totalSummaryCalls}</span>
										</div>
									</div>

									<!-- ASR -->
									<div class="flex flex-col items-center xl:items-start">
										<div class="h-4 flex items-center">
											<span class="text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500 leading-none">{t('statAsr')}</span>
										</div>
										<div class="h-5 flex items-end mt-0.5">
											<span class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none">{store.asrPercentage}%</span>
										</div>
									</div>

									<!-- Talk Time -->
									<div class="flex flex-col items-center xl:items-start">
										<div class="h-4 flex items-center">
											<Tooltip text={t('avgTotalTime')}><span class="text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500 leading-none">{t('avgTotalTime')}</span></Tooltip>
										</div>
										<div class="h-5 flex items-end mt-0.5 gap-1.5">
											<span class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none">{formatTime(store.acdSeconds)}</span>
											<Tooltip text={t('totalTalkTimeTooltip')}><span class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none">/ {formatTime(store.callSummary.total_talk_time)}</span></Tooltip>
										</div>
									</div>
								</div>
							</div>
						{/if}

						<!-- Pagination Right Side -->
						<div class="w-full xl:w-auto flex justify-center xl:justify-end">
							<PaginationFooter 
								bind:itemsPerPage={store.itemsPerPage}
								bind:currentPage={store.currentPage}
								totalCalls={store.totalCalls}
								loadCalls={store.loadCalls}
							/>
						</div>
					</div>
				{/if}
			</div>
		{:else if activeTab === 'analytics'}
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
		bind:dateFormat 
		bind:convertTimezone
		bind:showTechDetails
		onclose={() => isSettingsModalOpen = false} 
		onsave={() => {  store.currentPage = 1; store.loadPresets(); store.loadCalls(); }} 
		presetTemplate={newPresetTemplate}
		startTab={settingsStartTab}
	/>

	<Modal bind:isOpen={isDeleteModalOpen} title={t('confirmDeletion')}>
		{#if callToDelete}
			<div class="flex flex-col sm:flex-row items-center sm:items-start text-center sm:text-left gap-4 sm:gap-5 mb-6">
				<div class="w-12 h-12 rounded-full bg-red-100 dark:bg-red-900/30 flex items-center justify-center shrink-0 mx-auto sm:mx-0">
					<svg class="w-6 h-6 text-red-600 dark:text-red-400" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" /></svg>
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
							<svg class="w-3.5 h-3.5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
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
