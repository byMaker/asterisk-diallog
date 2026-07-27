<script lang="ts">
	import { onMount } from 'svelte';
	import { slide } from 'svelte/transition';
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

	let calls = $state<any[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let activeAudioCall = $state<any>(null);
	let globalAudioPlaying = $state(false);
	let isAudioModalOpen = $state(false);
	
	let sortBy = $state('calldate');
	let sortDir = $state<'asc'|'desc'>('desc');
	
	let currentPage = $state(browser ? parseInt(localStorage.getItem('currentPage') || '1', 10) : 1);
	let itemsPerPage = $state(browser ? parseInt(localStorage.getItem('itemsPerPage') || '100', 10) : 100);
	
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

	let refreshCounter = $state(0);
	let totalCalls = $state(0);
	let callSummary = $state<{
		answered_count: number;
		no_answer_count: number;
		busy_count: number;
		failed_count: number;
		total_talk_time: number;
	} | null>(null);

	let totalSummaryCalls = $derived(callSummary ? callSummary.answered_count + callSummary.no_answer_count + callSummary.busy_count + callSummary.failed_count : 0);
	let asrPercentage = $derived(totalSummaryCalls > 0 && callSummary ? Math.round((callSummary.answered_count / totalSummaryCalls) * 100) : 0);
	let acdSeconds = $derived(callSummary && callSummary.answered_count > 0 ? Math.round(callSummary.total_talk_time / callSummary.answered_count) : 0);

	let isPaginationDropdownOpen = $state(false);
	let paginationDropdownRef = $state<HTMLElement | null>(null);
	let isSettingsModalOpen = $state(false);

	type SearchPreset = { id: string; name: string; src: string; dst: string; disposition: string; search: string; srcDstOp?: 'and' | 'or' };
	let searchPresets = $state<SearchPreset[]>([]);
	let isPresetDropdownOpen = $state(false);
	let presetDropdownRef = $state<HTMLElement | null>(null);
	let isSearchHelpOpen = $state(false);
	let searchHelpRef = $state<HTMLElement | null>(null);
	let activePresetId = $state<string | null>(null);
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
			// already set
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

		filterDateFrom = toStr(start);
		filterDateTo = toStr(end);
		isDatePresetDropdownOpen = false;
	}

	function loadPresets() {
		if (browser) {
			searchPresets = JSON.parse(localStorage.getItem('searchPresets') || '[]');
		}
	}

	function applyPreset(p: SearchPreset) {
		filterSrc = p.src;
		filterDst = p.dst;
		filterSrcDstOp = (p.srcDstOp === 'or' ? 'or' : 'and');
		filterStatus = p.disposition;
		filterSearch = p.search;
		activePresetId = p.id;
		isPresetDropdownOpen = false;
		
		currentPage = 1;
		loadCalls();
	}

	function openCreatePreset() {
		isPresetDropdownOpen = false;
		settingsStartTab = 'presets';
		newPresetTemplate = {
			src: filterSrc,
			dst: filterDst,
			srcDstOp: filterSrcDstOp,
			disposition: filterStatus,
			search: filterSearch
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

	async function handlePlayAudio(call: any) {
		if (activeAudioCall?.id === call.id) {
			globalAudioPlaying = !globalAudioPlaying;
			return;
		}

		try {
			const encodedPath = call.filename.split('/').map(encodeURIComponent).join('/');
			const res = await fetch(`/api/audio/${encodedPath}`, { method: 'HEAD' });
			if (!res.ok) {
				console.warn('Audio check returned 404');
				addToast(t('audioNotFound'), 'error');
				return;
			}
			activeAudioCall = call;
			globalAudioPlaying = true;
		} catch (err) {
			console.error('Audio check failed', err);
			addToast(t('audioNetworkError'), 'error');
		}
	}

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
	}

	let activeTab = $state(browser ? (localStorage.getItem('activeTab') || 'records') : 'records');
	let dateFormat = $state(browser ? (localStorage.getItem('dateFormat') || 'DD.MM.YYYY') : 'DD.MM.YYYY');
	let convertTimezone = $state(browser ? (localStorage.getItem('convertTimezone') !== 'false') : true);
	let showTechDetails = $state(browser ? (localStorage.getItem('showTechDetails') === 'true') : false);

	// Filters
	let filterSrc = $state(browser ? (localStorage.getItem('filterSrc') || '') : '');
	let filterDst = $state(browser ? (localStorage.getItem('filterDst') || '') : '');
	let filterSrcDstOp = $state<'and' | 'or'>(browser ? ((localStorage.getItem('filterSrcDstOp') as 'and' | 'or') || 'and') : 'and');
	let filterSearch = $state(browser ? (localStorage.getItem('filterSearch') || '') : '');
	let filterStatus = $state(browser ? (localStorage.getItem('filterStatus') || '') : '');
	let filterDateFrom = $state(browser ? (localStorage.getItem('filterDateFrom') || '') : '');
	let filterDateTo = $state(browser ? (localStorage.getItem('filterDateTo') || '') : '');

	$effect(() => {
		if (browser) {
			localStorage.setItem('activeTab', activeTab);
			localStorage.setItem('filterSrc', filterSrc);
			localStorage.setItem('filterDst', filterDst);
			localStorage.setItem('filterSrcDstOp', filterSrcDstOp);
			localStorage.setItem('filterSearch', filterSearch);
			localStorage.setItem('filterStatus', filterStatus);
			localStorage.setItem('filterDateFrom', filterDateFrom);
			localStorage.setItem('filterDateTo', filterDateTo);
			
			localStorage.setItem('dateFormat', dateFormat);
			localStorage.setItem('convertTimezone', convertTimezone ? 'true' : 'false');
			localStorage.setItem('showTechDetails', showTechDetails ? 'true' : 'false');
			localStorage.setItem('itemsPerPage', itemsPerPage.toString());
			localStorage.setItem('currentPage', currentPage.toString());
		}
	});

	function buildParams() {
		const params = new URLSearchParams();
		if (filterSrc) params.append('src', filterSrc);
		if (filterDst) params.append('dst', filterDst);
		if (filterSrcDstOp === 'or') params.append('src_dst_op', filterSrcDstOp);
		if (filterStatus) params.append('disposition', filterStatus);
		if (filterDateFrom) params.append('date_from', filterDateFrom);
		if (filterDateTo) params.append('date_to', filterDateTo);
		if (filterSearch) params.append('search', filterSearch);
		
		const hideDuplicates = browser ? (localStorage.getItem('hideDuplicates') !== 'false') : true;
		if (hideDuplicates) params.append('hide_duplicates', 'true');
		
		const globalDateEnabled = browser ? (localStorage.getItem('globalDateLimitEnabled') === 'true') : false;
		const globalDateLimit = browser ? (localStorage.getItem('globalDateLimitDate') || '') : '';
		if (globalDateEnabled && globalDateLimit) {
			params.append('global_date_from', globalDateLimit);
		}
		
		params.append('limit', itemsPerPage.toString());
		params.append('page', currentPage.toString());
		params.append('sort_by', sortBy);
		params.append('sort_dir', sortDir);
		return params.toString();
	}

	function handleSort(column: string) {
		if (sortBy === column) {
			sortDir = sortDir === 'asc' ? 'desc' : 'asc';
		} else {
			sortBy = column;
			sortDir = 'desc';
		}
		
		currentPage = 1;
		loadCalls();
	}

	let currentParamsString = $derived(buildParams());

	async function loadCalls() {
		try {
			loading = true;
			const res = await fetch('/api/calls?' + buildParams());
			if (!res.ok) throw new Error('Failed to load calls');
			const json = await res.json();
			if (json.data) {
				calls = json.data;
				totalCalls = json.total;
				callSummary = json.summary || null;
			} else {
				calls = json;
			}
			
			if (calls.length === 0) {
				calls = [];
				addToast(t('noRecordsWarning'), 'info');
			}
		} catch (err: any) {
			error = err.message;
			addToast(t('errorLoadingData') + err.message, 'error');
		} finally {
			loading = false;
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
			addToast(t('noteSaved'), 'success');
		} catch (err: any) {
			addToast(t('errorLoadingData') + err.message, 'error'); // Fallback generic error string
		}
	}

	function formatTime(seconds: number) {
		if (isNaN(seconds)) return '00:00';
		const d = Math.floor(seconds / 86400);
		const h = Math.floor((seconds % 86400) / 3600);
		const m = Math.floor((seconds % 3600) / 60).toString().padStart(2, '0');
		const s = (seconds % 60).toString().padStart(2, '0');
		
		if (d > 0) {
			const hStr = h.toString().padStart(2, '0');
			return `${d}${t('timeDay')} ${hStr}:${m}:${s}`;
		}
		if (h > 0) {
			const hStr = h.toString().padStart(2, '0');
			return `${hStr}:${m}:${s}`;
		}
		return `${m}:${s}`;
	}

	function formatChannel(channel: string) {
		if (!channel) return '';
		return channel.split('-')[0];
	}

	onMount(async () => {
		
		try {
			const res = await fetch('/api/config');
			const config = await res.json();
			allowDelete = config.allow_delete;
		} catch (e) {
			console.error("Failed to load config");
		}
		
		await loadPresets();
		await loadCalls();
	});

	$effect(() => {
		localStorage.setItem('dateFormat', dateFormat);
	});

	function formatDateTime(dateString: string) {
		let ds = dateString;
		if (!convertTimezone) {
			// Strip timezone offset (+03:00 or Z) to parse as local time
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
		
		const hours = d.getHours().toString().padStart(2, '0');
		const minutes = d.getMinutes().toString().padStart(2, '0');
		const seconds = d.getSeconds().toString().padStart(2, '0');
		
		let datePart = '';
		if (dateFormat === 'DD.MM.YYYY') {
			datePart = `${day}.${month}.${year}`;
		} else {
			datePart = `${year}-${month}-${day}`;
		}
		
		return { date: datePart, time: `${hours}:${minutes}:${seconds}` };
	}

	function formatCallerId(clid: string, src: string) {
		if (!clid) return '';
		let cleaned = clid.replace(new RegExp(`<${src}>`, 'g'), '').replace(/"/g, '').trim();
		if (cleaned === src) return '';
		return cleaned;
	}

	function toggleTheme(event: MouseEvent) {
		const isDark = document.documentElement.classList.contains('dark');
		
		const toggle = () => {
			if (isDark) {
				document.documentElement.classList.remove('dark');
				localStorage.theme = 'light';
			} else {
				document.documentElement.classList.add('dark');
				localStorage.theme = 'dark';
			}
		};

		// @ts-ignore
		if (!document.startViewTransition || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
			toggle();
			return;
		}

		const x = event.clientX;
		const y = event.clientY;
		const endRadius = Math.hypot(
			Math.max(x, innerWidth - x),
			Math.max(y, innerHeight - y)
		);

		// @ts-ignore
		const transition = document.startViewTransition(() => toggle());

		transition.ready.then(() => {
			const clipPath = [
				`circle(0px at ${x}px ${y}px)`,
				`circle(${endRadius}px at ${x}px ${y}px)`
			];
			
			document.documentElement.animate(
				{ clipPath },
				{
					duration: 500,
					easing: 'ease-in-out',
					pseudoElement: '::view-transition-new(root)'
				}
			);
		});
	}
	async function executeDelete() {
		if (!callToDelete) return;
		try {
			const res = await fetch(`/api/calls/${callToDelete.id}?delete_file=${deleteFileCheckbox}`, {
				method: 'DELETE'
			});
			if (!res.ok) throw new Error('Delete failed');
			const data = await res.json();
			if (data.warning) {
				addToast(data.warning, 'info');
			} else {
				addToast(t('recordDeleted'), 'success');
			}
			loadCalls();
		} catch (err: any) {
			addToast(t('errorDeleting') + err.message, 'error');
		} finally {
			isDeleteModalOpen = false;
			callToDelete = null;
		}
	}
</script>

<svelte:window onclick={handleWindowClick} />

	<div class="w-full space-y-4 lg:h-[calc(100vh-32px)] lg:flex lg:flex-col">
		<!-- Header & Actions -->
		<header class="flex flex-row flex-wrap items-center justify-between gap-2 sm:gap-4 relative px-2 sm:px-0 z-[100] w-full">
			<div class="flex flex-row flex-wrap items-center gap-2 sm:gap-4">
				<button class="shrink-0 focus:outline-none focus-visible:ring-2 focus-visible:ring-teal-500 rounded-lg transition-transform active:scale-95" onclick={toggleTheme} aria-label="Toggle dark mode" type="button">
					<img src={logo} alt="Asterisk DialLog" class="hidden sm:block h-7 w-auto cursor-pointer" />
					<img src={favicon} alt="Asterisk DialLog" class="sm:hidden h-7 w-auto cursor-pointer" />
				</button>
				
				<!-- Tabs Navigation -->
				<div class="flex p-1 space-x-1 bg-slate-100 dark:bg-[#1a2234] rounded-xl shrink-0 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)] border border-slate-200/80 dark:border-[#374151]">
					<button class={`px-3 sm:px-4 py-1 sm:py-1.5 text-xs sm:text-sm font-medium rounded-lg transition-all ${activeTab === 'records' ? 'bg-white dark:bg-[#374151] text-teal-700 dark:text-teal-400 shadow-sm border border-slate-200/50 dark:border-[#475569]/50' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 hover:bg-slate-200/50 dark:hover:bg-[#252f43]'}`} onclick={() => activeTab = 'records'}>
						{t('records')}
					</button>
					<button class={`px-3 sm:px-4 py-1 sm:py-1.5 text-xs sm:text-sm font-medium rounded-lg transition-all ${activeTab === 'analytics' ? 'bg-white dark:bg-[#374151] text-teal-700 dark:text-teal-400 shadow-sm border border-slate-200/50 dark:border-[#475569]/50' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 hover:bg-slate-200/50 dark:hover:bg-[#252f43]'}`} onclick={() => activeTab = 'analytics'}>
						{t('analytics')}
					</button>
				</div>
			</div>
			<div class="flex space-x-1 items-center shrink-0">
				<Tooltip text={t('exportCsv')} position="bottom">
					<a href={`/api/reports/csv?${currentParamsString}`} target="_blank" class="btn-ghost w-8 sm:w-9 h-8 sm:h-9 flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors p-0" aria-label="Export CSV">
						<svg xmlns="http://www.w3.org/2000/svg" class="w-4 h-4 sm:w-5 sm:h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" x2="12" y1="15" y2="3"/></svg>
					</a>
				</Tooltip>
				
				<Tooltip text={t('refreshData')} position="bottom">
					<button class="btn-ghost w-8 sm:w-9 h-8 sm:h-9 flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors p-0" onclick={() => {  currentPage = 1; loadCalls(); refreshCounter++; }} aria-label="Refresh Data">
						<svg xmlns="http://www.w3.org/2000/svg" class="w-4 h-4 sm:w-5 sm:h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/></svg>
					</button>
				</Tooltip>

				<Tooltip text={t('settings')} position="bottom" align="right">
					<button onclick={() => { settingsStartTab = 'general'; newPresetTemplate = null; isSettingsModalOpen = true; }} class="btn-ghost w-8 sm:w-9 h-8 sm:h-9 flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors p-0" aria-label="Settings">
						<svg xmlns="http://www.w3.org/2000/svg" class="w-4 h-4 sm:w-5 sm:h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"/><circle cx="12" cy="12" r="3"/></svg>
					</button>
				</Tooltip>
			</div>
		</header>

		{#if error}
			<div class="p-3 bg-red-50 border border-red-200 text-red-800 rounded-lg shadow-sm text-sm">{error}</div>
		{/if}

		<!-- Filters -->
		<CallFilters
			bind:filterDateFrom
			bind:filterDateTo
			{dateFormat}
			bind:filterSrc
			bind:filterDst
			bind:filterSrcDstOp
			bind:filterStatus
			bind:filterSearch
			bind:currentPage
			bind:activePresetId
			{searchPresets}
			{loadCalls}
			{applyPreset}
			{applyDatePreset}
			{openCreatePreset}
			{openManagePresets}
		/>

		{#if activeTab === 'records'}
			<!-- Table View -->
			<div class="card mx-2 sm:mx-0 lg:flex-1 lg:grid lg:grid-rows-[1fr_auto] lg:min-h-0" style="contain: content;">
				<CallsTable 
					{calls} 
					{loading} 
					{sortBy} 
					{sortDir} 
					{showTechDetails} 
					{allowDelete} 
					{activeAudioCall} 
					{handleSort} 
					{formatDateTime} 
					{formatCallerId} 
					{formatTime} 
					{formatChannel} 
					deleteCall={(call) => { callToDelete = call; deleteFileCheckbox = false; isDeleteModalOpen = true; }} 
					playAudio={handlePlayAudio} 
					addComment={saveComment} 
				/>
			
				{#if activeTab === 'records' && calls.length > 0}
					<div class="px-4 py-3 border-t border-slate-200 dark:border-[#27272a] flex flex-wrap items-center justify-between gap-6 bg-white dark:bg-[#18181b]">
						
						<!-- Summary Left Side -->
						{#if callSummary && totalSummaryCalls > 0}
							<div class="flex items-center flex-1 min-w-0 overflow-hidden">
								<div class="flex items-stretch gap-4 sm:gap-5 py-0.5">
									<!-- Status Bar -->
									<div class="hidden lg:flex flex-col flex-1 min-w-[340px] max-w-[600px] border-r border-slate-200 dark:border-slate-700/50 pr-4 sm:pr-6">
										<div class="h-4 flex items-center gap-5 text-[11px] font-medium text-slate-600 dark:text-slate-400 leading-none">
											<span class="flex items-center gap-1.5" title={t('answered')}><span class="w-1.5 h-1.5 rounded-full bg-teal-500 mb-[1px]"></span>{t('statAns')}: {callSummary.answered_count}</span>
											<span class="flex items-center gap-1.5" title={t('noAnswer')}><span class="w-1.5 h-1.5 rounded-full bg-blue-500 mb-[1px]"></span>{t('statNoA')}: {callSummary.no_answer_count}</span>
											<span class="flex items-center gap-1.5" title={t('busy')}><span class="w-1.5 h-1.5 rounded-full bg-orange-500 mb-[1px]"></span>{t('statBsy')}: {callSummary.busy_count}</span>
											<span class="flex items-center gap-1.5" title={t('failed')}><span class="w-1.5 h-1.5 rounded-full bg-red-500 mb-[1px]"></span>{t('statFld')}: {callSummary.failed_count}</span>
										</div>
										<div class="h-5 flex items-end pb-[3px] mt-0.5">
											<div class="flex h-2 w-full rounded-full overflow-hidden bg-slate-200 dark:bg-slate-700 gap-[1px]">
												<div class="bg-teal-500 h-full transition-all" style={`width: ${(callSummary.answered_count / totalSummaryCalls) * 100}%`} title={`${t('answered')}: ${callSummary.answered_count}`}></div>
												<div class="bg-blue-500 h-full transition-all" style={`width: ${(callSummary.no_answer_count / totalSummaryCalls) * 100}%`} title={`${t('noAnswer')}: ${callSummary.no_answer_count}`}></div>
												<div class="bg-orange-500 h-full transition-all" style={`width: ${(callSummary.busy_count / totalSummaryCalls) * 100}%`} title={`${t('busy')}: ${callSummary.busy_count}`}></div>
												<div class="bg-red-500 h-full transition-all" style={`width: ${(callSummary.failed_count / totalSummaryCalls) * 100}%`} title={`${t('failed')}: ${callSummary.failed_count}`}></div>
											</div>
										</div>
									</div>

									<!-- Total Calls -->
									<div class="flex flex-col">
										<div class="h-4 flex items-center">
											<span class="text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500 leading-none">{t('statTotal')}</span>
										</div>
										<div class="h-5 flex items-end mt-0.5">
											<span class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none">{totalSummaryCalls}</span>
										</div>
									</div>

									<!-- ASR -->
									<div class="flex flex-col">
										<div class="h-4 flex items-center">
											<span class="text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500 leading-none">{t('statAsr')}</span>
										</div>
										<div class="h-5 flex items-end mt-0.5">
											<span class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none">{asrPercentage}%</span>
										</div>
									</div>

									<!-- Talk Time -->
									<div class="hidden sm:flex flex-col">
										<div class="h-4 flex items-center">
											<span class="text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500 leading-none" title={t('avgTotalTime')}>{t('avgTotalTime')}</span>
										</div>
										<div class="h-5 flex items-end mt-0.5 gap-1.5">
											<span class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none">{formatTime(acdSeconds)}</span>
											<span class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none" title={t('totalTalkTimeTooltip')}>/ {formatTime(callSummary.total_talk_time)}</span>
										</div>
									</div>
								</div>
							</div>
						{/if}

						<!-- Pagination Right Side -->
						<PaginationFooter 
							bind:itemsPerPage
							bind:currentPage
							{totalCalls}
							{loadCalls}
						/>
					</div>
				{/if}
			</div>
		{:else}
			<!-- Analytics View -->
			<Analytics params={currentParamsString} {refreshCounter} />
		{/if}


	</div>

	<AudioOverlay 
		bind:activeAudioCall 
		bind:globalAudioPlaying 
		formattedDate={activeAudioCall ? formatDateTime(activeAudioCall.calldate).date : ''}
		formattedTime={activeAudioCall ? formatDateTime(activeAudioCall.calldate).time : ''}
	/>

	<SettingsModal 
		bind:isOpen={isSettingsModalOpen} 
		bind:dateFormat 
		bind:convertTimezone
		bind:showTechDetails
		onclose={() => isSettingsModalOpen = false} 
		onsave={() => {  currentPage = 1; loadPresets(); loadCalls(); }} 
		presetTemplate={newPresetTemplate}
		startTab={settingsStartTab}
	/>

	<Modal bind:isOpen={isDeleteModalOpen} title={t('confirmDeletion')}>
		{#if callToDelete}
			<div class="flex items-start gap-4 mb-6">
				<div class="w-12 h-12 rounded-full bg-red-100 dark:bg-red-900/30 flex items-center justify-center shrink-0">
					<svg class="w-6 h-6 text-red-600 dark:text-red-400" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" /></svg>
				</div>
				<div class="flex-1 min-w-0">
					<p class="text-slate-600 dark:text-slate-300 font-medium mb-3 leading-relaxed">
						{t('deleteWarning')}
					</p>
					
					<div class="bg-slate-50 dark:bg-[#1f1f22] border border-slate-200 dark:border-[#27272a] rounded-lg p-3 text-sm flex flex-col gap-1.5 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)]">
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400">Date:</span>
							<span class="font-medium text-slate-800 dark:text-slate-200">{formatDateTime(callToDelete.calldate).date} {formatDateTime(callToDelete.calldate).time}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400">Source:</span>
							<span class="font-medium font-mono text-slate-800 dark:text-slate-200">{callToDelete.src}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400">Destination:</span>
							<span class="font-medium font-mono text-slate-800 dark:text-slate-200">{callToDelete.dst}</span>
						</div>
						{#if callToDelete.filename && callToDelete.filename !== 'none'}
							<div class="mt-1 pt-2 border-t border-slate-200 dark:border-[#374151]">
								<span class="block text-slate-500 dark:text-slate-400 text-xs mb-1">Associated File:</span>
								<span class="font-mono text-xs text-slate-600 dark:text-slate-300 break-all">{callToDelete.filename}</span>
							</div>
						{/if}
					</div>

					<label class={`flex items-center gap-3 mt-5 group ${(!callToDelete.filename || callToDelete.filename === 'none') ? 'cursor-not-allowed' : 'cursor-pointer'}`}>
						<input type="checkbox" bind:checked={deleteFileCheckbox} disabled={!callToDelete.filename || callToDelete.filename === 'none'} class="w-5 h-5 rounded-lg border-slate-300 accent-red-600 text-red-600 focus:ring-red-500 dark:border-slate-600 dark:bg-slate-700 disabled:opacity-50 disabled:cursor-not-allowed pointer-events-none">
						<span class={`text-sm transition-colors ${(!callToDelete.filename || callToDelete.filename === 'none') ? 'text-slate-400 dark:text-slate-500' : 'text-slate-700 dark:text-slate-200 group-hover:text-slate-900 dark:group-hover:text-white'}`}>
							{t('deleteFileAlso')}
						</span>
					</label>
				</div>
			</div>
			
			<div class="flex justify-end gap-3 pt-4 border-t border-slate-200 dark:border-[#374151]">
				<button class="px-4 py-2 text-sm font-medium text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 rounded-lg transition-colors" onclick={() => { isDeleteModalOpen = false; callToDelete = null; }}>{t('cancel')}</button>
				<button class="px-4 py-2 text-sm font-medium text-white bg-red-600 hover:bg-red-700 rounded-lg transition-colors shadow-sm" onclick={executeDelete}>{t('delete')}</button>
			</div>
		{/if}
	</Modal>
