<script lang="ts">
	import { t } from '$lib/stores/i18n.svelte';
	import AudioPlayer from '$lib/components/AudioPlayer.svelte';
	import Tooltip from '$lib/components/Tooltip.svelte';

	let { 
		activeAudioCall = $bindable<any | null>(null), 
		globalAudioPlaying = $bindable(false), 
		formattedDate = '', 
		formattedTime = '' 
	} = $props<{
		activeAudioCall?: any | null;
		globalAudioPlaying?: boolean;
		formattedDate?: string;
		formattedTime?: string;
	}>();
</script>

{#if activeAudioCall}
	<div class="fixed bottom-4 sm:bottom-6 left-1/2 -translate-x-1/2 z-[150] w-[calc(100%-2rem)] sm:w-max max-w-[calc(100%-2rem)] lg:max-w-3xl min-w-[320px] bg-gradient-to-r from-blue-600 to-teal-500 dark:from-blue-950 dark:to-teal-950 border border-white/20 dark:border-white/5 rounded-2xl shadow-[0_0_40px_rgba(0,113,213,0.25)] dark:shadow-[0_0_50px_rgba(0,0,0,0.6)] p-3 sm:p-4 flex flex-col sm:flex-row items-center gap-3 sm:gap-4 transition-all animate-in slide-in-from-bottom-8 duration-300">
		<div class="flex flex-col flex-1 min-w-0 px-2 sm:px-0 w-full sm:w-auto pr-8 sm:pr-0">
			<div class="text-base sm:text-lg font-extrabold text-white truncate flex items-center gap-1.5 drop-shadow-sm">
				<span class="tracking-tight truncate">{activeAudioCall.src}</span>
				<svg class="w-3.5 h-3.5 text-white shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M14 5l7 7m0 0l-7 7m7-7H3"></path></svg>
				<span class="tracking-tight truncate">{activeAudioCall.dst}</span>
			</div>
			<div class="text-sm text-white font-semibold mt-1 flex items-center gap-1.5 drop-shadow-sm whitespace-nowrap">
				<svg class="w-3.5 h-3.5 text-white shrink-0 -translate-y-[2px]" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"></path></svg>
				{formattedDate} • {formattedTime}
			</div>
		</div>
		<div class="w-full sm:w-64 shrink-0 mt-2 sm:mt-0">
			{#key activeAudioCall.id}
				<AudioPlayer src={`/api/audio/${activeAudioCall.filename.split('/').map(encodeURIComponent).join('/')}`} autoPlay={true} bind:playing={globalAudioPlaying} />
			{/key}
		</div>

		<div class="flex items-center sm:gap-1 absolute top-2 right-2 sm:static sm:top-auto sm:right-auto">
			<Tooltip text={t('downloadAudio')} position="bottom">
				<a href={`/api/audio/${activeAudioCall.filename.split('/').map(encodeURIComponent).join('/')}?download=true`} download aria-label={t('downloadAudio')} class="w-8 h-8 flex items-center justify-center rounded-lg text-white hover:bg-white/20 transition-colors drop-shadow-sm">
					<svg class="w-5 h-5 sm:w-4 sm:h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4"></path></svg>
				</a>
			</Tooltip>
			<Tooltip text={t('closePlayer')} position="bottom">
				<button class="w-8 h-8 flex items-center justify-center rounded-lg text-white hover:bg-white/20 transition-colors drop-shadow-sm" onclick={() => activeAudioCall = null} aria-label={t('close')}>
					<svg class="w-5 h-5 sm:w-4 sm:h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M6 18L18 6M6 6l12 12"></path></svg>
				</button>
			</Tooltip>
		</div>
	</div>
{/if}
