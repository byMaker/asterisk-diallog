<script lang="ts">
	import { fade } from 'svelte/transition';
	import { tooltipState } from '$lib/stores/tooltip.svelte';
	import { tick } from 'svelte';

	let top = $state(0);
	let left = $state(0);
	let tooltipRef = $state<HTMLDivElement | null>(null);

	$effect(() => {
		if (tooltipState.show && tooltipState.targetRect) {
			tick().then(() => {
				if (!tooltipRef) return;
				const tooltipRect = tooltipRef.getBoundingClientRect();
				const targetRect = tooltipState.targetRect!;
				
				const scrollY = window.scrollY || document.documentElement.scrollTop;
				const scrollX = window.scrollX || document.documentElement.scrollLeft;
				
				let calculatedLeft = targetRect.left + scrollX + targetRect.width / 2 - tooltipRect.width / 2;
				let calculatedTop = 0;

				if (tooltipState.position === 'top') {
					calculatedTop = targetRect.top + scrollY - tooltipRect.height - 8;
				} else if (tooltipState.position === 'bottom') {
					calculatedTop = targetRect.bottom + scrollY + 8;
				}

				calculatedLeft = Math.max(8, Math.min(calculatedLeft, window.innerWidth - tooltipRect.width - 8));
				
				top = calculatedTop;
				left = calculatedLeft;
			});
		}
	});
</script>


{#if tooltipState.show}
	<div
		bind:this={tooltipRef}
		class="fixed z-[9999] px-2.5 py-1.5 text-xs font-medium text-white bg-slate-800 dark:bg-slate-700 shadow-lg rounded-lg max-w-[280px] sm:max-w-sm pointer-events-none"
		style="top: {top}px; left: {left}px;"
		transition:fade={{ duration: 150 }}
	>
		<div 
			class={`absolute w-2 h-2 bg-slate-800 dark:bg-slate-700 rotate-45 left-1/2 -translate-x-1/2
				${tooltipState.position === 'top' ? 'bottom-[-4px]' : ''}
				${tooltipState.position === 'bottom' ? 'top-[-4px]' : ''}
			`}
		></div>
		<div class="relative text-center leading-relaxed break-words">
			{tooltipState.text}
		</div>
	</div>
{/if}


