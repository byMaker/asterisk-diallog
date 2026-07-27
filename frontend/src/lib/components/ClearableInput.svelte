<script lang="ts">
	let { value = $bindable(''), placeholder = '', class: className = '' } = $props<{
		value?: string;
		placeholder?: string;
		class?: string;
	}>();
</script>

<div class="relative w-full group">
	<input type="text" class="{className} w-full pr-8" bind:value={value} {placeholder}>
	{#if value}
		<button type="button" tabindex="-1" aria-label="Clear {placeholder}" class="absolute right-2 top-1/2 -translate-y-1/2 opacity-0 group-hover:opacity-100 focus-visible:opacity-100 text-slate-400 hover:text-slate-600 dark:text-slate-500 dark:hover:text-slate-300 transition-opacity p-1" onclick={() => value = ''}>
			<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/></svg>
		</button>
	{/if}
</div>
