<script lang="ts">
	import { onMount } from 'svelte';
	import Analytics from '$lib/Analytics.svelte';

	let calls = $state<any[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);

	let activeTab = $state('records');

	// Filters
	let filterSrc = $state('');
	let filterDst = $state('');
	let filterStatus = $state('');
	let filterDateFrom = $state('');
	let filterDateTo = $state('');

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
		} catch (err: any) {
			alert('Error saving comment: ' + err.message);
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
		loadCalls();
	});
</script>

<div class="min-h-screen bg-slate-50 text-slate-900 font-sans p-2 sm:p-4">
	<div class="max-w-[98%] mx-auto space-y-4">
		<!-- Header & Actions -->
		<header class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-2">
			<div>
				<h1 class="text-xl font-bold tracking-tight text-slate-900">Asterisk Diallog</h1>
			</div>
			<div class="flex gap-2 w-full sm:w-auto">
				<a href={`/api/reports/csv?${currentParamsString}`} target="_blank" class="flex-1 sm:flex-none px-3 py-1.5 text-xs bg-emerald-600 text-white font-medium rounded shadow-sm hover:bg-emerald-700 hover:shadow transition-all active:scale-95 text-center flex items-center justify-center gap-1">
					<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-download"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" x2="12" y1="15" y2="3"/></svg>
					Export CSV
				</a>
				<button class="flex-1 sm:flex-none px-3 py-1.5 text-xs bg-indigo-600 text-white font-medium rounded shadow-sm hover:bg-indigo-700 hover:shadow transition-all active:scale-95 flex items-center justify-center gap-1" onclick={loadCalls}>
					<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-refresh-cw"><path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/></svg>
					Refresh Data
				</button>
			</div>
		</header>

		{#if error}
			<div class="p-3 bg-red-50 border border-red-200 text-red-800 rounded-lg shadow-sm text-sm">{error}</div>
		{/if}

		<!-- Filters -->
		<div class="bg-white p-3 rounded-lg shadow-sm border border-slate-200 flex flex-wrap gap-3 items-end">
			<div class="flex-1 min-w-[120px]">
				<label class="block text-[10px] font-semibold text-slate-500 uppercase tracking-wide mb-1">Source</label>
				<input type="text" class="w-full border-slate-300 rounded text-xs focus:ring-indigo-500 focus:border-indigo-500 py-1 px-2" bind:value={filterSrc} placeholder="Any...">
			</div>
			<div class="flex-1 min-w-[120px]">
				<label class="block text-[10px] font-semibold text-slate-500 uppercase tracking-wide mb-1">Destination</label>
				<input type="text" class="w-full border-slate-300 rounded text-xs focus:ring-indigo-500 focus:border-indigo-500 py-1 px-2" bind:value={filterDst} placeholder="Any...">
			</div>
			<div class="flex-1 min-w-[120px]">
				<label class="block text-[10px] font-semibold text-slate-500 uppercase tracking-wide mb-1">Status</label>
				<select class="w-full border-slate-300 rounded text-xs focus:ring-indigo-500 focus:border-indigo-500 py-1 px-2" bind:value={filterStatus}>
					<option value="">All</option>
					<option value="ANSWERED">Answered</option>
					<option value="NO ANSWER">No Answer</option>
					<option value="BUSY">Busy</option>
					<option value="FAILED">Failed</option>
				</select>
			</div>
			<div class="flex-1 min-w-[150px]">
				<label class="block text-[10px] font-semibold text-slate-500 uppercase tracking-wide mb-1">From Date</label>
				<input type="datetime-local" class="w-full border-slate-300 rounded text-xs focus:ring-indigo-500 focus:border-indigo-500 py-1 px-2" bind:value={filterDateFrom}>
			</div>
			<div class="flex-1 min-w-[150px]">
				<label class="block text-[10px] font-semibold text-slate-500 uppercase tracking-wide mb-1">To Date</label>
				<input type="datetime-local" class="w-full border-slate-300 rounded text-xs focus:ring-indigo-500 focus:border-indigo-500 py-1 px-2" bind:value={filterDateTo}>
			</div>
			<div class="flex gap-2 w-full sm:w-auto mt-1 sm:mt-0">
				<button class="flex-1 sm:flex-none px-3 py-1.5 bg-slate-100 text-slate-700 text-xs font-medium rounded hover:bg-slate-200 transition-colors" onclick={clearFilters}>
					Clear
				</button>
				<button class="flex-1 sm:flex-none px-4 py-1.5 bg-slate-900 text-white text-xs font-medium rounded shadow-sm hover:bg-slate-800 transition-colors" onclick={loadCalls}>
					Search
				</button>
			</div>
		</div>

		<!-- Tabs Navigation -->
		<div class="flex border-b border-slate-200 mt-4">
			<button class={`px-4 py-2 text-sm font-medium border-b-2 transition-colors ${activeTab === 'records' ? 'border-indigo-600 text-indigo-600' : 'border-transparent text-slate-500 hover:text-slate-700'}`} onclick={() => activeTab = 'records'}>
				Records
			</button>
			<button class={`px-4 py-2 text-sm font-medium border-b-2 transition-colors ${activeTab === 'analytics' ? 'border-indigo-600 text-indigo-600' : 'border-transparent text-slate-500 hover:text-slate-700'}`} onclick={() => activeTab = 'analytics'}>
				Analytics & Graphs
			</button>
		</div>

		{#if activeTab === 'records'}
			<!-- Table View -->
			<div class="bg-white rounded-lg shadow-sm border border-slate-200 overflow-hidden">
				<div class="overflow-x-auto">
					<table class="w-full text-xs text-left whitespace-nowrap">
						<thead class="text-[10px] text-slate-500 bg-slate-50/80 uppercase font-semibold border-b border-slate-200">
							<tr>
								<th class="px-3 py-2 align-bottom border-r border-slate-200" rowspan="2">Date</th>
								<th class="px-3 py-2 align-bottom border-r border-slate-200" rowspan="2">Status</th>
								<th class="px-3 py-2 align-bottom border-r border-slate-200" rowspan="2">Source</th>
								<th class="px-3 py-2 align-bottom border-r border-slate-200" rowspan="2">Destination</th>
								<th class="px-3 py-2 text-center border-b border-slate-200 border-r border-slate-200" colspan="2">Duration</th>
								<th class="px-3 py-2 align-bottom border-r border-slate-200" rowspan="2">App</th>
								<th class="px-3 py-2 align-bottom border-r border-slate-200" rowspan="2">In Channel</th>
								<th class="px-3 py-2 align-bottom border-r border-slate-200" rowspan="2">Out Channel</th>
								<th class="px-3 py-2 align-bottom min-w-[180px] border-r border-slate-200" rowspan="2">Recording</th>
								<th class="px-3 py-2 align-bottom w-full min-w-[200px]" rowspan="2">Comment</th>
							</tr>
							<tr>
								<th class="px-3 py-2 text-center border-r border-slate-200">Wait</th>
								<th class="px-3 py-2 text-center border-r border-slate-200">Talk</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100">
							{#if loading}
								<tr>
									<td colspan="11" class="px-3 py-8 text-center text-slate-500">
										<div class="flex items-center justify-center space-x-1.5">
											<div class="w-1.5 h-1.5 bg-indigo-600 rounded-full animate-bounce"></div>
											<div class="w-1.5 h-1.5 bg-indigo-600 rounded-full animate-bounce" style="animation-delay: 0.1s"></div>
											<div class="w-1.5 h-1.5 bg-indigo-600 rounded-full animate-bounce" style="animation-delay: 0.2s"></div>
										</div>
									</td>
								</tr>
							{:else if calls.length === 0}
								<tr>
									<td colspan="11" class="px-3 py-8 text-center text-slate-500 font-medium">No calls found matching your filters</td>
								</tr>
							{:else}
								{#each calls as call (call.id)}
									<tr class="hover:bg-slate-50/80 transition-colors group">
										<td class="px-3 py-1.5 text-slate-700">{new Date(call.calldate).toLocaleString()}</td>
										<td class="px-3 py-1.5">
											{#if call.disposition === 'ANSWERED'}
												<div class="flex items-center gap-1 text-[11px] font-medium text-emerald-600">
													<div class="w-1.5 h-1.5 rounded-full bg-emerald-500"></div> Answered
												</div>
											{:else if call.disposition === 'NO ANSWER'}
												<div class="flex items-center gap-1 text-[11px] font-medium text-amber-600">
													<div class="w-1.5 h-1.5 rounded-full bg-amber-500"></div> No Answer
												</div>
											{:else}
												<div class="flex items-center gap-1 text-[11px] font-medium text-rose-600">
													<div class="w-1.5 h-1.5 rounded-full bg-rose-500"></div> {call.disposition}
												</div>
											{/if}
										</td>
										<td class="px-3 py-1.5 text-slate-700 font-mono text-[11px]">{call.src}</td>
										<td class="px-3 py-1.5 text-slate-700 font-mono text-[11px]">{call.dst}</td>
										
										<td class="px-3 py-1.5 text-center text-slate-600">{formatTime(Math.max(0, call.duration - call.billsec))}</td>
										<td class="px-3 py-1.5 text-center text-slate-600">{formatTime(call.billsec)}</td>
										
										<td class="px-3 py-1.5 text-slate-500 text-[10px]">{call.lastapp}</td>
										<td class="px-3 py-1.5 text-slate-500 text-[10px]">{formatChannel(call.channel)}</td>
										<td class="px-3 py-1.5 text-slate-500 text-[10px]">{formatChannel(call.dstchannel)}</td>
										
										<td class="px-3 py-1.5">
											{#if call.filename && call.filename !== 'none'}
												<audio controls class="h-6 w-full opacity-60 group-hover:opacity-100 transition-opacity" preload="none">
													<source src={`/api/audio/${encodeURIComponent(call.filename)}`} type="audio/mpeg">
												</audio>
											{:else}
												<div class="flex items-center justify-center text-slate-300">
													<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-ban"><circle cx="12" cy="12" r="10"/><path d="m4.9 4.9 14.2 14.2"/></svg>
												</div>
											{/if}
										</td>
										<td class="px-3 py-1.5">
											<input 
												type="text" 
												class="w-full border-0 bg-transparent py-0.5 px-0 text-slate-900 placeholder:text-slate-400 focus:ring-0 text-xs transition-all focus:border-b focus:border-indigo-600 focus:bg-white focus:px-1 focus:-mx-1"
												bind:value={call.comment}
												placeholder="Add a note..."
												onblur={() => saveComment(call)}
												onkeydown={(e) => e.key === 'Enter' && saveComment(call)}
											/>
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
</div>
