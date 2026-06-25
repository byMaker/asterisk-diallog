<script lang="ts">
	import type { Snippet } from 'svelte';
	
	let { isOpen = $bindable(false), title, children }: { isOpen?: boolean, title?: string, children?: Snippet } = $props();

	function close() {
		isOpen = false;
	}
</script>

{#if isOpen}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4 sm:p-6" role="dialog" aria-modal="true">
		<!-- Backdrop -->
		<div class="absolute inset-0 bg-slate-900/60 dark:bg-black/60 backdrop-blur-sm transition-opacity" onclick={close}></div>
		
		<!-- Modal Content -->
		<div class="card relative w-full max-w-lg shadow-xl z-10 flex flex-col max-h-[90vh]">
			{#if title}
				<div class="flex items-center justify-between px-5 py-4 border-b border-slate-200 dark:border-[#374151]">
					<h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">{title}</h3>
					<button onclick={close} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 transition-colors bg-transparent border-0 p-1">
						<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
					</button>
				</div>
			{/if}
			<div class="p-5 overflow-y-auto">
				{@render children?.()}
			</div>
		</div>
	</div>
{/if}
