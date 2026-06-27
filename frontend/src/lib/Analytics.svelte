<script lang="ts">
	import { onMount, tick } from 'svelte';
	import Chart from 'chart.js/auto';
	import Select from '$lib/Select.svelte';
	import ChartInfo from '$lib/ChartInfo.svelte';

	let { params, refreshCounter = 0 } = $props<{ params: string, refreshCounter?: number }>();

	let loading = $state(true);
	let error = $state<string | null>(null);
	let statsResponse = $state<any>({});

	let stats = $derived(statsResponse.timeline || []);
	let topSources = $derived(statsResponse.top_sources || []);
	let topDestinations = $derived(statsResponse.top_destinations || []);
	let disposition = $derived(statsResponse.disposition || {answered: 0, no_answer: 0, busy: 0, failed: 0});

	let grouping = $state('day');
	let layoutMode = $state<'grid' | 'column'>('grid');

	let volumeChartCanvas: HTMLCanvasElement | undefined = $state();
	let acdChartCanvas: HTMLCanvasElement | undefined = $state();
	let dispositionChartCanvas: HTMLCanvasElement | undefined = $state();
	let sourcesChartCanvas: HTMLCanvasElement | undefined = $state();
	let destinationsChartCanvas: HTMLCanvasElement | undefined = $state();
	let concurrentChartCanvas: HTMLCanvasElement | undefined = $state();

	let volumeChart: Chart | undefined;
	let acdChart: Chart | undefined;
	let dispositionChart: Chart | undefined;
	let sourcesChart: Chart | undefined;
	let destinationsChart: Chart | undefined;
	let concurrentChart: Chart | undefined;

	async function loadStats() {
		try {
			loading = true;
			const res = await fetch(`/api/reports/stats?${params}&grouping=${grouping}`);
			if (!res.ok) throw new Error('Failed to load stats');
			statsResponse = await res.json();
		} catch (err: any) {
			error = err.message;
		} finally {
			loading = false;
		}
	}

	function updateCharts() {
		if (!statsResponse || stats.length === 0) return;

		const isDark = document.documentElement.classList.contains('dark');
		const textColor = isDark ? '#9ca3af' : '#64748b'; // slate-400 : slate-500
		const gridColor = isDark ? '#374151' : '#e2e8f0'; // slate-700 : slate-200

		const commonOptions = {
			responsive: true, 
			maintainAspectRatio: false,
			color: textColor,
			scales: {
				x: { grid: { color: gridColor }, ticks: { color: textColor, maxRotation: 90, autoSkip: true } },
				y: { grid: { color: gridColor }, ticks: { color: textColor } }
			},
			plugins: {
				legend: { 
					labels: { 
						color: textColor,
						useBorderRadius: true,
						borderRadius: 4,
						boxWidth: 16
					} 
				}
			}
		};

		// 1. Call Volume (Stacked Bar)
		if (volumeChartCanvas) {
			if (volumeChart) volumeChart.destroy();
			volumeChart = new Chart(volumeChartCanvas, {
				type: 'bar',
				data: {
					labels: stats.map((s: any) => s.group_label),
					datasets: [
						{ label: 'Answered', data: stats.map((s: any) => s.answered_calls), backgroundColor: '#10b981', stack: 'Stack 0' },
						{ label: 'No Answer', data: stats.map((s: any) => s.no_answer_calls), backgroundColor: '#f59e0b', stack: 'Stack 0' },
						{ label: 'Busy', data: stats.map((s: any) => s.busy_calls), backgroundColor: '#3b82f6', stack: 'Stack 0' },
						{ label: 'Failed', data: stats.map((s: any) => s.failed_calls), backgroundColor: '#ef4444', stack: 'Stack 0' }
					]
				},
				options: { ...commonOptions, plugins: { ...commonOptions.plugins, tooltip: { mode: 'index', intersect: false } } }
			});
		}

		// 2. Average Call Duration (ACD)
		if (acdChartCanvas) {
			if (acdChart) acdChart.destroy();
			acdChart = new Chart(acdChartCanvas, {
				type: 'line',
				data: {
					labels: stats.map((s: any) => s.group_label),
					datasets: [{
						label: 'Average Talk Time (sec)',
						data: stats.map((s: any) => s.answered_calls > 0 ? Math.round(s.total_billsec / s.answered_calls) : 0),
						borderColor: '#8b5cf6',
						backgroundColor: 'rgba(139, 92, 246, 0.1)',
						fill: true,
						tension: 0.3
					}]
				},
				options: commonOptions
			});
		}

		// 3. Dispositions Doughnut
		if (dispositionChartCanvas) {
			if (dispositionChart) dispositionChart.destroy();
			dispositionChart = new Chart(dispositionChartCanvas, {
				type: 'doughnut',
				data: {
					labels: ['Answered', 'No Answer', 'Busy', 'Failed'],
					datasets: [{
						data: [disposition.answered, disposition.no_answer, disposition.busy, disposition.failed],
						backgroundColor: ['#10b981', '#f59e0b', '#3b82f6', '#ef4444'],
						borderWidth: 0
					}]
				},
				options: { 
					responsive: true, 
					maintainAspectRatio: false,
					color: textColor,
					plugins: { 
						legend: { 
							position: 'right', 
							labels: { 
								color: textColor,
								useBorderRadius: true,
								borderRadius: 4,
								boxWidth: 16
							} 
						} 
					}
				}
			});
		}

		// 4. Top Sources
		if (sourcesChartCanvas) {
			if (sourcesChart) sourcesChart.destroy();
			sourcesChart = new Chart(sourcesChartCanvas, {
				type: 'bar',
				data: {
					labels: topSources.map((s: any) => s.name || 'Unknown'),
					datasets: [{
						label: 'Total Calls',
						data: topSources.map((s: any) => s.count),
						backgroundColor: '#0ea5e9',
						borderRadius: 4
					}]
				},
				options: commonOptions
			});
		}

		// 5. Top Destinations
		if (destinationsChartCanvas) {
			if (destinationsChart) destinationsChart.destroy();
			destinationsChart = new Chart(destinationsChartCanvas, {
				type: 'bar',
				data: {
					labels: topDestinations.map((s: any) => s.name || 'Unknown'),
					datasets: [{
						label: 'Total Calls',
						data: topDestinations.map((s: any) => s.count),
						backgroundColor: '#ec4899',
						borderRadius: 4
					}]
				},
				options: commonOptions
			});
		}

		// 6. Peak Concurrent Calls
		if (concurrentChartCanvas) {
			if (concurrentChart) concurrentChart.destroy();
			concurrentChart = new Chart(concurrentChartCanvas, {
				type: 'line',
				data: {
					labels: stats.map((s: any) => s.group_label),
					datasets: [{
						label: 'Peak Concurrent Calls',
						data: stats.map((s: any) => s.max_concurrent),
						borderColor: '#f43f5e',
						backgroundColor: 'rgba(244, 63, 94, 0.1)',
						fill: true,
						stepped: true
					}]
				},
				options: commonOptions
			});
		}
	}

	$effect(() => {
		const currentParams = params;
		const currentGrouping = grouping;
		const trigger = refreshCounter;
		if (currentParams !== undefined) {
			loadStats();
		}
	});

	$effect(() => {
		if (!loading && !error && stats.length > 0) {
			updateCharts();
		}
	});
