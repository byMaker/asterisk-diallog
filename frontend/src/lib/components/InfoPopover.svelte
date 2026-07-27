<script lang="ts">
	import { onMount } from 'svelte';
	import Tooltip from './Tooltip.svelte';
	import { t } from '$lib/stores/i18n.svelte';

	let { call } = $props<{
		call: any;
	}>();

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

	// Format datetime string slightly cleaner for display if needed
	function fmtDate(d: string) {
		if (!d || d === '0001-01-01T00:00:00Z') return '-';
		return d.replace('T', ' ').replace('Z', '').replace('+00:00', '').substring(0, 19);
	}
</script>

<div class="relative inline-flex" bind:this={popoverRef}>
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<Tooltip text={t('technicalDetails')} position="bottom">
		<div 
			class="cursor-pointer flex items-center justify-center w-8 h-8 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-700/50 transition-colors text-slate-400 hover:text-slate-600 dark:hover:text-slate-300"
			onclick={toggle}
		>
			<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
				<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>
			</svg>
		</div>
	</Tooltip>

	{#if isOpen}
		<!-- Mobile Backdrop / Desktop Container -->
		<div class="fixed inset-0 z-[100] flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-sm sm:backdrop-blur-none sm:bg-transparent sm:p-0 sm:block sm:absolute sm:right-0 sm:top-full sm:mt-2 sm:inset-auto sm:z-[60] w-full sm:w-max sm:min-w-[320px] h-full sm:h-auto">
			
			<!-- Mobile Click-outside overlay (invisible) -->
			<!-- svelte-ignore a11y_click_events_have_key_events -->
			<!-- svelte-ignore a11y_no_static_element_interactions -->
			<div class="absolute inset-0 sm:hidden" onclick={() => isOpen = false}></div>

			<!-- Popover/Modal Content -->
			<div class="relative w-full max-w-sm sm:max-w-none bg-white dark:bg-[#1f2937] border border-slate-200 dark:border-[#374151] rounded-xl shadow-xl flex flex-col mx-auto overflow-hidden">
				<div class="flex justify-between items-center p-3 border-b border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-[#18202f]">
					<h3 class="text-sm font-semibold text-slate-900 dark:text-slate-100">{t('technicalDetails')}</h3>
					<button onclick={() => isOpen = false} aria-label={t('closePlayer')} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 p-1 rounded-lg transition-colors hover:bg-slate-200 dark:hover:bg-slate-700">
						<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
					</button>
				</div>
				<div class="p-0 max-h-[60vh] sm:max-h-80 overflow-y-auto">
					<table class="w-full text-xs text-left">
						<tbody class="divide-y divide-slate-100 dark:divide-slate-800/50">
							{#if call.start}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500 w-1/3">{t('techStart')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200 font-mono">{fmtDate(call.start)}</td></tr>{/if}
							{#if call.answer}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500 w-1/3">{t('techAnswer')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200 font-mono">{fmtDate(call.answer)}</td></tr>{/if}
							{#if call.end}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500 w-1/3">{t('techEnd')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200 font-mono">{fmtDate(call.end)}</td></tr>{/if}
							{#if call.channel}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500">{t('techChannel')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200 font-mono break-all">{call.channel}</td></tr>{/if}
							{#if call.dstchannel}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500">{t('techDstChannel')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200 font-mono break-all">{call.dstchannel}</td></tr>{/if}
							{#if call.uniqueid}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500">{t('techUniqueId')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200 font-mono">{call.uniqueid}</td></tr>{/if}
							{#if call.linkedid}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500">{t('techLinkedId')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200 font-mono">{call.linkedid}</td></tr>{/if}
							{#if call.accountcode}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500">{t('techAccountCode')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200">{call.accountcode}</td></tr>{/if}
							{#if call.peeraccount}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500">{t('techPeerAccount')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200">{call.peeraccount}</td></tr>{/if}
							{#if call.userfield}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500">{t('techUserfield')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200">{call.userfield}</td></tr>{/if}
							{#if call.realdst}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500">{t('techRealDst')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200 font-mono">{call.realdst}</td></tr>{/if}
							{#if call.remoteip}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500">{t('techRemoteIp')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200 font-mono">{call.remoteip}</td></tr>{/if}
							{#if call.did}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500">{t('techDid')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200 font-mono">{call.did}</td></tr>{/if}
							{#if call.filename && call.filename !== 'none'}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500">{t('techFilename')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200 font-mono break-all">{call.filename}</td></tr>{/if}
							{#if call.amaflags !== undefined}<tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50"><td class="py-2 px-3 font-medium text-slate-500">{t('techAmaFlags')}</td><td class="py-2 px-3 text-slate-900 dark:text-slate-200">{call.amaflags}</td></tr>{/if}
						</tbody>
					</table>
				</div>
			</div>
		</div>
	{/if}
</div>
