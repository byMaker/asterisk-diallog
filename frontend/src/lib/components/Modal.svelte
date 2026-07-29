<script lang="ts">
	import type { Snippet } from 'svelte';
	import { fade, scale } from 'svelte/transition';
	import { t } from '$lib/stores/i18n.svelte';
	import { browser } from '$app/environment';
	
	let { isOpen = $bindable(false), title, children, overflowVisible = false, maxWidth = 'max-w-lg' }: { isOpen?: boolean, title?: string, children?: Snippet, overflowVisible?: boolean, maxWidth?: string } = $props();

	function close() {
		isOpen = false;
	}

	$effect(() => {
		if (!browser) return;
		if (isOpen) {
			const originalOverflow = document.body.style.overflow;
			document.body.style.overflow = 'hidden';
			return () => {
				document.body.style.overflow = originalOverflow;
			};
		}
	});

	function portal(node: HTMLElement) {
		if (!browser) return;
		document.body.appendChild(node);
		return {
			destroy() {
				if (node.parentNode) {
					node.parentNode.removeChild(node);
				}
			}
		};
	}
</script>

{#if isOpen}
	<div use:portal class="fixed inset-0 z-[999] flex items-center justify-center p-4 sm:p-6" role="dialog" aria-modal="true">
		<!-- Backdrop -->
		<!-- svelte-ignore a11y_click_events_have_key_events -->
		<!-- svelte-ignore a11y_no_static_element_interactions -->
		<div class="absolute inset-0 bg-slate-900/60 dark:bg-black/60 backdrop-blur-sm transition-opacity" onclick={close} aria-hidden="true"></div>
		
		<!-- Modal Content -->
		<div class={`relative w-full ${maxWidth} bg-white dark:bg-[#18181b] border border-slate-200 dark:border-[#27272a] rounded-2xl shadow-2xl z-10 flex flex-col max-h-full ${overflowVisible ? '!overflow-visible' : 'overflow-hidden'}`}>
			{#if title}
				<div class="flex items-center justify-between px-5 py-4 border-b border-slate-200 dark:border-[#374151]">
					<h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">{title}</h3>
					<button onclick={close} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 transition-colors bg-transparent border-0 p-1" aria-label={t('close')}>
						<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
					</button>
				</div>
			{/if}
			<div class={`p-5 ${overflowVisible ? 'overflow-visible' : 'overflow-y-auto'}`}>
				{@render children?.()}
			</div>
		</div>
	</div>
{/if}
