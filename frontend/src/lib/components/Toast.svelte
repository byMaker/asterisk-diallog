<script lang="ts">
	import Icon from '$lib/components/Icon.svelte';
	import { getToasts, removeToast } from '../stores/toast.svelte.js';
	import { t } from '$lib/stores/i18n.svelte';
	import { flip } from 'svelte/animate';
	import { fade, fly } from 'svelte/transition';

	let toasts = $derived(getToasts());
</script>

<div class="fixed bottom-4 left-4 right-4 sm:left-auto sm:right-4 z-[9999] flex flex-col items-center sm:items-end gap-2 pointer-events-none">
	{#each toasts as toast (toast.id)}
		<div
			animate:flip={{ duration: 200 }}
			in:fly={{ y: 20, duration: 200 }}
			out:fade={{ duration: 150 }}
			class="pointer-events-auto flex items-start sm:items-center gap-3 px-4 py-3 rounded-xl shadow-lg border text-sm font-medium w-full sm:w-auto max-w-full sm:max-w-md {toast.type === 'success' ? 'bg-teal-50 text-teal-900 border-teal-200 dark:bg-[#1a2b29] dark:text-teal-400 dark:border-teal-800/50' : toast.type === 'error' ? 'bg-red-50 text-red-900 border-red-200 dark:bg-[#2e1919] dark:text-red-400 dark:border-red-800/50' : 'bg-white text-slate-900 border-slate-200 dark:bg-[#1f2937] dark:text-slate-200 dark:border-[#374151]'}"
		>
			<div class="shrink-0 mt-0.5 sm:mt-0">
				{#if toast.type === 'success'}
					<Icon name="icon_65" class="w-5 h-5 text-teal-500" />
				{:else if toast.type === 'error'}
					<Icon name="icon_38" class="w-5 h-5 text-red-500" />
				{:else}
					<Icon name="icon_66" class="w-5 h-5 text-blue-500" />
				{/if}
			</div>
			<div class="flex-1 break-words overflow-hidden">{toast.message}</div>
			<button onclick={() => removeToast(toast.id)} class="ml-2 shrink-0 opacity-60 hover:opacity-100 transition-opacity" aria-label={t('closeToast')}>
				<Icon name="icon_38" class="w-4 h-4" />
			</button>
		</div>
	{/each}
</div>
