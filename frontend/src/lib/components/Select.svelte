<script lang="ts">
	import { onMount } from 'svelte';
	import Modal from './Modal.svelte';
	import { t } from '$lib/stores/i18n.svelte';

	let {
		value = $bindable(''),
		options = [],
		class: className = '',
		title = undefined
	} = $props<{
		value?: string;
		options: { value: string; label: string; icon?: string }[];
		class?: string;
		title?: string;
	}>();

	let isOpen = $state(false);
	let containerRef = $state<HTMLDivElement | null>(null);
	let innerWidth = $state(1024);

	let selectedOption = $derived(options.find((o: any) => o.value === value));

	function toggle() {
		isOpen = !isOpen;
	}

	function select(v: string) {
		value = v;
		isOpen = false;
	}

	function handleClickOutside(event: MouseEvent) {
		if (isOpen && containerRef && !containerRef.contains(event.target as Node)) {
			isOpen = false;
		}
	}

	onMount(() => {
		document.addEventListener('click', handleClickOutside);
		return () => document.removeEventListener('click', handleClickOutside);
	});
</script>

<svelte:window bind:innerWidth />

<div class="relative w-full" bind:this={containerRef}>
	<button
		type="button"
		class={`form-input text-left flex justify-between items-center cursor-pointer ${className}`}
		onclick={toggle}
		aria-haspopup="listbox"
		aria-expanded={isOpen}
	>
		<div class="flex items-center min-w-0 truncate {value === '' && !options.find((o: any) => o.value === '') ? 'text-slate-400 dark:text-slate-500' : ''}">
			{#if selectedOption?.icon}
				<span class="mr-2 flex items-center shrink-0">
					{@html selectedOption.icon}
				</span>
			{/if}
			<span class="block truncate">{selectedOption?.label.replace('Status: ', '') || 'Select...'}</span>
		</div>
		<svg 
			class="h-4 w-4 shrink-0 text-slate-400 dark:text-slate-500 transition-transform duration-200 {isOpen ? 'rotate-180' : ''}" 
			xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"
		>
			<path d="M6 8l4 4 4-4" />
		</svg>
	</button>

	{#if isOpen}
		{#if innerWidth < 640}
			<Modal bind:isOpen title={title || t('selectOption') || 'Select'} overflowVisible={false}>
				<ul class="flex flex-col gap-1 p-0 -mx-3 -mb-3" role="listbox">
					{#each options as option (option.value)}
						<!-- svelte-ignore a11y_click_events_have_key_events -->
						<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
						<li
							class="relative flex items-center cursor-pointer select-none py-3 px-3 rounded-lg hover:bg-slate-50 dark:hover:bg-[#374151] text-slate-900 dark:text-slate-100 {value === option.value ? 'bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400 font-medium' : ''}"
							role="option"
							aria-selected={value === option.value}
							onclick={() => select(option.value)}
						>
							{#if option.icon}
								<span class="mr-3 flex items-center shrink-0">
									{@html option.icon}
								</span>
							{/if}
							<span class="block truncate">{option.label}</span>
							{#if value === option.value}
								<span class="absolute inset-y-0 right-0 flex items-center pr-3 text-teal-600 dark:text-teal-400">
									<svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
										<path fill-rule="evenodd" d="M16.704 4.153a.75.75 0 01.143 1.052l-8 10.5a.75.75 0 01-1.127.075l-4.5-4.5a.75.75 0 011.06-1.06l3.894 3.893 7.48-9.817a.75.75 0 011.05-.143z" clip-rule="evenodd" />
									</svg>
								</span>
							{/if}
						</li>
					{/each}
				</ul>
			</Modal>
		{:else}
			<ul
				class="absolute z-50 mt-1 max-h-60 min-w-full overflow-auto rounded-lg bg-white dark:bg-[#1f2937] py-1 text-sm shadow-lg ring-1 ring-slate-200 dark:ring-slate-700 focus:outline-none"
				role="listbox"
			>
				{#each options as option (option.value)}
					<!-- svelte-ignore a11y_click_events_have_key_events -->
					<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
					<li
						class="relative flex items-center cursor-pointer select-none py-2 pl-3 pr-9 hover:bg-slate-50 dark:hover:bg-[#374151] text-slate-900 dark:text-slate-100 {value === option.value ? 'bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400 font-medium' : ''}"
						role="option"
						aria-selected={value === option.value}
						onclick={() => select(option.value)}
					>
						{#if option.icon}
							<span class="mr-2 flex items-center shrink-0">
								{@html option.icon}
							</span>
						{/if}
						<span class="block truncate">{option.label}</span>
						{#if value === option.value}
							<span class="absolute inset-y-0 right-0 flex items-center pr-3 text-teal-600 dark:text-teal-400">
								<svg class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
									<path fill-rule="evenodd" d="M16.704 4.153a.75.75 0 01.143 1.052l-8 10.5a.75.75 0 01-1.127.075l-4.5-4.5a.75.75 0 011.06-1.06l3.894 3.893 7.48-9.817a.75.75 0 011.05-.143z" clip-rule="evenodd" />
								</svg>
							</span>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</div>
