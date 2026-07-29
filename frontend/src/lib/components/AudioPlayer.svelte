<script lang="ts">
	import { addToast } from '$lib/stores/toast.svelte.js';
	import { t } from '$lib/stores/i18n.svelte';
	import { browser } from '$app/environment';
	import Tooltip from '$lib/components/Tooltip.svelte';

	let { src = '', autoPlay = false, playing = $bindable(false) } = $props<{ src: string, autoPlay?: boolean, playing?: boolean }>();

	let audio: HTMLAudioElement;
	let duration = $state(0);
	let currentTime = $state(0);
	let seeking = $state(false);
	let volume = $state(browser ? parseFloat(localStorage.getItem('audioVolume') || '1') : 1);

	$effect(() => {
		if (browser) {
			localStorage.setItem('audioVolume', volume.toString());
		}
	});

	$effect(() => {
		if (audio) {
			if (playing && audio.paused) {
				audio.play().catch(() => {});
			} else if (!playing && !audio.paused) {
				audio.pause();
			}
		}
	});

	function togglePlay() {
		playing = !playing;
	}

	function handleError() {
		playing = false;
		addToast(t('audioError'), 'error');
	}

	function onTimeUpdate() {
		if (!seeking) currentTime = audio.currentTime;
	}

	function onDurationChange() {
		duration = audio.duration;
	}

	function formatTime(seconds: number) {
		if (!seconds || isNaN(seconds)) return "00:00";
		const m = Math.floor(seconds / 60);
		const s = Math.floor(seconds % 60);
		return `${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`;
	}

	function handleSeek(e: Event) {
		const target = e.target as HTMLInputElement;
		const time = parseFloat(target.value);
		audio.currentTime = time;
		currentTime = time;
	}
</script>

<div class={`flex items-center gap-3 bg-black/5 dark:bg-black/20 rounded-xl pl-1.5 pr-2.5 py-1.5 w-full transition-all border ${playing ? 'opacity-100 border-teal-500/50' : 'opacity-60 group-hover:opacity-100 border-transparent'}`}>
	<audio
		bind:this={audio}
		bind:volume
		{src}
		autoplay={autoPlay}
		preload="none"
		onplay={() => {
			playing = true;
			document.querySelectorAll('audio').forEach(a => {
				if (a !== audio && !a.paused) a.pause();
			});
		}}
		onpause={() => playing = false}
		onended={() => playing = false}
		ontimeupdate={onTimeUpdate}
		ondurationchange={onDurationChange}
		onloadedmetadata={onDurationChange}
		onerror={handleError}
	></audio>

	<button 
		class="relative cursor-pointer flex items-center justify-center w-8 h-8 rounded-lg shrink-0 transition-all shadow-sm bg-white dark:bg-[#1f2937] text-teal-600 dark:text-teal-400 border border-teal-500/50 hover:border-teal-500/80"
		onclick={togglePlay}
		type="button"
	>
		<div class="flex items-center justify-center">
			{#if playing}
				<svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="currentColor"><path d="M6 4h4v16H6zm8 0h4v16h-4z"/></svg>
			{:else}
				<svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="currentColor" stroke="none" class="ml-[2px]"><polygon points="5 3 19 12 5 21 5 3"/></svg>
			{/if}
		</div>
	</button>

	<div class="flex flex-col flex-1 gap-1">
		<!-- svelte-ignore a11y_unknown_role -->
		<input 
			type="range" 
			min="0" 
			max={duration || 100} 
			value={currentTime} 
			onmousedown={() => seeking = true}
			onmouseup={() => seeking = false}
			oninput={(e) => { currentTime = parseFloat((e.target as HTMLInputElement).value); }}
			onchange={handleSeek}
			class="w-full h-1.5 bg-slate-300 dark:bg-white/30 rounded-sm appearance-none cursor-pointer [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:w-3.5 [&::-webkit-slider-thumb]:h-3.5 [&::-webkit-slider-thumb]:bg-teal-500 [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:shadow-sm [&::-webkit-slider-thumb]:transition-transform hover:[&::-webkit-slider-thumb]:scale-[1.2] [&::-moz-range-thumb]:w-3.5 [&::-moz-range-thumb]:h-3.5 [&::-moz-range-thumb]:bg-teal-500 [&::-moz-range-thumb]:rounded-full [&::-moz-range-thumb]:border-none [&::-moz-range-thumb]:shadow-sm [&::-moz-range-thumb]:transition-transform hover:[&::-moz-range-thumb]:scale-[1.2]"
		/>
		<div class="flex justify-between items-center text-[11px] text-white font-bold leading-none font-mono mt-1 drop-shadow-sm">
			<span>{formatTime(currentTime)}</span>
			
			<div class="flex items-center gap-1.5 shrink-0 w-16 group/vol mx-2">
				<Tooltip text={volume === 0 ? t('unmute') : t('mute')} position="top">
					<button class="text-white/70 hover:text-white" onclick={() => volume = volume === 0 ? 1 : 0}>
						{#if volume === 0}
							<svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><line x1="23" y1="9" x2="17" y2="15"/><line x1="17" y1="9" x2="23" y2="15"/></svg>
						{:else if volume < 0.5}
							<svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><path d="M15.54 8.46a5 5 0 0 1 0 7.07"/></svg>
						{:else}
							<svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><path d="M19.07 4.93a10 10 0 0 1 0 14.14M15.54 8.46a5 5 0 0 1 0 7.07"/></svg>
						{/if}
					</button>
				</Tooltip>
				<input 
					type="range" 
					min="0" 
					max="1" 
					step="0.01" 
					bind:value={volume}
					class="w-full h-1 bg-white/30 rounded-sm appearance-none cursor-pointer [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:w-2.5 [&::-webkit-slider-thumb]:h-2.5 [&::-webkit-slider-thumb]:bg-white [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:shadow-sm [&::-webkit-slider-thumb]:transition-transform hover:[&::-webkit-slider-thumb]:scale-[1.2] [&::-moz-range-thumb]:w-2.5 [&::-moz-range-thumb]:h-2.5 [&::-moz-range-thumb]:bg-white [&::-moz-range-thumb]:rounded-full [&::-moz-range-thumb]:border-none [&::-moz-range-thumb]:shadow-sm [&::-moz-range-thumb]:transition-transform hover:[&::-moz-range-thumb]:scale-[1.2] opacity-50 group-hover/vol:opacity-100 transition-opacity"
				/>
			</div>

			<span>{formatTime(duration)}</span>
		</div>
	</div>
</div>
