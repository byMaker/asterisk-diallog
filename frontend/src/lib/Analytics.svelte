<script lang="ts">
	import { onMount, tick } from 'svelte';
	import Chart from 'chart.js/auto';
	import Select from '$lib/Select.svelte';

	let { params } = $props<{ params: string }>();

	let loading = $state(true);
	let error = $state<string | null>(null);
	let stats = $state<any[]>([]);

	let grouping = $state('day');

	let volumeChartCanvas: HTMLCanvasElement | undefined = $state();
	let minutesChartCanvas: HTMLCanvasElement | undefined = $state();
	let concurrentChartCanvas: HTMLCanvasElement | undefined = $state();

	let volumeChart: Chart | undefined;
	let minutesChart: Chart | undefined;
	let concurrentChart: Chart | undefined;

	async function loadStats() {
		try {
			loading = true;
			const res = await fetch(`/api/reports/stats?${params}&grouping=${grouping}`);
			if (!res.ok) throw new Error('Failed to load stats');
			stats = await res.json();
		} catch (err: any) {
			error = err.message;
		} finally {
			loading = false;
		}
	}

	function updateCharts() {
		if (!stats || stats.length === 0) return;
		if (!volumeChartCanvas || !minutesChartCanvas || !concurrentChartCanvas) return;

		const labels = stats.map(s => s.group_label);
		const callsData = stats.map(s => s.total_calls);
		const minutesData = stats.map(s => Math.round(s.total_billsec / 60)); // Convert to minutes
		const concurrentData = stats.map(s => s.max_concurrent);

		// Volume Chart
		if (volumeChart) volumeChart.destroy();
		volumeChart = new Chart(volumeChartCanvas, {
			type: 'bar',
			data: {
				labels,
				datasets: [{
					label: 'Total Calls',
					data: callsData,
					backgroundColor: 'rgba(79, 70, 229, 0.8)',
					borderRadius: 4
				}]
			},
			options: { responsive: true, maintainAspectRatio: false }
		});

		// Minutes Chart
		if (minutesChart) minutesChart.destroy();
		minutesChart = new Chart(minutesChartCanvas, {
			type: 'line',
			data: {
				labels,
				datasets: [{
					label: 'Billable Minutes',
					data: minutesData,
					borderColor: 'rgba(16, 185, 129, 1)',
					backgroundColor: 'rgba(16, 185, 129, 0.1)',
					fill: true,
					tension: 0.3
				}]
			},
			options: { responsive: true, maintainAspectRatio: false }
		});

		// Concurrent Calls Chart
		if (concurrentChart) concurrentChart.destroy();
		concurrentChart = new Chart(concurrentChartCanvas, {
			type: 'line',
			data: {
				labels,
				datasets: [{
					label: 'Peak Concurrent Calls',
					data: concurrentData,
					borderColor: 'rgba(244, 63, 94, 1)',
					backgroundColor: 'rgba(244, 63, 94, 0.1)',
					fill: true,
					stepped: true
				}]
			},
			options: { responsive: true, maintainAspectRatio: false }
		});
	}

	$effect(() => {
		// When params or grouping changes, reload stats
		const currentParams = params;
		const currentGrouping = grouping;
		if (currentParams !== undefined) {
			loadStats();
		}
	});

	$effect(() => {
		// When loading finishes and canvas elements are bound, draw charts
		if (!loading && !error && stats.length > 0 && volumeChartCanvas && minutesChartCanvas && concurrentChartCanvas) {
			updateCharts();
		}
	});
</script>

<div class="card p-5 overflow-visible">
	<div class="flex justify-between items-center mb-6 border-b border-slate-200 dark:border-[#374151] pb-4">
		<h2 class="text-lg font-semibold text-slate-900 dark:text-slate-100">Analytics Dashboard</h2>
		<div class="form-group mb-0 max-w-[200px] relative">
			<Select 
				bind:value={grouping}
				options={[
					{ value: 'day', label: 'Group by Day' },
					{ value: 'hour', label: 'Group by Hour' }
				]}
			/>
		</div>
	</div>

	{#if loading}
		<div class="py-12 flex justify-center">
			<div class="animate-spin rounded-full h-8 w-8 border-b-2 border-teal-600 dark:border-teal-500"></div>
		</div>
	{:else if error}
		<div class="text-red-600 dark:text-red-400 text-sm p-4 bg-red-50 dark:bg-[#2e1919] rounded border border-red-200 dark:border-red-800/50">{error}</div>
	{:else if stats.length === 0}
		<div class="text-slate-500 dark:text-slate-400 text-center py-12">No data available for the selected filters.</div>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
			<!-- Call Volume -->
			<div class="h-72 border border-slate-200 dark:border-[#374151] rounded-lg p-3">
				<canvas bind:this={volumeChartCanvas}></canvas>
			</div>
			
			<!-- Minute Usage -->
			<div class="h-72 border border-slate-200 dark:border-[#374151] rounded-lg p-3">
				<canvas bind:this={minutesChartCanvas}></canvas>
			</div>

			<!-- Concurrent Calls -->
			<div class="h-72 border border-slate-200 dark:border-[#374151] rounded-lg p-3 md:col-span-2">
				<canvas bind:this={concurrentChartCanvas}></canvas>
			</div>
		</div>
	{/if}
</div>
