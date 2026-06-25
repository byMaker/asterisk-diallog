<script lang="ts">
	import { onMount } from 'svelte';
	import { browser } from '$app/environment';
	import Analytics from '$lib/Analytics.svelte';
	import Select from '$lib/Select.svelte';
	import DateTimePicker from '$lib/DateTimePicker.svelte';
	import AudioPlayer from '$lib/AudioPlayer.svelte';
	import CommentPopover from '$lib/CommentPopover.svelte';

	let calls = $state<any[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);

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
		return params.toString();
	}

	let currentParamsString = $derived(buildParams());

	async function loadCalls() {
		try {
			loading = true;
			const res = await fetch('/api/calls?' + buildParams());
			if (!res.ok) throw new Error('Failed to load calls');
			calls = await res.json();
		} catch (err: any) {
			error = err.message;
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
		const m = Math.floor(seconds / 60).toString().padStart(2, '0');
		const s = (seconds % 60).toString().padStart(2, '0');
		return `${m}:${s}`;
	}

	function formatChannel(channel: string) {
		if (!channel) return '';
		return channel.split('-')[0];
	}

	onMount(() => {
		const savedFormat = localStorage.getItem('dateFormat');
		if (savedFormat) dateFormat = savedFormat;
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
</script>

	<div class="max-w-[98%] mx-auto space-y-4">
		<!-- Header & Actions -->
		<header class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-2 relative">
			<div>
				<h1 class="text-xl font-bold tracking-tight text-slate-900">Asterisk Diallog</h1>
			</div>
			<div class="flex gap-2 w-full sm:w-auto items-center">
				<a href={`/api/reports/csv?${currentParamsString}`} target="_blank" class="btn-secondary">
					<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" x2="12" y1="15" y2="3"/></svg>
					Export CSV
				</a>
				<button class="btn-primary" onclick={loadCalls}>
					<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/></svg>
					Refresh Data
				</button>
				<a href="/settings" class="btn-ghost w-9 h-9 flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors p-0" title="Settings">
					<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"/><circle cx="12" cy="12" r="3"/></svg>
				</a>
			</div>
		</header>

		{#if error}
			<div class="p-3 bg-red-50 border border-red-200 text-red-800 rounded-lg shadow-sm text-sm">{error}</div>
		{/if}

		<!-- Filters -->
		<div class="card p-4 flex flex-wrap gap-4 items-center overflow-visible">
			<div class="form-group">
				<input type="text" class="form-input" bind:value={filterSrc} placeholder="Source...">
			</div>
			<div class="form-group">
				<input type="text" class="form-input" bind:value={filterDst} placeholder="Destination...">
			</div>
			<div class="form-group relative">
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
			<div class="form-group min-w-[150px] relative">
				<DateTimePicker class="form-input text-slate-500 w-full pl-3 pr-10" bind:value={filterDateFrom} placeholder="From Date" />
			</div>
			<div class="form-group min-w-[150px] relative">
				<DateTimePicker class="form-input text-slate-500 w-full pl-3 pr-10" bind:value={filterDateTo} placeholder="To Date" />
			</div>
			<div class="flex gap-2 w-full sm:w-auto mt-2 sm:mt-0">
				<button class="btn-secondary" onclick={() => {
					filterExten = '';
					filterStatus = '';
					filterDateFrom = defaultFrom;
					filterDateTo = defaultTo;
				}}>Clear</button>
				<button class="btn-primary" onclick={loadCalls}>Search</button>
			</div>
		</div>

		<!-- Tabs Navigation -->
		<div class="flex p-1 space-x-1 bg-slate-100 dark:bg-[#1a2234] rounded-lg w-max mt-4 mb-2 shadow-inner border border-slate-200 dark:border-[#374151]">
			<button class={`px-4 py-1.5 text-sm font-medium rounded-md transition-all ${activeTab === 'records' ? 'bg-white dark:bg-[#374151] text-teal-700 dark:text-teal-400 shadow-sm border border-slate-200/50 dark:border-[#475569]/50' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 hover:bg-slate-200/50 dark:hover:bg-[#252f43]'}`} onclick={() => activeTab = 'records'}>
				Records
			</button>
			<button class={`px-4 py-1.5 text-sm font-medium rounded-md transition-all ${activeTab === 'analytics' ? 'bg-white dark:bg-[#374151] text-teal-700 dark:text-teal-400 shadow-sm border border-slate-200/50 dark:border-[#475569]/50' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 hover:bg-slate-200/50 dark:hover:bg-[#252f43]'}`} onclick={() => activeTab = 'analytics'}>
				Analytics & Graphs
			</button>
		</div>

		{#if activeTab === 'records'}
			<!-- Table View -->
			<div class="card">
				<div class="table-container">
					<table class="table-base">
						<thead>
							<tr>
								<th class="table-th sticky left-0 z-20 !border-r-0 shadow-[inset_-1px_0_0_0_#e2e8f0] dark:shadow-[inset_-1px_0_0_0_#374151]">Date</th>
								<th class="table-th">Status</th>
								<th class="table-th">Source</th>
								<th class="table-th">Destination</th>
								<th class="table-th">CallerID</th>
								<th class="table-th">Context</th>
								<th class="table-th">Wait</th>
								<th class="table-th">Talk</th>
								<th class="table-th">App</th>
								<th class="table-th">In Channel</th>
								<th class="table-th">Out Channel</th>
								<th class="table-th">IP</th>
								<th class="table-th min-w-[180px]">Recording</th>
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
									<tr class="table-row group">
										<td class="table-td sticky left-0 z-10 bg-white dark:bg-[#1f2937] group-hover:bg-slate-50/80 dark:group-hover:bg-[#252f43] !border-r-0 shadow-[inset_-1px_0_0_0_#e2e8f0] dark:shadow-[inset_-1px_0_0_0_rgba(55,65,81,1)] transition-colors">
											<div class="font-bold text-slate-900 dark:text-white">{dt.date}</div>
											<div class="text-slate-700 dark:text-slate-300 text-[11px] font-medium">{dt.time}</div>
										</td>
										<td class="table-td">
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
										<td class="table-td font-mono font-medium text-[11px] text-slate-900 dark:text-slate-100">{call.src}</td>
										<td class="table-td font-mono font-medium text-[11px] text-slate-900 dark:text-slate-100">{call.dst}</td>
										<td class="table-td font-mono font-medium text-[11px] text-slate-900 dark:text-slate-100">{call.clid}</td>
										<td class="table-td font-medium text-slate-800 dark:text-slate-200 text-[10px]">{call.dcontext}</td>
										
										<td class="table-td text-slate-900 dark:text-slate-100 font-medium">{formatTime(Math.max(0, call.duration - call.billsec))}</td>
										<td class="table-td text-slate-900 dark:text-slate-100 font-medium">{formatTime(call.billsec)}</td>
										
										<td class="table-td font-medium text-slate-800 dark:text-slate-200 text-[10px]">{call.lastapp}</td>
										<td class="table-td font-medium text-slate-800 dark:text-slate-200 text-[10px]">{formatChannel(call.channel)}</td>
										<td class="table-td font-medium text-slate-800 dark:text-slate-200 text-[10px]">{formatChannel(call.dstchannel)}</td>
										<td class="table-td font-medium text-slate-800 dark:text-slate-200 text-[10px]">{call.remoteip || '-'}</td>
										
										<td class="table-td">
											{#if call.filename && call.filename !== 'none'}
												<AudioPlayer src={`/api/audio/${encodeURIComponent(call.filename)}`} />
											{:else}
												<div class="flex items-center justify-center text-slate-300 dark:text-slate-600">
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
			</div>
		{:else}
			<!-- Analytics View -->
			<Analytics params={currentParamsString} />
		{/if}
	</div>
