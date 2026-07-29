<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { browser } from '$app/environment';
	import { fade } from 'svelte/transition';
	import { Chart, registerables } from 'chart.js';
	import zoomPlugin from 'chartjs-plugin-zoom';
	import type { CallRecord } from '$lib/types';
	import Select from '$lib/components/Select.svelte';
	import ChartInfo from '$lib/components/ChartInfo.svelte';
	import Tooltip from '$lib/components/Tooltip.svelte';
	import { t } from '$lib/stores/i18n.svelte';

	Chart.register(...registerables, zoomPlugin);

	let { params, refreshCounter = 0 } = $props<{ params: string, refreshCounter?: number }>();

	let loading = $state(true);
	let error = $state<string | null>(null);
	let statsResponse = $state<any>({});

	let stats = $derived(statsResponse.timeline || []);
	let topSources = $derived(statsResponse.top_sources || []);
	let topDestinations = $derived(statsResponse.top_destinations || []);
	let disposition = $derived(statsResponse.disposition || {answered: 0, no_answer: 0, busy: 0, failed: 0});

	let isZoomed = $state(false);
	let grouping = $state('day');
	let layoutMode = $state<'grid' | 'column'>(browser ? (localStorage.getItem('analytics_layoutMode') as 'grid'|'column' || 'grid') : 'grid');

	onMount(() => {
		const savedGrouping = localStorage.getItem('analytics_grouping');
		if (savedGrouping) grouping = savedGrouping;

		const savedLayoutMode = localStorage.getItem('analytics_layoutMode');
		if (savedLayoutMode === 'grid' || savedLayoutMode === 'column') layoutMode = savedLayoutMode;
	});

	$effect(() => {
		localStorage.setItem('analytics_grouping', grouping);
	});

	$effect(() => {
		localStorage.setItem('analytics_layoutMode', layoutMode);
	});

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
			if (!res.ok) throw new Error(t('errorLoadingData') + res.statusText);
			statsResponse = await res.json();
		} catch (err: any) {
			error = err.message;
		} finally {
			loading = false;
		}
	}

	function resetAllZooms() {
		volumeChart?.resetZoom();
		acdChart?.resetZoom();
		concurrentChart?.resetZoom();
		sourcesChart?.resetZoom();
		destinationsChart?.resetZoom();
		isZoomed = false;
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
				x: { grid: { color: gridColor }, ticks: { color: textColor, maxRotation: 90, autoSkip: true }, offset: true },
				y: { beginAtZero: true, grid: { color: gridColor }, ticks: { color: textColor } }
			},
			plugins: {
				legend: { 
					labels: { 
						color: textColor,
						useBorderRadius: true,
						borderRadius: 4,
						boxWidth: 16
					} 
				},
				zoom: {
					zoom: {
						wheel: { enabled: true },
						pinch: { enabled: true },
						mode: 'x' as const,
						onZoomComplete: () => { isZoomed = true; }
					},
					pan: {
						enabled: true,
						mode: 'x' as const,
						onPanComplete: () => { isZoomed = true; }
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
						{ label: t('answered'), data: stats.map((s: any) => s.answered_calls), backgroundColor: '#10b981', stack: 'Stack 0' },
						{ label: t('noAnswer'), data: stats.map((s: any) => s.no_answer_calls), backgroundColor: '#f59e0b', stack: 'Stack 0' },
						{ label: t('busy'), data: stats.map((s: any) => s.busy_calls), backgroundColor: '#3b82f6', stack: 'Stack 0' },
						{ label: t('failed'), data: stats.map((s: any) => s.failed_calls), backgroundColor: '#ef4444', stack: 'Stack 0' }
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
						label: t('avgTalkTime'),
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
					labels: [t('answered'), t('noAnswer'), t('busy'), t('failed')],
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
						label: t('totalCalls'),
						data: topSources.map((s: any) => s.count),
						backgroundColor: '#0ea5e9',
						borderRadius: 4,
						maxBarThickness: 40
					}]
				},
				options: { ...commonOptions, plugins: { ...commonOptions.plugins, zoom: { zoom: { wheel: { enabled: false }, pinch: { enabled: false } }, pan: { enabled: false } } } }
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
						label: t('totalCalls'),
						data: topDestinations.map((s: any) => s.count),
						backgroundColor: '#ec4899',
						borderRadius: 4,
						maxBarThickness: 40
					}]
				},
				options: { ...commonOptions, plugins: { ...commonOptions.plugins, zoom: { zoom: { wheel: { enabled: false }, pinch: { enabled: false } }, pan: { enabled: false } } } }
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
						label: t('peakConcurrentCalls'),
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

