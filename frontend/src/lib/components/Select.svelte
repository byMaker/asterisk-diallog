<script lang="ts">
	import Icon from '$lib/components/Icon.svelte';
	import { onMount } from 'svelte';
	import Modal from './Modal.svelte';
	import { t } from '$lib/stores/i18n.svelte';

	let {
		value = $bindable(''),
		options = [],
		class: className = '',
		title = undefined,
		multiple = false
	}: {
		value?: string;
		options: { value: string; label: string; icon?: string; iconName?: string; iconClass?: string }[];
		class?: string;
		title?: string;
		multiple?: boolean;
	} = $props();

	let isOpen = $state(false);
	let containerRef = $state<HTMLDivElement | null>(null);
	let innerWidth = $state(1024);

	let selectedValues = $derived(multiple ? value.split(',').filter(Boolean) : [value]);
	let selectedOption = $derived(options.find((o: any) => o.value === value));
	let selectedOptions = $derived(options.filter((o: any) => selectedValues.includes(o.value)));

	function toggle() {
		isOpen = !isOpen;
	}

	function select(v: string) {
		if (multiple) {
			if (v === '') {
				value = '';
			} else {
				let vals = value.split(',').filter(Boolean);
				if (vals.includes(v)) {
					vals = vals.filter(x => x !== v);
				} else {
					vals.push(v);
				}
				value = vals.join(',');
			}
		} else {
			value = v;
			isOpen = false;
		}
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
			{#if multiple && value !== ''}
				<span class="block truncate">{selectedOptions.filter(o => o.value !== '').map(o => o.label).join(', ')}</span>
			{:else}
				{#if selectedOption?.iconName}
					<span class="mr-2 flex items-center shrink-0">
						<Icon name={selectedOption.iconName} class={selectedOption.iconClass} />
					</span>
				{:else if selectedOption?.icon}
					<span class="mr-2 flex items-center shrink-0">
						{@html selectedOption.icon}
					</span>
				{/if}
				<span class="block truncate">{selectedOption?.label.replace('Status: ', '') || t('selectOption')}</span>
			{/if}
		</div>
		<Icon name="icon_53" class="h-4 w-4 shrink-0 text-slate-400 dark:text-slate-500 transition-transform duration-200 {isOpen ? 'rotate-180' : ''}" />
	</button>

	{#if isOpen}
		{#if innerWidth < 640}
			<Modal bind:isOpen title={title || t('selectOption') || 'Select'} overflowVisible={false}>
				<ul class="flex flex-col gap-1 p-0 -mx-3 -mb-3" role="listbox">
					{#each options as option (option.value)}
						<!-- svelte-ignore a11y_click_events_have_key_events -->
						<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
						<li
							class="relative flex items-center cursor-pointer select-none py-3 px-3 rounded-lg hover:bg-slate-50 dark:hover:bg-[#374151] text-slate-900 dark:text-slate-100 {(multiple ? (value === '' && option.value === '') || selectedValues.includes(option.value) : value === option.value) ? 'bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400 font-medium' : ''}"
							role="option"
							aria-selected={multiple ? (value === '' && option.value === '') || selectedValues.includes(option.value) : value === option.value}
							onclick={() => select(option.value)}
						>
							{#if option.iconName}
								<span class="mr-3 flex items-center shrink-0">
									<Icon name={option.iconName} class={option.iconClass} />
								</span>
							{:else if option.icon}
								<span class="mr-3 flex items-center shrink-0">
									{@html option.icon}
								</span>
							{/if}
							<span class="block truncate">{option.label}</span>
							{#if multiple ? (value === '' && option.value === '') || selectedValues.includes(option.value) : value === option.value}
								<span class="absolute inset-y-0 right-0 flex items-center pr-3 text-teal-600 dark:text-teal-400">
									<Icon name="icon_54" class="h-5 w-5" />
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
						class="relative flex items-center cursor-pointer select-none py-2 px-3 hover:bg-slate-50 dark:hover:bg-[#374151] text-slate-900 dark:text-slate-100 {(multiple ? (value === '' && option.value === '') || selectedValues.includes(option.value) : value === option.value) ? 'bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-400 font-medium' : ''}"
						role="option"
						aria-selected={multiple ? (value === '' && option.value === '') || selectedValues.includes(option.value) : value === option.value}
						onclick={() => select(option.value)}
					>
						{#if option.iconName}
							<span class="mr-2 flex items-center shrink-0">
								<Icon name={option.iconName} class={option.iconClass} />
							</span>
						{:else if option.icon}
							<span class="mr-2 flex items-center shrink-0">
								{@html option.icon}
							</span>
						{/if}
						<span class="block truncate">{option.label}</span>
						{#if multiple ? (value === '' && option.value === '') || selectedValues.includes(option.value) : value === option.value}
							<span class="absolute inset-y-0 right-0 flex items-center pr-3 text-teal-600 dark:text-teal-400">
								<Icon name="icon_54" class="h-4 w-4" />
							</span>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</div>
