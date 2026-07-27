<script lang="ts">
	import { onMount } from 'svelte';
	import { slide } from 'svelte/transition';
	import { browser } from '$app/environment';
	import { addToast } from '$lib/toast.svelte.js';
	import Analytics from '$lib/Analytics.svelte';
	import Select from '$lib/Select.svelte';
	import DateTimePicker from '$lib/DateTimePicker.svelte';
	import AudioPlayer from '$lib/AudioPlayer.svelte';
	import InfoPopover from '$lib/InfoPopover.svelte';
	import CommentPopover from '$lib/CommentPopover.svelte';
	import Modal from '$lib/Modal.svelte';
	import Tooltip from '$lib/Tooltip.svelte';
	import ClearableInput from '$lib/ClearableInput.svelte';
	import logo from '$lib/assets/logo.svg';
	import favicon from '$lib/assets/favicon.svg';
	import SettingsModal from '$lib/SettingsModal.svelte';
	import { t } from '$lib/i18n.svelte.ts';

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

	type SearchPreset = { id: string; name: string; src: string; dst: string; disposition: string; search: string; srcDstOp?: string };
	let searchPresets = $state<SearchPreset[]>([]);
	let isPresetDropdownOpen = $state(false);
	let presetDropdownRef = $state<HTMLElement | null>(null);
	let isSearchHelpOpen = $state(false);
	let searchHelpRef = $state<HTMLElement | null>(null);
	let activePresetId = $state<string | null>(null);
	let newPresetTemplate = $state<{ src: string; dst: string; disposition: string; search: string } | null>(null);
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
		filterSrcDstOp = p.srcDstOp || 'and';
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
			const res = await fetch(`/api/audio/${encodeURIComponent(call.filename)}`, { method: 'HEAD' });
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
	let filterSrcDstOp = $state(browser ? (localStorage.getItem('filterSrcDstOp') || 'and') : 'and');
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
				addToast(t('noRecordsWarning'), 'warning');
			}
		} catch (err: any) {
			error = err.message;
			addToast(t('errorLoadingData') + err.message, 'error');
		} finally {
			loading = false;
		}
	}

	function clearFilters() {
		filterSrc = '';
		filterDst = '';
		filterStatus = '';
		filterDateFrom = '';
		filterDateTo = '';
		filterContext = '';
		filterApp = '';
		filterChannel = '';
		filterIP = '';
		loadCalls();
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
				addToast(data.warning, 'warning');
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
		<form class="flex flex-col gap-3 px-2 sm:px-0" onsubmit={(e) => { e.preventDefault();  currentPage = 1; loadCalls(); }}>
			<div class="grid grid-cols-2 md:grid-cols-4 2xl:grid-cols-7 gap-3 items-end overflow-visible">
				<div class="form-group col-span-2 flex items-center gap-1.5">
					<div class="relative flex-1 min-w-0">
						<DateTimePicker class="form-input text-slate-500 w-full pl-3 pr-10" bind:value={filterDateFrom} placeholder={t('fromDate')} {dateFormat} />
					</div>
					
					<div class="relative flex items-center justify-center shrink-0" bind:this={datePresetDropdownRef}>
						<Tooltip text={t('datePresets')} position="top">
							<button type="button" class="px-1.5 py-1 flex items-center justify-center rounded-md bg-slate-100 text-slate-500 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-400 dark:hover:bg-slate-700 transition-colors w-10 sm:w-11 shrink-0" onclick={() => isDatePresetDropdownOpen = !isDatePresetDropdownOpen} aria-label={t('datePresets')}>
								<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"></path></svg>
							</button>
						</Tooltip>
						{#if isDatePresetDropdownOpen}
							<div class="absolute top-full left-1/2 -translate-x-1/2 mt-1 w-44 bg-white dark:bg-[#18181b] border border-slate-200 dark:border-[#27272a] rounded-xl shadow-lg z-[110] overflow-hidden flex flex-col py-1">
								<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => applyDatePreset('today')}>{t('presetToday')}</button>
								<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => applyDatePreset('yesterday')}>{t('presetYesterday')}</button>
								<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => applyDatePreset('7_days')}>{t('preset7Days')}</button>
								<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => applyDatePreset('10_days')}>{t('preset10Days')}</button>
								<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => applyDatePreset('30_days')}>{t('preset30Days')}</button>
								<div class="my-1 border-t border-slate-100 dark:border-[#27272a]"></div>
								<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => applyDatePreset('this_week')}>{t('presetThisWeek')}</button>
								<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => applyDatePreset('last_week')}>{t('presetLastWeek')}</button>
								<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => applyDatePreset('this_month')}>{t('presetThisMonth')}</button>
								<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => applyDatePreset('last_month')}>{t('presetLastMonth')}</button>
								<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => applyDatePreset('this_year')}>{t('presetThisYear')}</button>
								<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors text-slate-700 dark:text-slate-200" onclick={() => applyDatePreset('last_year')}>{t('presetLastYear')}</button>
								<div class="my-1 border-t border-slate-100 dark:border-[#27272a]"></div>
								<button type="button" class="w-full text-left px-3 py-2 text-sm hover:bg-slate-50 dark:hover:bg-red-900/20 transition-colors text-red-600 dark:text-red-400" onclick={() => { filterDateFrom = ''; filterDateTo = ''; isDatePresetDropdownOpen = false; }}>{t('clearDate')}</button>
							</div>
						{/if}
					</div>

					<div class="relative flex-1 min-w-0">
						<DateTimePicker class="form-input text-slate-500 w-full pl-3 pr-10" bind:value={filterDateTo} placeholder={t('toDate')} {dateFormat} />
					</div>
				</div>
				<div class="form-group col-span-2 flex items-center gap-1.5">
					<ClearableInput class="form-input flex-1 min-w-0" bind:value={filterSrc} placeholder={t('source')} />
					
					<Tooltip text={t('toggleLogic')} position="top">
						<button type="button" class="px-2 py-1 text-[10px] sm:text-xs font-bold rounded-md bg-slate-100 text-slate-500 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-400 dark:hover:bg-slate-700 transition-colors w-10 sm:w-11 shrink-0 text-center" onclick={() => filterSrcDstOp = filterSrcDstOp === 'and' ? 'or' : 'and'} aria-label={t('toggleLogic')}>
							{filterSrcDstOp === 'and' ? t('opAnd') : t('opOr')}
						</button>
					</Tooltip>

					<ClearableInput class="form-input flex-1 min-w-0" bind:value={filterDst} placeholder={t('destination')} />
				</div>
				<div class="form-group relative">
					<Select 
						bind:value={filterStatus} 
						options={[
							{ value: '', label: t('allStatuses'), icon: '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-slate-400"><circle cx="12" cy="12" r="10"/></svg>' },
							{ value: 'ANSWERED', label: t('answered'), icon: '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-teal-500"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>' },
							{ value: 'NO ANSWER', label: t('noAnswer'), icon: '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-blue-500"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>' },
							{ value: 'BUSY', label: t('busy'), icon: '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-orange-500"><circle cx="12" cy="12" r="10"/><line x1="8" x2="16" y1="12" y2="12"/></svg>' },
							{ value: 'FAILED', label: t('failed'), icon: '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-red-500"><circle cx="12" cy="12" r="10"/><line x1="15" x2="9" y1="9" y2="15"/><line x1="9" x2="15" y1="9" y2="15"/></svg>' }
						]} 
					/>
				</div>
				<div class="form-group">
					<ClearableInput class="form-input" bind:value={filterSearch} placeholder={t('additionalDetails')} />
				</div>
				<div class="flex gap-2 justify-end w-full col-span-2 md:col-span-2 2xl:col-span-1 2xl:col-start-7">
					<!-- Search Help -->
					<div class="relative flex" bind:this={searchHelpRef}>
						<Tooltip text={t('searchHelpTitle')} position="bottom">
							<button type="button" class="btn-ghost w-8 h-8 !p-0 flex items-center justify-center shrink-0 hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-teal-600 dark:text-slate-400 dark:hover:text-teal-400 transition-colors" aria-label="Search Help" onclick={() => isSearchHelpOpen = !isSearchHelpOpen}>
								<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.228 9c.549-1.165 2.03-2 3.772-2 2.21 0 4 1.343 4 3 0 1.4-1.278 2.575-3.006 2.907-.542.104-.994.54-.994 1.093m0 3h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
							</button>
						</Tooltip>
						{#if isSearchHelpOpen}
							<div class="absolute right-0 top-full mt-1 w-72 sm:w-80 bg-white dark:bg-[#18181b] border border-slate-200 dark:border-[#27272a] rounded-xl shadow-lg z-50 overflow-hidden flex flex-col text-sm text-slate-600 dark:text-slate-300">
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
								</div>
							</div>
						{/if}
					</div>

					<!-- Presets Dropdown -->
					<div class="relative flex" bind:this={presetDropdownRef}>
						<Tooltip text={t('savedPresets')} position="bottom">
							<button type="button" class="btn-ghost w-8 h-8 !p-0 flex items-center justify-center shrink-0 hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-teal-600 dark:text-slate-400 dark:hover:text-teal-400 transition-colors" aria-label="Search Presets" onclick={() => isPresetDropdownOpen = !isPresetDropdownOpen}>
								<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 5a2 2 0 012-2h10a2 2 0 012 2v16l-7-3.5L5 21V5z"></path></svg>
							</button>
						</Tooltip>
						{#if isPresetDropdownOpen}
							<div class="absolute right-0 top-full mt-1 w-64 bg-white dark:bg-[#18181b] border border-slate-200 dark:border-[#27272a] rounded-xl shadow-lg z-50 overflow-hidden flex flex-col max-h-[400px]">
								<div class="px-4 py-3 bg-slate-50 dark:bg-[#1f1f22] border-b border-slate-100 dark:border-[#27272a] flex items-center justify-between">
									<span class="text-xs font-semibold text-slate-500 uppercase tracking-wide">{t('savedPresets')}</span>
									<button type="button" class="p-1 -mr-1 text-slate-400 hover:text-teal-600 dark:hover:text-teal-400 transition-colors rounded-lg hover:bg-slate-200/50 dark:hover:bg-[#27272a]" onclick={openManagePresets} aria-label="Manage Presets" title="Manage Presets">
										<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"></path><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"></path></svg>
									</button>
								</div>
								<div class="overflow-y-auto flex-1 p-1 space-y-1">
									{#if searchPresets.length === 0}
										<div class="px-3 py-4 text-sm text-center text-slate-500 italic">{t('noPresetsSaved')}</div>
									{:else}
										{#each searchPresets as preset (preset.id)}
											<button type="button" class="w-full text-left px-3 py-2 text-sm rounded-lg hover:bg-slate-50 dark:hover:bg-[#252f43] transition-colors group flex items-center gap-2" onclick={() => applyPreset(preset)}>
												<div class="w-3.5 h-3.5 shrink-0 flex items-center justify-center">
													{#if activePresetId === preset.id}
														<svg class="w-3.5 h-3.5 text-teal-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M5 13l4 4L19 7"></path></svg>
													{/if}
												</div>
												<span class={`font-medium truncate ${activePresetId === preset.id ? 'text-teal-600 dark:text-teal-400' : 'text-slate-700 dark:text-slate-200'}`}>{preset.name}</span>
											</button>
										{/each}
									{/if}
								</div>
								<div class="border-t border-slate-100 dark:border-[#27272a] p-1">
									{#if searchPresets.length >= 10}
										<div class="px-3 py-2 text-xs text-center text-slate-500">
											Maximum 10 presets limit reached
										</div>
									{:else}
										<button type="button" class="w-full text-left px-3 py-2 text-sm rounded-lg text-teal-600 dark:text-teal-400 hover:bg-teal-50 dark:hover:bg-teal-500/10 font-medium transition-colors flex items-center gap-2" onclick={openCreatePreset}>
											<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4"></path></svg>
											{t('createPreset')}
										</button>
									{/if}
								</div>
							</div>
						{/if}
					</div>

					<Tooltip text={t('reset')} position="bottom">
						<button type="button" class="btn-ghost w-8 h-8 !p-0 flex items-center justify-center shrink-0 hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors" aria-label="Clear Filters" onclick={() => {
							currentPage = 1;
							filterSrc = '';
							filterDst = '';
							filterSrcDstOp = 'and';
							filterStatus = '';
							filterDateFrom = '';
							filterDateTo = '';
							filterSearch = '';
							activePresetId = null;
							currentPage = 1;
							loadCalls();
						}}>
							<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/></svg>
						</button>
					</Tooltip>
					<button type="submit" class="btn-primary flex-1 max-w-none md:max-w-[120px]">
						<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"/></svg>
						{t('search')}
					</button>
				</div>
			</div>
		</form>

		{#if activeTab === 'records'}
			<!-- Table View -->
			<div class="card mx-2 sm:mx-0 lg:flex-1 lg:grid lg:grid-rows-[1fr_auto] lg:min-h-0" style="contain: content;">
				<div class="table-container lg:min-h-0 lg:overflow-y-auto">
					<table class="table-base">
						{#snippet sortIcon(column: string)}
							{#if sortBy !== column}
								<svg class="w-3.5 h-3.5 text-slate-300 dark:text-slate-600 shrink-0 transition-colors group-hover:text-slate-400" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" viewBox="0 0 24 24"><path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/></svg>
							{:else if sortDir === 'asc'}
								<svg class="w-3.5 h-3.5 text-teal-500 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M5 15l7-7 7 7"/></svg>
							{:else}
								<svg class="w-3.5 h-3.5 text-teal-500 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M19 9l-7 7-7-7"/></svg>
							{/if}
						{/snippet}
						<thead>
							<tr>
								<th class="table-th sticky left-0 z-20 lg:z-30 !border-r-0 shadow-[inset_-1px_0_0_0_#e2e8f0] dark:shadow-[inset_-1px_0_0_0_#374151] w-[110px]">
									<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('calldate')}>
										{t('date')}
										{@render sortIcon('calldate')}
									</button>
								</th>
								<th class="table-th hidden sm:table-cell w-20 text-center">
									<button class="flex items-center justify-center w-full gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('disposition')}>
										{t('dispos')}
										{@render sortIcon('disposition')}
									</button>
								</th>
								<th class="table-th min-w-[120px] max-w-[160px] truncate">
									<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('src')}>
										{t('src')}
										{@render sortIcon('src')}
									</button>
								</th>
								<th class="table-th min-w-[120px] max-w-[160px] truncate">
									<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('dst')}>
										{t('dst')}
										{@render sortIcon('dst')}
									</button>
								</th>
								<th class="table-th hidden xl:table-cell">
									<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('dcontext')}>
										{t('colContext')}
										{@render sortIcon('dcontext')}
									</button>
								</th>
								<th class="table-th hidden lg:table-cell w-[70px]">
									<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('duration')}>
										{t('colWait')}
										{@render sortIcon('duration')}
									</button>
								</th>
								<th class="table-th w-[70px]">
									<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('billsec')}>
										{t('duration')}
										{@render sortIcon('billsec')}
									</button>
								</th>
								<th class="table-th hidden lg:table-cell">
									<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('lastapp')}>
										{t('colApp')}
										{@render sortIcon('lastapp')}
									</button>
								</th>
								<th class="table-th hidden xl:table-cell max-w-[150px] truncate">
									<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('channel')}>
										{t('colInChannel')}
										{@render sortIcon('channel')}
									</button>
								</th>
								<th class="table-th hidden xl:table-cell max-w-[150px] truncate">
									<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('dstchannel')}>
										{t('colOutChannel')}
										{@render sortIcon('dstchannel')}
									</button>
								</th>
								<th class="table-th hidden xl:table-cell">
									<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('remoteip')}>
										{t('remoteIp')}
										{@render sortIcon('remoteip')}
									</button>
								</th>
								<th class="table-th lg:w-[90px]">{t('audio')}</th>
								{#if showTechDetails}
									<th class="table-th w-14 text-center">{t('colDetails')}</th>
								{/if}
								<th class="table-th w-16">{t('notes')}</th>
								{#if allowDelete}
									<th class="table-th w-14 text-center">{t('delete')}</th>
								{/if}
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100 dark:divide-[#374151]/50">
							{#if calls.length === 0 && !loading}
								<tr>
									<td colspan="14" class="px-3 py-8 text-center text-slate-500 font-medium">{t('noCallsFound')}</td>
								</tr>
							{:else}
								{#each calls as call (call.id)}
									{@const dt = formatDateTime(call.calldate)}
									{@const statusBg = call.disposition === 'ANSWERED' ? 'bg-teal-50 dark:bg-[#173030] sm:bg-transparent sm:dark:bg-transparent' :
														   call.disposition === 'NO ANSWER' ? 'bg-blue-50 dark:bg-[#1d283c] sm:bg-transparent sm:dark:bg-transparent' :
														   call.disposition === 'BUSY' ? 'bg-orange-50 dark:bg-[#3a261a] sm:bg-transparent sm:dark:bg-transparent' :
														   'bg-red-50 dark:bg-[#381f21] sm:bg-transparent sm:dark:bg-transparent'}
									<tr class="table-row group">
										<td class={`table-td sticky left-0 z-10 !border-r-0 shadow-[inset_-1px_0_0_0_#e2e8f0] dark:shadow-[inset_-1px_0_0_0_#27272a] transition-colors group-hover:bg-slate-50 dark:group-hover:bg-[#1f1f22] sm:bg-white sm:dark:bg-[#18181b] ${statusBg}`}>
											<div class="font-bold text-slate-900 dark:text-white">{dt.date}</div>
											<div class="text-slate-500 dark:text-slate-400 text-[11px] font-medium">{dt.time}</div>
										</td>
										<td class="table-td hidden sm:table-cell w-20 text-center">
											<Tooltip text={call.disposition} position="top">
												<div class="flex justify-center items-center w-full">
													{#if call.disposition === 'ANSWERED'}
														<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-teal-500"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>
													{:else if call.disposition === 'NO ANSWER'}
														<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-blue-500"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>
													{:else if call.disposition === 'BUSY'}
														<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-orange-500"><circle cx="12" cy="12" r="10"/><line x1="8" x2="16" y1="12" y2="12"/></svg>
													{:else}
														<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-red-500"><circle cx="12" cy="12" r="10"/><line x1="15" x2="9" y1="9" y2="15"/><line x1="9" x2="15" y1="9" y2="15"/></svg>
													{/if}
												</div>
											</Tooltip>
										</td>
										<td class="table-td">
											<div class="font-medium text-slate-800 dark:text-slate-200">{call.src}</div>
											{#if formatCallerId(call.clid, call.src)}
												<Tooltip text={formatCallerId(call.clid, call.src)} position="top">
													<div class="text-[11px] text-slate-500 dark:text-slate-400 truncate max-w-[120px]">{formatCallerId(call.clid, call.src)}</div>
												</Tooltip>
											{/if}
										</td>
										<td class="table-td font-medium text-slate-800 dark:text-slate-200">{call.dst}</td>
										<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden xl:table-cell">{call.dcontext}</td>
										
										<td class="table-td text-slate-900 dark:text-slate-100 font-medium hidden lg:table-cell">{formatTime(Math.max(0, call.duration - call.billsec))}</td>
										<td class="table-td text-slate-900 dark:text-slate-100 font-medium">{formatTime(call.billsec)}</td>
										
										<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden lg:table-cell">{call.lastapp}</td>
										<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden xl:table-cell">{formatChannel(call.channel)}</td>
										<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden xl:table-cell">{formatChannel(call.dstchannel)}</td>
										<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden xl:table-cell">{call.remoteip || '-'}</td>
										
										<td class="table-td">
											{#if call.filename && call.filename !== 'none'}
												<div class="flex items-center justify-center">
														<button 
															class={`cursor-pointer flex items-center justify-center w-8 h-8 rounded-lg shrink-0 transition-all shadow-sm ${activeAudioCall?.id === call.id ? 'bg-teal-500 text-white border-0' : 'bg-transparent border border-blue-400/60 dark:border-blue-700 text-blue-500 dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-900/30 hover:border-blue-500 dark:hover:border-blue-500'}`} 
															onclick={() => handlePlayAudio(call)} 
															aria-label="Play Recording"
														>
															{#if activeAudioCall?.id === call.id && globalAudioPlaying}
																<svg viewBox="0 0 24 24" fill="currentColor" class="w-3.5 h-3.5"><path d="M6 4h4v16H6zm8 0h4v16h-4z"/></svg>
															{:else}
																<svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="currentColor" stroke="none" class="ml-[2px]"><polygon points="5 3 19 12 5 21 5 3"/></svg>
															{/if}
														</button>
												</div>
											{:else}
												<div class="flex items-center justify-center w-8 h-8 mx-auto text-slate-300 dark:text-slate-600">
														<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m4.9 4.9 14.2 14.2"/></svg>
												</div>
											{/if}
										</td>
										{#if showTechDetails}
											<td class="table-td w-8 p-1">
												<div class="flex items-center justify-center">
													<InfoPopover {call} />
												</div>
											</td>
										{/if}
										<td class="table-td">
											<div class="flex items-center justify-center">
												<CommentPopover bind:comment={call.comment} onsave={() => saveComment(call)} />
											</div>
										</td>
										{#if allowDelete}
											<td class="table-td w-14 p-2 text-center">
													<button class="w-8 h-8 rounded-lg inline-flex items-center justify-center text-red-400 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-900/30 transition-colors" onclick={(e) => { e.stopPropagation(); callToDelete = call; deleteFileCheckbox = false; isDeleteModalOpen = true; }} aria-label="Delete">
														<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" /></svg>
													</button>
											</td>
										{/if}
									</tr>
								{/each}
							{/if}
						</tbody>
					</table>
				</div>
			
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
						<div class="flex items-center flex-wrap justify-end gap-6 ml-auto">
							<div class="flex items-center gap-3 text-sm text-slate-600 dark:text-slate-400 font-medium">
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
								aria-label="Previous Page">
								<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>
							</button>
							<button 
								type="button"
								class="btn-secondary w-8 h-8 !p-0 flex items-center justify-center disabled:opacity-30 disabled:cursor-not-allowed bg-white dark:bg-[#18181b] border-slate-200 dark:border-[#27272a] text-slate-500 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-100 hover:bg-slate-50" 
								disabled={currentPage * itemsPerPage >= totalCalls}
								onclick={nextPage}
								aria-label="Next Page">
								<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>
							</button>
						</div>
						</div>
					</div>
				{/if}
			</div>
		{:else}
			<!-- Analytics View -->
			<Analytics params={currentParamsString} {refreshCounter} />
		{/if}

		<!-- Global Loading Overlay for Records -->
		{#if loading && activeTab === 'records'}
			<div class="fixed inset-0 z-[200] flex items-center justify-center bg-slate-50/50 dark:bg-[#09090b]/50 backdrop-blur-[2px]">
				<div class="bg-white dark:bg-[#18181b] p-4 rounded-2xl shadow-xl border border-slate-200 dark:border-[#27272a] flex items-center justify-center">
					<div class="animate-spin rounded-full h-8 w-8 border-b-2 border-teal-600 dark:border-teal-500"></div>
				</div>
			</div>
		{/if}
	</div>

	{#if activeAudioCall}
		<div class="fixed bottom-4 sm:bottom-6 left-1/2 -translate-x-1/2 z-[150] w-[calc(100%-2rem)] sm:w-max max-w-[calc(100%-2rem)] lg:max-w-3xl min-w-[320px] bg-gradient-to-r from-blue-600 to-teal-500 dark:from-blue-950 dark:to-teal-950 border border-white/20 dark:border-white/5 rounded-2xl shadow-[0_0_40px_rgba(0,113,213,0.25)] dark:shadow-[0_0_50px_rgba(0,0,0,0.6)] p-3 sm:p-4 flex flex-col sm:flex-row items-center gap-3 sm:gap-4 transition-all animate-in slide-in-from-bottom-8 duration-300">
			<div class="flex flex-col flex-1 min-w-0 px-2 sm:px-0 w-full sm:w-auto pr-8 sm:pr-0">
				<div class="text-base sm:text-lg font-extrabold text-white truncate flex items-center gap-1.5 drop-shadow-sm">
					<span class="tracking-tight truncate">{activeAudioCall.src}</span>
					<svg class="w-3.5 h-3.5 text-white shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M14 5l7 7m0 0l-7 7m7-7H3"></path></svg>
					<span class="tracking-tight truncate">{activeAudioCall.dst}</span>
				</div>
				<div class="text-sm text-white font-semibold mt-1 flex items-center gap-1.5 drop-shadow-sm whitespace-nowrap">
					<svg class="w-3.5 h-3.5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"></path></svg>
					{formatDateTime(activeAudioCall.calldate).date} • {formatDateTime(activeAudioCall.calldate).time}
				</div>
			</div>
			
			<div class="w-full sm:w-64 shrink-0 mt-2 sm:mt-0">
				{#key activeAudioCall.id}
					<AudioPlayer src={`/api/audio/${encodeURIComponent(activeAudioCall.filename)}`} autoPlay={true} bind:playing={globalAudioPlaying} />
				{/key}
			</div>

			<div class="flex items-center sm:gap-1 absolute top-2 right-2 sm:static sm:top-auto sm:right-auto">
				<Tooltip text={t('downloadAudio')} position="bottom">
					<a href={`/api/audio/${encodeURIComponent(activeAudioCall.filename)}?download=true`} download aria-label={t('downloadAudio')} class="w-8 h-8 flex items-center justify-center rounded-lg text-white hover:bg-white/20 transition-colors drop-shadow-sm">
						<svg class="w-5 h-5 sm:w-4 sm:h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4"></path></svg>
					</a>
				</Tooltip>
				<Tooltip text={t('closePlayer')} position="bottom">
					<button class="w-8 h-8 flex items-center justify-center rounded-lg text-white hover:bg-white/20 transition-colors drop-shadow-sm" onclick={() => activeAudioCall = null} aria-label="Close Player">
						<svg class="w-5 h-5 sm:w-4 sm:h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M6 18L18 6M6 6l12 12"></path></svg>
					</button>
				</Tooltip>
			</div>
		</div>
	{/if}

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
