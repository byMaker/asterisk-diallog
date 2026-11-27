<script lang="ts">
	import Icon from '$lib/components/Icon.svelte';
	import { t } from '$lib/stores/i18n.svelte';
	let { value = $bindable(''), placeholder = '', class: className = '' }: {
		value?: string;
		placeholder?: string;
		class?: string;
	} = $props();
</script>

<div class="relative w-full group">
	<input type="text" class="{className} w-full pr-8" bind:value={value} {placeholder}>
	{#if value}
		<button type="button" tabindex="-1" aria-label="{t('clear')} {placeholder}" class="absolute right-2 top-1/2 -translate-y-1/2 opacity-0 group-hover:opacity-100 focus-visible:opacity-100 text-slate-400 hover:text-slate-600 dark:text-slate-500 dark:hover:text-slate-300 transition-opacity p-1" onclick={() => value = ''}>
			<Icon name="icon_23" class="w-4 h-4" />
		</button>
	{/if}
</div>