</script>

<div class="pb-4">
	<div class="card p-5 overflow-visible mx-2 sm:mx-0">
	<div class="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 sm:gap-0 mb-6">
		<h2 class="text-lg font-semibold text-slate-900 dark:text-slate-100">Analytics Dashboard</h2>
		<div class="flex items-center gap-3">
			<div class="flex items-center bg-slate-100 dark:bg-slate-800 p-1 rounded-xl border border-slate-200 dark:border-slate-700">
				<button 
					class={`p-1.5 rounded-lg transition-colors ${layoutMode === 'grid' ? 'bg-white dark:bg-slate-600 shadow-sm text-teal-600 dark:text-teal-400' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}`}
					onclick={() => layoutMode = 'grid'}
					title="Grid Layout"
				>
					<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2V6zM14 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2V6zM4 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2v-2zM14 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z"></path></svg>
				</button>
				<button 
					class={`p-1.5 rounded-lg transition-colors ${layoutMode === 'column' ? 'bg-white dark:bg-slate-600 shadow-sm text-teal-600 dark:text-teal-400' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}`}
					onclick={() => layoutMode = 'column'}
					title="Single Column Layout"
				>
					<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16"></path></svg>
				</button>
			</div>
			<div class="form-group mb-0 w-[150px] relative">
				<Select 
					bind:value={grouping}
					options={[
						{ value: 'day', label: 'Group by Day' },
						{ value: 'hour', label: 'Group by Hour' }
					]}
				/>
			</div>
		</div>
	</div>

	{#if error}
		<div class="text-red-600 dark:text-red-400 text-sm p-4 bg-red-50 dark:bg-[#2e1919] rounded-lg border border-red-200 dark:border-red-800/50">{error}</div>
	{:else if stats.length === 0 && !loading}
		<div class="text-slate-500 dark:text-slate-400 text-center py-12">No data available for the selected filters.</div>
	{:else if stats.length > 0}
		<div class="flex flex-col gap-8">
			<!-- Top row: Volume and Doughnut -->
			<div class={`grid grid-cols-1 ${layoutMode === 'grid' ? 'lg:grid-cols-3' : ''} gap-6`}>
				<div class={`${layoutMode === 'grid' ? 'h-80 lg:col-span-2' : 'h-[500px]'} border border-slate-200 dark:border-[#374151] rounded-lg p-4 bg-white dark:bg-[#18181b] shadow-sm`}>
					<div class="flex items-center gap-2 mb-2">
						<h3 class="text-sm font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wide">Call Volume & Success</h3>
						<ChartInfo title="Call Volume & Success" description="Shows the total number of calls grouped by hour or day. Colors indicate call status: Answered (Green), No Answer (Yellow), Busy (Blue), and Failed (Red). Useful for spotting understaffing or connection issues." />
					</div>
					<div class="h-[calc(100%-2rem)]"><canvas bind:this={volumeChartCanvas}></canvas></div>
				</div>
				<div class={`${layoutMode === 'grid' ? 'h-80' : 'h-[500px]'} border border-slate-200 dark:border-[#374151] rounded-lg p-4 bg-white dark:bg-[#18181b] shadow-sm`}>
					<div class="flex items-center gap-2 mb-2">
						<h3 class="text-sm font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wide">Overall Dispositions</h3>
						<ChartInfo title="Overall Dispositions" description="Displays the exact ratio of all call statuses over the selected timeframe. A quick way to determine your Answer Seizure Ratio (ASR) and overall PBX health." />
					</div>
					<div class="h-[calc(100%-2rem)]"><canvas bind:this={dispositionChartCanvas}></canvas></div>
				</div>
			</div>

			<!-- Middle row: Line Charts (ACD and Concurrent) -->
			<div class={`grid grid-cols-1 ${layoutMode === 'grid' ? 'lg:grid-cols-2' : ''} gap-6`}>
				<div class={`${layoutMode === 'grid' ? 'h-72' : 'h-[400px]'} border border-slate-200 dark:border-[#374151] rounded-lg p-4 bg-white dark:bg-[#18181b] shadow-sm`}>
					<div class="flex items-center gap-2 mb-2">
						<h3 class="text-sm font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wide">Average Call Duration (ACD)</h3>
						<ChartInfo title="Average Call Duration (ACD)" description="Shows the average talk time of Answered calls. A sudden drop might indicate dropped calls or bad connections, while a steady increase might indicate longer support times." />
					</div>
					<div class="h-[calc(100%-2rem)]"><canvas bind:this={acdChartCanvas}></canvas></div>
				</div>
				<div class={`${layoutMode === 'grid' ? 'h-72' : 'h-[400px]'} border border-slate-200 dark:border-[#374151] rounded-lg p-4 bg-white dark:bg-[#18181b] shadow-sm`}>
					<div class="flex items-center gap-2 mb-2">
						<h3 class="text-sm font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wide">Peak Concurrent Calls</h3>
						<ChartInfo title="Peak Concurrent Calls" description="Indicates the maximum number of simultaneous calls that were active at the same time. Crucial for capacity planning and preventing SIP trunk limits from rejecting calls." />
					</div>
					<div class="h-[calc(100%-2rem)]"><canvas bind:this={concurrentChartCanvas}></canvas></div>
				</div>
			</div>

			<!-- Bottom row: Top 10s -->
			<div class={`grid grid-cols-1 ${layoutMode === 'grid' ? 'lg:grid-cols-2' : ''} gap-6`}>
				<div class={`${layoutMode === 'grid' ? 'h-[400px]' : 'h-[500px]'} border border-slate-200 dark:border-[#374151] rounded-lg p-4 bg-white dark:bg-[#18181b] shadow-sm`}>
					<div class="flex items-center gap-2 mb-2">
						<h3 class="text-sm font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wide">Top 10 Active Extensions (Sources)</h3>
						<ChartInfo title="Top Active Extensions" description="Identifies the most active callers (extensions or external numbers) by total volume of calls made." />
					</div>
					<div class="h-[calc(100%-2rem)]"><canvas bind:this={sourcesChartCanvas}></canvas></div>
				</div>
				<div class={`${layoutMode === 'grid' ? 'h-[400px]' : 'h-[500px]'} border border-slate-200 dark:border-[#374151] rounded-lg p-4 bg-white dark:bg-[#18181b] shadow-sm`}>
					<div class="flex items-center gap-2 mb-2">
						<h3 class="text-sm font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wide">Top 10 Most Dialed (Destinations)</h3>
						<ChartInfo title="Top Most Dialed" description="Identifies the most frequently dialed destinations. This could be popular external numbers or highly active inbound queues." />
					</div>
					<div class="h-[calc(100%-2rem)]"><canvas bind:this={destinationsChartCanvas}></canvas></div>
				</div>
			</div>
		</div>
	{/if}
	</div>

	<!-- Global Loading Overlay for Analytics -->
	{#if loading}
		<div class="fixed inset-0 z-[200] flex items-center justify-center bg-slate-50/50 dark:bg-[#09090b]/50 backdrop-blur-[2px]">
			<div class="bg-white dark:bg-[#18181b] p-4 rounded-2xl shadow-xl border border-slate-200 dark:border-[#27272a] flex items-center justify-center">
				<div class="animate-spin rounded-full h-8 w-8 border-b-2 border-teal-600 dark:border-teal-500"></div>
			</div>
		</div>
	{/if}
</div>
