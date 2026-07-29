<script lang="ts">
	import { onMount } from 'svelte';
	import Tooltip from './Tooltip.svelte';
	import Modal from './Modal.svelte';
	import { t } from '$lib/stores/i18n.svelte';

	let { comment = $bindable(''), onsave } = $props<{
		comment: string;
		onsave: () => void;
	}>();

	let isOpen = $state(false);
	let popoverRef = $state<HTMLDivElement | null>(null);
	let tempComment = $state(comment);
	let popUpwards = $state(false);
	let innerWidth = $state(1024);

	function toggle() {
		if (!isOpen) {
			tempComment = comment;
			if (popoverRef) {
				const rect = popoverRef.getBoundingClientRect();
				// If within 250px of the bottom of the viewport, pop upwards instead
				popUpwards = rect.bottom > window.innerHeight - 250;
			}
		}
		isOpen = !isOpen;
	}

	function save() {
		comment = tempComment;
		isOpen = false;
		if (onsave) onsave();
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

<svelte:window bind:innerWidth />

<div class="relative inline-flex" bind:this={popoverRef}>
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	{#if comment}
		<Tooltip text={comment} position="top">
			<div 
				class="cursor-pointer flex items-center justify-center w-8 h-8 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-700/50 transition-colors text-teal-600 dark:text-teal-400 bg-teal-50 dark:bg-teal-900/20"
				onclick={toggle}
				aria-label={t('addNote')}
			>
				<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
					<path d="M7.9 20A9 9 0 1 0 4 16.1L2 22Z"/>
				</svg>
			</div>
		</Tooltip>
	{:else}
		<div 
			class="cursor-pointer flex items-center justify-center w-8 h-8 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-700/50 transition-colors text-slate-400 hover:text-slate-600 dark:hover:text-slate-300"
			onclick={toggle}
			aria-label={t('addNote')}
		>
			<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
				<path d="M7.9 20A9 9 0 1 0 4 16.1L2 22Z"/>
			</svg>
		</div>
	{/if}

	{#if isOpen}
		{#if innerWidth < 640}
			<Modal bind:isOpen title={t('addNote')}>
				<textarea 
					class="form-input text-sm resize-none h-24 w-full"
					placeholder={t('addNote')}
					bind:value={tempComment}
				></textarea>
				<div class="flex justify-end gap-3 mt-4 items-center">
					<button class="btn-primary py-2 px-5 text-sm cursor-pointer w-full" onclick={save}>{t('save')}</button>
				</div>
			</Modal>
		{:else}
			<!-- Desktop Popover -->
			<div class="absolute right-0 {popUpwards ? 'bottom-full mb-2' : 'top-full mt-2'} z-[60] w-64 bg-white dark:bg-[#1f2937] border border-slate-200 dark:border-[#374151] rounded-xl shadow-xl p-3 flex flex-col gap-2">
				<div class="flex justify-between items-center hidden mb-1">
					<h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">{t('addNote')}</h3>
					<button aria-label={t('close')} onclick={() => isOpen = false} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 p-1">
						<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
					</button>
				</div>
				<textarea 
					class="form-input text-sm resize-none h-20 w-full"
					placeholder={t('addNote')}
					bind:value={tempComment}
				></textarea>
				<div class="flex justify-end gap-3 mt-1 items-center">
					<button class="text-xs text-slate-500 hover:text-slate-700 dark:hover:text-slate-300 transition-colors font-medium cursor-pointer" onclick={() => isOpen = false}>{t('cancel')}</button>
					<button class="btn-primary py-1.5 px-4 text-xs cursor-pointer" onclick={save}>{t('save')}</button>
				</div>
			</div>
		{/if}
	{/if}
</div>