<div class="card mb-4 sm:mb-6 lg:mb-0 lg:flex-1 lg:flex lg:flex-col lg:min-h-0 relative" style="contain: content;">
	<!-- Top Controls Header -->
	<div class="p-4 sm:p-5 border-b border-slate-200 dark:border-[#27272a] shrink-0 bg-white/50 dark:bg-[#18181b]/50 backdrop-blur-sm z-10">
		<div class="flex flex-col lg:flex-row justify-between items-start lg:items-center gap-4 w-full">
		<div class="flex flex-wrap sm:flex-nowrap items-center gap-3 w-full lg:w-auto">
			<span class="text-xs text-slate-400 leading-snug">{t('zoomHint')}</span>
			{#if isZoomed}
				<div transition:fade={{duration: 200}}>
					<Tooltip text={t('resetZoomTooltip')} position="bottom">
						<button class="btn-ghost flex items-center gap-1.5 px-3 py-1.5 text-xs hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors font-medium shrink-0" onclick={resetAllZooms}>
							<svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M6 18L18 6M6 6l12 12"></path></svg>
							{t('resetZoomBtn')}
						</button>
					</Tooltip>
				</div>
			{/if}
		</div>
		
		<!-- Right side: Controls -->
		<div class="flex flex-wrap sm:flex-nowrap items-center gap-3 w-full lg:w-auto">
			<div class="flex items-center gap-2 max-w-full shrink-0 min-w-0">
				<span class="text-xs font-medium text-slate-500 dark:text-slate-400 hidden sm:inline-block">{t('groupingLabel')}</span>
				<div class="flex items-center bg-slate-100 dark:bg-slate-800 p-1 rounded-xl border border-slate-200 dark:border-slate-700 overflow-x-auto shrink-0 max-w-full">
					{#each ['hour', 'day', 'week', 'month', 'year'] as opt}
						<button 
							class={`px-3 py-1.5 text-xs rounded-lg transition-colors font-medium whitespace-nowrap ${grouping === opt ? 'bg-white dark:bg-slate-600 shadow-sm text-teal-600 dark:text-teal-400' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}`}
							onclick={() => grouping = opt}
						>
							{opt === 'hour' ? t('groupByHour') : opt === 'day' ? t('groupByDay') : opt === 'week' ? t('groupByWeek') : opt === 'month' ? t('groupByMonth') : t('groupByYear')}
						</button>
					{/each}
				</div>
			</div>
			<div class="flex bg-slate-100 dark:bg-[#1f1f22] p-1 rounded-lg">
				<Tooltip text={t('gridLayout')}>
					<button 
						class={`p-1.5 rounded-md transition-colors ${layoutMode === 'grid' ? 'bg-white dark:bg-[#27272a] shadow-sm text-teal-600 dark:text-teal-400' : 'text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200'}`}
						onclick={() => layoutMode = 'grid'}
						aria-label={t('gridLayout')}
					>
						<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2V6zM14 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2V6zM4 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2v-2zM14 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z"></path></svg>
					</button>
				</Tooltip>
				<Tooltip text={t('singleColumnLayout')} align="right">
					<button 
						class={`p-1.5 rounded-md transition-colors ${layoutMode === 'column' ? 'bg-white dark:bg-[#27272a] shadow-sm text-teal-600 dark:text-teal-400' : 'text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200'}`}
						onclick={() => layoutMode = 'column'}
						aria-label={t('singleColumnLayout')}
					>
						<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16"></path></svg>
					</button>
				</Tooltip>
			</div>
		</div>
		</div>
	</div>

	<!-- Scrollable Content Area -->
	<div class="flex-1 overflow-y-auto table-container bg-slate-50/30 dark:bg-transparent">
		<div class="p-4 sm:p-6">
			{#if error}
		<div class="text-red-600 dark:text-red-400 text-sm p-4 bg-red-50 dark:bg-[#2e1919] rounded-lg border border-red-200 dark:border-red-800/50">{error}</div>
	{:else if loading}
		<div class="flex flex-col gap-8">
			<!-- Top row Skeleton -->
			<div class={`grid grid-cols-1 ${layoutMode === 'grid' ? 'lg:grid-cols-3' : ''} gap-6`}>
				<div class={`${layoutMode === 'grid' ? 'h-80 lg:col-span-2' : 'h-[500px]'} border border-slate-200 dark:border-[#27272a] rounded-lg bg-slate-100 dark:bg-[#18181b] shadow-sm animate-pulse`}></div>
				<div class={`${layoutMode === 'grid' ? 'h-80' : 'h-[400px]'} border border-slate-200 dark:border-[#27272a] rounded-lg bg-slate-100 dark:bg-[#18181b] shadow-sm animate-pulse`}></div>
			</div>
			
			<!-- Bottom rows Skeleton -->
			<div class={`grid grid-cols-1 ${layoutMode === 'grid' ? 'lg:grid-cols-2' : ''} gap-6`}>
				<div class={`${layoutMode === 'grid' ? 'h-80' : 'h-[500px]'} border border-slate-200 dark:border-[#27272a] rounded-lg bg-slate-100 dark:bg-[#18181b] shadow-sm animate-pulse`}></div>
				<div class={`${layoutMode === 'grid' ? 'h-80' : 'h-[500px]'} border border-slate-200 dark:border-[#27272a] rounded-lg bg-slate-100 dark:bg-[#18181b] shadow-sm animate-pulse`}></div>
				<div class={`${layoutMode === 'grid' ? 'h-80' : 'h-[500px]'} border border-slate-200 dark:border-[#27272a] rounded-lg bg-slate-100 dark:bg-[#18181b] shadow-sm animate-pulse`}></div>
				<div class={`${layoutMode === 'grid' ? 'h-80' : 'h-[500px]'} border border-slate-200 dark:border-[#27272a] rounded-lg bg-slate-100 dark:bg-[#18181b] shadow-sm animate-pulse`}></div>
			</div>
		</div>
	{:else if stats.length === 0}
		<div class="text-slate-500 dark:text-slate-400 text-center py-12">{t('noDataAvailable')}</div>
	{:else if stats.length > 0}
		<div class="flex flex-col gap-8">
			<!-- Top row: Volume and Doughnut -->
			<div class={`grid grid-cols-1 ${layoutMode === 'grid' ? 'lg:grid-cols-3' : ''} gap-6`}>
				<div class={`${layoutMode === 'grid' ? 'h-80 lg:col-span-2' : 'h-[500px]'} border border-slate-200 dark:border-[#374151] rounded-lg p-4 bg-white dark:bg-[#18181b] shadow-sm`}>
					<div class="flex items-center gap-2 mb-2">
						<h3 class="text-sm font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wide">{t('callVolumeAndSuccess')}</h3>
						<ChartInfo title={t('callVolumeAndSuccess')} description={t('infoVolume')} />
					</div>
					<div class="h-[calc(100%-2rem)]"><canvas class="cursor-grab active:cursor-grabbing" bind:this={volumeChartCanvas}></canvas></div>
				</div>
				<div class={`${layoutMode === 'grid' ? 'h-80' : 'h-[500px]'} border border-slate-200 dark:border-[#374151] rounded-lg p-4 bg-white dark:bg-[#18181b] shadow-sm`}>
					<div class="flex items-center gap-2 mb-2">
						<h3 class="text-sm font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wide">{t('overallDispositions')}</h3>
						<ChartInfo title={t('overallDispositions')} description={t('infoDispo')} />
					</div>
					<div class="h-[calc(100%-2rem)]"><canvas bind:this={dispositionChartCanvas}></canvas></div>
				</div>
			</div>

			<!-- Middle row: Line Charts (ACD and Concurrent) -->
			<div class={`grid grid-cols-1 ${layoutMode === 'grid' ? 'lg:grid-cols-2' : ''} gap-6`}>
				<div class={`${layoutMode === 'grid' ? 'h-72' : 'h-[400px]'} border border-slate-200 dark:border-[#374151] rounded-lg p-4 bg-white dark:bg-[#18181b] shadow-sm`}>
					<div class="flex items-center gap-2 mb-2">
						<h3 class="text-sm font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wide">{t('averageCallDuration')}</h3>
						<ChartInfo title={t('averageCallDuration')} description={t('infoAcd')} />
					</div>
					<div class="h-[calc(100%-2rem)]"><canvas class="cursor-grab active:cursor-grabbing" bind:this={acdChartCanvas}></canvas></div>
				</div>
				<div class={`${layoutMode === 'grid' ? 'h-72' : 'h-[400px]'} border border-slate-200 dark:border-[#374151] rounded-lg p-4 bg-white dark:bg-[#18181b] shadow-sm`}>
					<div class="flex items-center gap-2 mb-2">
						<h3 class="text-sm font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wide">{t('peakConcurrentCalls')}</h3>
						<ChartInfo title={t('peakConcurrentCalls')} description={t('infoConcurrent')} />
					</div>
					<div class="h-[calc(100%-2rem)]"><canvas class="cursor-grab active:cursor-grabbing" bind:this={concurrentChartCanvas}></canvas></div>
				</div>
			</div>

			<!-- Bottom row: Top 10s -->
			<div class={`grid grid-cols-1 ${layoutMode === 'grid' ? 'lg:grid-cols-2' : ''} gap-6`}>
				<div class={`${layoutMode === 'grid' ? 'h-[400px]' : 'h-[500px]'} border border-slate-200 dark:border-[#374151] rounded-lg p-4 bg-white dark:bg-[#18181b] shadow-sm`}>
					<div class="flex items-center gap-2 mb-2">
						<h3 class="text-sm font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wide">{t('topActiveExtensions')}</h3>
						<ChartInfo title={t('topActiveExtensions')} description={t('infoSources')} />
					</div>
					<div class="h-[calc(100%-2rem)]"><canvas bind:this={sourcesChartCanvas}></canvas></div>
				</div>
				<div class={`${layoutMode === 'grid' ? 'h-[400px]' : 'h-[500px]'} border border-slate-200 dark:border-[#374151] rounded-lg p-4 bg-white dark:bg-[#18181b] shadow-sm`}>
					<div class="flex items-center gap-2 mb-2">
						<h3 class="text-sm font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wide">{t('topMostDialed')}</h3>
						<ChartInfo title={t('topMostDialed')} description={t('infoDest')} />
					</div>
					<div class="h-[calc(100%-2rem)]"><canvas bind:this={destinationsChartCanvas}></canvas></div>
				</div>
			</div>
		</div>
		{/if}
		</div>
	</div>
</div>
