<script lang="ts">
	import Icon from '$lib/components/Icon.svelte';
	import { t } from '$lib/stores/i18n.svelte';
	import AudioPlayer from '$lib/components/AudioPlayer.svelte';
	import { tooltip } from '$lib/actions/tooltip';
	import { settings } from '$lib/stores/settings.svelte';
	import { store } from '$lib/stores/calls.svelte';

	let { 
		activeAudioCall = $bindable<any | null>(null), 
		globalAudioPlaying = $bindable(false), 
		formattedDate = '', 
		formattedTime = '' 
	}: {
		activeAudioCall?: any | null;
		globalAudioPlaying?: boolean;
		formattedDate?: string;
		formattedTime?: string;
	} = $props();

	let transcriptContainer: HTMLDivElement | null = $state(null);
	let currentTime = $state(0);
	let duration = $state(0);
	let autoScroll = $state(true);
	let lastScrollUpdateTime = 0;

	$effect(() => {
		if (globalAudioPlaying) {
			autoScroll = true;
		}
	});

	$effect(() => {
		if (transcriptContainer && autoScroll && duration > 0) {
			const isNearEnd = duration - currentTime < 0.2;
			const shouldUpdate = Math.abs(currentTime - lastScrollUpdateTime) > 3.0 || currentTime === 0 || (isNearEnd && duration - lastScrollUpdateTime > 0.5);

			if (shouldUpdate) {
				lastScrollUpdateTime = currentTime;
				const progress = isNearEnd ? 1.0 : currentTime / duration;
				const maxScroll = transcriptContainer.scrollHeight - transcriptContainer.clientHeight;
				if (maxScroll > 0) {
					transcriptContainer.scrollTo({
						top: progress * maxScroll,
						behavior: 'smooth'
					});
				}
			}
		}
	});

	function handleManualScroll() {
		autoScroll = false;
	}
</script>

{#if activeAudioCall}
	<div class="fixed bottom-4 sm:bottom-6 left-1/2 -translate-x-1/2 z-[150] w-[calc(100%-2rem)] sm:w-max max-w-[calc(100%-2rem)] lg:max-w-3xl min-w-[320px]">
		
		<div class="w-full relative bg-gradient-to-r from-blue-600 to-teal-500 dark:from-blue-950 dark:to-teal-950 border border-white/20 dark:border-white/5 rounded-2xl shadow-[0_0_40px_rgba(0,113,213,0.25)] dark:shadow-[0_0_50px_rgba(0,0,0,0.6)] flex flex-col transition-all animate-in slide-in-from-bottom-8 duration-300">
			
			{#if settings.enableSTT && store.showTranscript && activeAudioCall.transcript}
				<div class="absolute bottom-[calc(100%+0.75rem)] left-0 w-full bg-blue-700 dark:bg-[#0B1120] border border-white/20 dark:border-white/5 rounded-2xl shadow-2xl dark:shadow-[0_0_50px_rgba(0,0,0,0.6)] flex flex-col transition-all animate-in slide-in-from-bottom-4 duration-300">
					<!-- svelte-ignore a11y_no_static_element_interactions -->
					<div 
						bind:this={transcriptContainer}
						onwheel={handleManualScroll}
						ontouchmove={handleManualScroll}
						onmousedown={handleManualScroll}
						class="p-4 text-white/90 text-xs sm:text-sm font-normal max-h-[50vh] overflow-y-auto leading-relaxed break-words scroll-smooth flex flex-col gap-1 sm:gap-1.5 [&::-webkit-scrollbar]:w-3 [&::-webkit-scrollbar-track]:bg-transparent [&::-webkit-scrollbar-thumb]:bg-white/90 hover:[&::-webkit-scrollbar-thumb]:bg-white [&::-webkit-scrollbar-thumb]:rounded-full"
					>
						{#if activeAudioCall.transcript}
							{#each activeAudioCall.transcript.match(/[^.!?]+[.!?]*/g)?.map((s: string) => s.trim()).filter(Boolean) || [activeAudioCall.transcript] as sentence}
								<p>{sentence}</p>
							{/each}
						{/if}
					</div>
				</div>
			{/if}
			<div class="p-3 sm:p-4 flex flex-col sm:flex-row items-center gap-3 sm:gap-4 w-full">
			<div class="flex flex-col flex-1 min-w-0 px-2 sm:px-0 w-full sm:w-auto pr-8 sm:pr-0">
				<div class="text-base sm:text-lg font-extrabold text-white truncate flex items-center gap-1.5 drop-shadow-sm">
					<span class="tracking-tight truncate">{activeAudioCall.src}</span>
					<Icon name="icon_4" class="w-3.5 h-3.5 text-white shrink-0" />
					<span class="tracking-tight truncate">{activeAudioCall.dst}</span>
				</div>
				<div class="text-sm text-white font-semibold mt-1 flex items-center gap-1.5 drop-shadow-sm whitespace-nowrap">
					<Icon name="icon_5" class="w-3.5 h-3.5 text-white shrink-0 -translate-y-[2px]" />
					{formattedDate} • {formattedTime}
				</div>
			</div>
			<div class="w-full sm:w-64 shrink-0 mt-2 sm:mt-0">
				{#key activeAudioCall.id}
					<AudioPlayer src={`/api/audio/${activeAudioCall.filename.split('/').map(encodeURIComponent).join('/')}`} autoPlay={store.autoPlay} bind:playing={globalAudioPlaying} bind:currentTime bind:duration />
				{/key}
			</div>

			<div class="flex items-center sm:gap-1 absolute top-2 right-2 sm:static sm:top-auto sm:right-auto">
				{#if settings.enableSTT && activeAudioCall.transcript}
					<button 
						class="w-8 h-8 flex items-center justify-center rounded-lg {store.showTranscript ? 'text-teal-300 bg-white/20' : 'text-white hover:bg-white/20'} transition-colors drop-shadow-sm" 
						onclick={() => store.showTranscript = !store.showTranscript} 
						aria-label={store.showTranscript ? t('hideSTT') : t('showSTT')} 
						use:tooltip={{ text: store.showTranscript ? t('hideSTT') : t('showSTT'), position: 'bottom' }}>
						<Icon name="icon_74" class="w-5 h-5 sm:w-4 sm:h-4" />
					</button>
				{/if}
				<a href={`/api/audio/${activeAudioCall.filename.split('/').map(encodeURIComponent).join('/')}?download=true`} download aria-label={t('downloadAudio')} class="w-8 h-8 flex items-center justify-center rounded-lg text-white hover:bg-white/20 transition-colors drop-shadow-sm" use:tooltip={{ text: t('downloadAudio'), position: 'bottom' }}>
					<Icon name="icon_6" class="w-5 h-5 sm:w-4 sm:h-4" />
				</a>
				<button class="w-8 h-8 flex items-center justify-center rounded-lg text-white hover:bg-white/20 transition-colors drop-shadow-sm" onclick={() => { activeAudioCall = null; store.showTranscript = false; }} aria-label={t('close')} use:tooltip={{ text: t('closePlayer'), position: 'bottom' }}>
					<Icon name="icon_1" class="w-5 h-5 sm:w-4 sm:h-4" />
				</button>
			</div>
			</div>
		</div>
	</div>
{/if}

