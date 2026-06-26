<script lang="ts">
	import { onMount } from 'svelte';
	import { browser } from '$app/environment';
	import { addToast } from '$lib/toast.svelte.js';
	import Analytics from '$lib/Analytics.svelte';
	import Select from '$lib/Select.svelte';
	import DateTimePicker from '$lib/DateTimePicker.svelte';
	import AudioPlayer from '$lib/AudioPlayer.svelte';
	import CommentPopover from '$lib/CommentPopover.svelte';
	import Modal from '$lib/Modal.svelte';
	import Tooltip from '$lib/Tooltip.svelte';
	import logo from '$lib/assets/logo.svg';
	import SettingsModal from '$lib/SettingsModal.svelte';

	let calls = $state<any[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let activeAudioCall = $state<any>(null);
	let globalAudioPlaying = $state(false);
	let isAudioModalOpen = $state(false);
	
	let page = $state(1);
	let itemsPerPage = $state(100);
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

	function handleWindowClick(e: MouseEvent) {
		if (isPaginationDropdownOpen && paginationDropdownRef && !paginationDropdownRef.contains(e.target as Node)) {
			isPaginationDropdownOpen = false;
		}
	}

	let activeTab = $state(browser ? (localStorage.getItem('activeTab') || 'records') : 'records');
	let dateFormat = $state('DD.MM.YYYY');

	// Filters
	let filterSrc = $state(browser ? (localStorage.getItem('filterSrc') || '') : '');
	let filterDst = $state(browser ? (localStorage.getItem('filterDst') || '') : '');
	let filterStatus = $state(browser ? (localStorage.getItem('filterStatus') || '') : '');
	let filterDateFrom = $state(browser ? (localStorage.getItem('filterDateFrom') || '') : '');
	let filterDateTo = $state(browser ? (localStorage.getItem('filterDateTo') || '') : '');

	$effect(() => {
		if (browser) {
			localStorage.setItem('activeTab', activeTab);
			localStorage.setItem('filterSrc', filterSrc);
			localStorage.setItem('filterDst', filterDst);
			localStorage.setItem('filterStatus', filterStatus);
			localStorage.setItem('filterDateFrom', filterDateFrom);
			localStorage.setItem('filterDateTo', filterDateTo);
		}
	});

	function buildParams() {
		const params = new URLSearchParams();
		if (filterSrc) params.append('src', filterSrc);
		if (filterDst) params.append('dst', filterDst);
		if (filterStatus) params.append('disposition', filterStatus);
		if (filterDateFrom) params.append('date_from', filterDateFrom);
		if (filterDateTo) params.append('date_to', filterDateTo);
		
		params.append('limit', itemsPerPage.toString());
		params.append('page', page.toString());
		return params.toString();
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
				addToast('No records found for the given criteria', 'warning');
			}
		} catch (err: any) {
			error = err.message;
			addToast('Error loading data: ' + err.message, 'error');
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
			addToast('Comment saved', 'success');
		} catch (err: any) {
			addToast('Save error: ' + err.message, 'error');
		}
	}

	function formatTime(seconds: number) {
		if (isNaN(seconds)) return '00:00';
		const h = Math.floor(seconds / 3600);
		const m = Math.floor((seconds % 3600) / 60).toString().padStart(2, '0');
		const s = (seconds % 60).toString().padStart(2, '0');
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

	onMount(() => {
		const savedFormat = localStorage.getItem('dateFormat');
		if (savedFormat) dateFormat = savedFormat;
		
		const savedLimit = localStorage.getItem('itemsPerPage');
		if (savedLimit) itemsPerPage = parseInt(savedLimit, 10);
		
		loadCalls();
	});

	$effect(() => {
		localStorage.setItem('dateFormat', dateFormat);
	});

	function formatDateTime(dateString: string) {
		const d = new Date(dateString);
		if (isNaN(d.getTime())) return { date: '', time: '' };

		const day = d.getDate().toString().padStart(2, '0');
		const month = (d.getMonth() + 1).toString().padStart(2, '0');
		const year = d.getFullYear();
		
		const hours = d.getHours().toString().padStart(2, '0');
		const minutes = d.getMinutes().toString().padStart(2, '0');
		
		let datePart = '';
		if (dateFormat === 'DD.MM.YYYY') {
			datePart = `${day}.${month}.${year}`;
		} else {
			datePart = `${year}-${month}-${day}`;
		}
		
		return { date: datePart, time: `${hours}:${minutes}` };
	}

	function formatCallerId(clid: string, src: string) {
		if (!clid) return '';
		let cleaned = clid.replace(new RegExp(`<${src}>`, 'g'), '').replace(/"/g, '').trim();
		if (cleaned === src) return '';
		return cleaned;
	}
</script>

<svelte:window onclick={handleWindowClick} />

	<div class="w-full space-y-4 lg:h-[calc(100vh-32px)] lg:flex lg:flex-col">
		<!-- Header & Actions -->
		<header class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 relative px-2 sm:px-0 z-[100]">
			<div class="flex flex-col sm:flex-row items-start sm:items-center gap-4">
				<img src={logo} alt="Asterisk Diallog" class="h-7 w-auto" />
				
				<!-- Tabs Navigation -->
				<div class="flex p-1 space-x-1 bg-slate-100 dark:bg-[#1a2234] rounded-lg w-max shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)] border border-slate-200/80 dark:border-[#374151]">
					<button class={`px-4 py-1.5 text-sm font-medium rounded-md transition-all ${activeTab === 'records' ? 'bg-white dark:bg-[#374151] text-teal-700 dark:text-teal-400 shadow-sm border border-slate-200/50 dark:border-[#475569]/50' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 hover:bg-slate-200/50 dark:hover:bg-[#252f43]'}`} onclick={() => activeTab = 'records'}>
						Records
					</button>
					<button class={`px-4 py-1.5 text-sm font-medium rounded-md transition-all ${activeTab === 'analytics' ? 'bg-white dark:bg-[#374151] text-teal-700 dark:text-teal-400 shadow-sm border border-slate-200/50 dark:border-[#475569]/50' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 hover:bg-slate-200/50 dark:hover:bg-[#252f43]'}`} onclick={() => activeTab = 'analytics'}>
						Analytics & Graphs
					</button>
				</div>
			</div>
			<div class="flex p-1 space-x-1 bg-slate-100 dark:bg-[#1a2234] rounded-lg w-full sm:w-auto items-center shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)] border border-slate-200/80 dark:border-[#374151] sm:mr-2">
				<Tooltip text="Export CSV" position="bottom">
					<a href={`/api/reports/csv?${currentParamsString}`} target="_blank" class="btn-ghost w-9 h-9 flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors p-0" aria-label="Export CSV">
						<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" x2="12" y1="15" y2="3"/></svg>
					</a>
				</Tooltip>
				
				<Tooltip text="Refresh Data" position="bottom">
					<button class="btn-ghost w-9 h-9 flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors p-0" onclick={() => { page = 1; loadCalls(); }} aria-label="Refresh Data">
						<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/></svg>
					</button>
				</Tooltip>

				<Tooltip text="Settings" position="bottom">
					<button onclick={() => isSettingsModalOpen = true} class="btn-ghost w-9 h-9 flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors p-0" aria-label="Settings">
						<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"/><circle cx="12" cy="12" r="3"/></svg>
					</button>
				</Tooltip>
			</div>
		</header>

		{#if error}
			<div class="p-3 bg-red-50 border border-red-200 text-red-800 rounded-lg shadow-sm text-sm">{error}</div>
		{/if}

		<!-- Filters -->
		<div class="grid grid-cols-2 xl:grid-cols-6 gap-3 items-end overflow-visible">
			<div class="form-group">
				<input type="text" class="form-input" bind:value={filterSrc} placeholder="Source...">
			</div>
			<div class="form-group">
				<input type="text" class="form-input" bind:value={filterDst} placeholder="Destination...">
			</div>
			<div class="form-group relative">
				<DateTimePicker class="form-input text-slate-500 w-full pl-3 pr-10" bind:value={filterDateFrom} placeholder="From Date" />
			</div>
			<div class="form-group relative">
				<DateTimePicker class="form-input text-slate-500 w-full pl-3 pr-10" bind:value={filterDateTo} placeholder="To Date" />
			</div>
			<div class="col-span-2 flex gap-4">
				<div class="w-1/2 relative">
					<Select 
						bind:value={filterStatus} 
						options={[
							{ value: '', label: 'Status: All', icon: '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-slate-400"><circle cx="12" cy="12" r="10"/></svg>' },
							{ value: 'ANSWERED', label: 'Answered', icon: '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-teal-500"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>' },
							{ value: 'NO ANSWER', label: 'No Answer', icon: '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-blue-500"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>' },
							{ value: 'BUSY', label: 'Busy', icon: '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-orange-500"><circle cx="12" cy="12" r="10"/><line x1="8" x2="16" y1="12" y2="12"/></svg>' },
							{ value: 'FAILED', label: 'Failed', icon: '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-red-500"><circle cx="12" cy="12" r="10"/><line x1="15" x2="9" y1="9" y2="15"/><line x1="9" x2="15" y1="9" y2="15"/></svg>' }
						]} 
					/>
				</div>
				<div class="w-1/2 flex gap-2">
					<button class="btn-secondary flex-1" onclick={() => {
						page = 1;
						filterSrc = '';
						filterDst = '';
						filterStatus = '';
						filterDateFrom = '';
						filterDateTo = '';
						loadCalls();
					}}>Clear</button>
					<button class="btn-primary flex-1" onclick={() => { page = 1; loadCalls(); }}>Search</button>
				</div>
			</div>
		</div>

		<SettingsModal bind:isOpen={isSettingsModalOpen} bind:dateFormat bind:itemsPerPage />

		{#if activeTab === 'records'}
			<!-- Table View -->
			<div class="card lg:flex-1 lg:flex lg:flex-col lg:min-h-0">
				<div class="table-container lg:flex-1 lg:overflow-y-auto">
					<table class="table-base">
						<thead>
							<tr>
								<th class="table-th sticky left-0 z-20 lg:z-30 !border-r-0 shadow-[inset_-1px_0_0_0_#e2e8f0] dark:shadow-[inset_-1px_0_0_0_#374151]">Date</th>
								<th class="table-th hidden sm:table-cell">Status</th>
								<th class="table-th">Source</th>
								<th class="table-th">Dest</th>
								<th class="table-th hidden xl:table-cell">Context</th>
								<th class="table-th hidden lg:table-cell">Wait</th>
								<th class="table-th">Talk</th>
								<th class="table-th hidden lg:table-cell">App</th>
								<th class="table-th hidden xl:table-cell">In Channel</th>
								<th class="table-th hidden xl:table-cell">Out Channel</th>
								<th class="table-th hidden xl:table-cell">IP</th>
								<th class="table-th lg:min-w-[180px]">Recording</th>
								<th class="table-th w-16">Notes</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100 dark:divide-[#374151]/50">
							{#if loading}
								<tr>
									<td colspan="14" class="px-3 py-8 text-center text-slate-500">
										<div class="flex items-center justify-center space-x-1.5">
											<div class="w-1.5 h-1.5 bg-indigo-600 rounded-full animate-bounce"></div>
											<div class="w-1.5 h-1.5 bg-indigo-600 rounded-full animate-bounce" style="animation-delay: 0.1s"></div>
											<div class="w-1.5 h-1.5 bg-indigo-600 rounded-full animate-bounce" style="animation-delay: 0.2s"></div>
										</div>
									</td>
								</tr>
							{:else if calls.length === 0}
								<tr>
									<td colspan="14" class="px-3 py-8 text-center text-slate-500 font-medium">No calls found matching your filters</td>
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
										<td class="table-td hidden sm:table-cell">
											<div class="flex justify-center items-center w-full" title={call.disposition}>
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
										</td>
										<td class="table-td">
											<div class="font-mono font-medium text-slate-900 dark:text-slate-100">{call.src}</div>
											{#if formatCallerId(call.clid, call.src)}
												<div class="text-[11px] text-slate-500 dark:text-slate-400 truncate max-w-[120px]" title={formatCallerId(call.clid, call.src)}>{formatCallerId(call.clid, call.src)}</div>
											{/if}
										</td>
										<td class="table-td font-mono font-medium text-slate-900 dark:text-slate-100">{call.dst}</td>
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
														class={`cursor-pointer flex items-center justify-center w-8 h-8 rounded-full shrink-0 transition-all active:scale-90 shadow-sm ${activeAudioCall?.id === call.id ? 'bg-gradient-to-r from-blue-600 to-teal-500 text-white border-0' : 'bg-transparent border border-blue-400/60 dark:border-blue-700 text-blue-500 dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-900/30 hover:border-blue-500 dark:hover:border-blue-500'}`} 
														onclick={() => { 
															if (activeAudioCall?.id === call.id) {
																globalAudioPlaying = !globalAudioPlaying;
															} else {
																activeAudioCall = call; 
																globalAudioPlaying = true;
															}
														}} 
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
										<td class="table-td">
											<div class="flex items-center justify-center">
												<CommentPopover bind:comment={call.comment} onsave={() => saveComment(call)} />
											</div>
										</td>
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
											<span class="flex items-center gap-1.5" title="Answered"><span class="w-1.5 h-1.5 rounded-full bg-teal-500 mb-[1px]"></span>Ans: {callSummary.answered_count}</span>
											<span class="flex items-center gap-1.5" title="No Answer"><span class="w-1.5 h-1.5 rounded-full bg-blue-500 mb-[1px]"></span>NoA: {callSummary.no_answer_count}</span>
											<span class="flex items-center gap-1.5" title="Busy"><span class="w-1.5 h-1.5 rounded-full bg-orange-500 mb-[1px]"></span>Bsy: {callSummary.busy_count}</span>
											<span class="flex items-center gap-1.5" title="Failed"><span class="w-1.5 h-1.5 rounded-full bg-red-500 mb-[1px]"></span>Fld: {callSummary.failed_count}</span>
										</div>
										<div class="h-5 flex items-end pb-[3px] mt-0.5">
											<div class="flex h-2 w-full rounded-full overflow-hidden bg-slate-200 dark:bg-slate-700 gap-[1px]">
												<div class="bg-teal-500 h-full transition-all" style={`width: ${(callSummary.answered_count / totalSummaryCalls) * 100}%`} title={`Answered: ${callSummary.answered_count}`}></div>
												<div class="bg-blue-500 h-full transition-all" style={`width: ${(callSummary.no_answer_count / totalSummaryCalls) * 100}%`} title={`No Answer: ${callSummary.no_answer_count}`}></div>
												<div class="bg-orange-500 h-full transition-all" style={`width: ${(callSummary.busy_count / totalSummaryCalls) * 100}%`} title={`Busy: ${callSummary.busy_count}`}></div>
												<div class="bg-red-500 h-full transition-all" style={`width: ${(callSummary.failed_count / totalSummaryCalls) * 100}%`} title={`Failed: ${callSummary.failed_count}`}></div>
											</div>
										</div>
									</div>

									<!-- Total Calls -->
									<div class="flex flex-col">
										<div class="h-4 flex items-center">
											<span class="text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500 leading-none">Total</span>
										</div>
										<div class="h-5 flex items-end mt-0.5">
											<span class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none">{totalSummaryCalls}</span>
										</div>
									</div>

									<!-- ASR -->
									<div class="flex flex-col">
										<div class="h-4 flex items-center">
											<span class="text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500 leading-none">ASR</span>
										</div>
										<div class="h-5 flex items-end mt-0.5">
											<span class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none">{asrPercentage}%</span>
										</div>
									</div>

									<!-- Talk Time -->
									<div class="hidden sm:flex flex-col">
										<div class="h-4 flex items-center">
											<span class="text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500 leading-none" title="Average / Total Talk Time">Avg / Total Time</span>
										</div>
										<div class="h-5 flex items-end mt-0.5 gap-1.5">
											<span class="text-sm font-semibold text-slate-800 dark:text-slate-200 leading-none">{formatTime(acdSeconds)}</span>
											<span class="text-sm text-slate-400 font-medium leading-none" title="Total Talk Time">/ {formatTime(callSummary.total_talk_time)}</span>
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
									class="bg-white dark:bg-[#09090b] border border-slate-200 dark:border-[#27272a] rounded-md pl-3 pr-2 py-1 text-sm font-semibold text-slate-800 dark:text-slate-200 hover:border-slate-300 dark:hover:border-[#3f3f46] focus:outline-none focus:ring-2 focus:ring-slate-200 dark:focus:ring-[#27272a] transition-all flex items-center justify-between gap-2 min-w-[65px]"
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
														page = 1; 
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
							{(page - 1) * itemsPerPage + 1}-{Math.min(page * itemsPerPage, totalCalls)} of {totalCalls}
						</div>
						
						<div class="flex gap-1.5">
							<button 
								class="btn-secondary w-8 h-8 !p-0 flex items-center justify-center disabled:opacity-30 disabled:cursor-not-allowed bg-white dark:bg-[#18181b] border-slate-200 dark:border-[#27272a] text-slate-500 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-100 hover:bg-slate-50" 
								disabled={page === 1}
								onclick={() => { if (page > 1) { page--; loadCalls(); } }}
								aria-label="Previous Page">
								<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>
							</button>
							<button 
								class="btn-secondary w-8 h-8 !p-0 flex items-center justify-center disabled:opacity-30 disabled:cursor-not-allowed bg-white dark:bg-[#18181b] border-slate-200 dark:border-[#27272a] text-slate-500 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-100 hover:bg-slate-50" 
								disabled={page * itemsPerPage >= totalCalls}
								onclick={() => { if (page * itemsPerPage < totalCalls) { page++; loadCalls(); } }}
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
			<Analytics params={currentParamsString} />
		{/if}
	</div>

	{#if activeAudioCall}
		<div class="fixed bottom-4 sm:bottom-6 left-1/2 -translate-x-1/2 z-[150] w-[calc(100%-2rem)] sm:w-auto min-w-[320px] max-w-lg bg-gradient-to-r from-blue-600 to-teal-500 dark:from-blue-950 dark:to-teal-950 border border-white/20 dark:border-white/5 rounded-2xl shadow-2xl shadow-blue-900/30 dark:shadow-black/60 p-3 sm:p-4 flex flex-col sm:flex-row items-center gap-4 transition-all animate-in slide-in-from-bottom-8 duration-300">
			<div class="flex flex-col flex-1 min-w-0 px-2 sm:px-0 w-full sm:w-auto pr-8 sm:pr-0">
				<div class="text-lg sm:text-xl font-extrabold text-white truncate flex items-center gap-2 drop-shadow-sm">
					<span class="tracking-tight">{activeAudioCall.src}</span>
					<svg class="w-4 h-4 text-white shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M14 5l7 7m0 0l-7 7m7-7H3"></path></svg>
					<span class="tracking-tight">{activeAudioCall.dst}</span>
				</div>
				<div class="text-sm text-white font-semibold mt-1 flex items-center gap-1.5 drop-shadow-sm">
					<svg class="w-3.5 h-3.5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"></path></svg>
					{formatDateTime(activeAudioCall.calldate).date} • {formatDateTime(activeAudioCall.calldate).time}
				</div>
			</div>
			
			<div class="w-full sm:w-64 shrink-0 mt-2 sm:mt-0">
				{#key activeAudioCall.id}
					<AudioPlayer src={`/api/audio/${encodeURIComponent(activeAudioCall.filename)}`} autoPlay={true} bind:playing={globalAudioPlaying} />
				{/key}
			</div>

			<button class="absolute top-2 right-2 sm:static sm:top-auto sm:right-auto w-8 h-8 flex items-center justify-center rounded-full text-white hover:bg-white/20 transition-colors drop-shadow-sm" onclick={() => activeAudioCall = null} aria-label="Close Player">
				<svg class="w-5 h-5 sm:w-4 sm:h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M6 18L18 6M6 6l12 12"></path></svg>
			</button>
		</div>
	{/if}
