<script lang="ts">
	import { onMount } from 'svelte';

	let { comment = $bindable(''), onsave } = $props<{
		comment: string;
		onsave: () => void;
	}>();

	let isOpen = $state(false);
	let popoverRef = $state<HTMLDivElement | null>(null);
	let tempComment = $state(comment);

	function toggle() {
		isOpen = !isOpen;
		if (isOpen) {
			tempComment = comment;
		}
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

<div class="relative inline-flex" bind:this={popoverRef}>
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div 
		class="cursor-pointer flex items-center justify-center w-8 h-8 rounded-full hover:bg-slate-100 dark:hover:bg-slate-700/50 transition-colors {comment ? 'text-teal-600 dark:text-teal-400 bg-teal-50 dark:bg-teal-900/20' : 'text-slate-400 hover:text-slate-600 dark:hover:text-slate-300'}"
		onclick={toggle}
		title={comment ? comment : "Add a note..."}
	>
		<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M7.9 20A9 9 0 1 0 4 16.1L2 22Z"/>
		</svg>
	</div>

	{#if isOpen}
		<div class="absolute right-0 top-full mt-2 z-[60] w-64 bg-white dark:bg-[#1f2937] border border-slate-200 dark:border-[#374151] rounded-xl shadow-xl p-3 flex flex-col gap-2">
			<textarea 
				class="form-input text-sm resize-none h-20 w-full"
				placeholder="Write a comment..."
				bind:value={tempComment}
			></textarea>
			<div class="flex justify-end gap-3 mt-1 items-center">
				<button class="text-xs text-slate-500 hover:text-slate-700 dark:hover:text-slate-300 transition-colors font-medium cursor-pointer" onclick={() => isOpen = false}>Cancel</button>
				<button class="btn-primary py-1.5 px-4 text-xs cursor-pointer" onclick={save}>Save</button>
			</div>
		</div>
	{/if}
</div>
