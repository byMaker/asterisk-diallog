<script lang="ts">
	import Icon from '$lib/components/Icon.svelte';
	import { t } from '$lib/stores/i18n.svelte';
	import { onMount } from 'svelte';

	let { title, description }: {
		title: string;
		description: string;
	} = $props();

	let isOpen = $state(false);
	let popoverRef = $state<HTMLDivElement | null>(null);

	function toggle() {
		isOpen = !isOpen;
	}

	function handleClickOutside(event: MouseEvent) {
		if (isOpen && popoverRef && !popoverRef.contains(event.target as Node)) {
			isOpen = false;
		}
	}

	onMount(() => {
		document.addEventListener('mousedown', handleClickOutside);
		return () => document.removeEventListener('mousedown', handleClickOutside);
	});
</script>

<div class="relative inline-flex -mt-0.5" bind:this={popoverRef}>
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div 
		class="cursor-pointer flex items-center justify-center w-5 h-5 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 transition-colors text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200"
		onclick={toggle}
	>
		<Icon name="icon_46" class="w-3 h-3" />
	</div>

	{#if isOpen}
		<div class="fixed inset-0 z-[100] flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-sm sm:backdrop-blur-none sm:bg-transparent sm:p-0 sm:block sm:absolute sm:right-0 sm:top-full sm:mt-2 sm:inset-auto sm:z-[60] w-full sm:w-64 h-full sm:h-auto">
			<!-- svelte-ignore a11y_click_events_have_key_events -->
			<!-- svelte-ignore a11y_no_static_element_interactions -->
			<div class="absolute inset-0 sm:hidden" onclick={() => isOpen = false}></div>

			<div class="relative w-full max-w-sm sm:max-w-none bg-white dark:bg-[#1f2937] border border-slate-200 dark:border-[#374151] rounded-xl shadow-xl flex flex-col mx-auto overflow-hidden animate-in fade-in zoom-in-95 duration-200">
				<div class="flex justify-between items-center p-3 border-b border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-[#18202f]">
					<h3 class="text-sm font-semibold text-slate-900 dark:text-slate-100">{title}</h3>
					<button aria-label={t('close')} onclick={() => isOpen = false} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 p-1 rounded-lg transition-colors hover:bg-slate-200 dark:hover:bg-slate-700">
						<Icon name="icon_38" class="w-4 h-4" />
					</button>
				</div>
				<div class="p-4 text-sm text-slate-600 dark:text-slate-300 leading-relaxed">
					{description}
				</div>
			</div>
		</div>
	{/if}
</div>
