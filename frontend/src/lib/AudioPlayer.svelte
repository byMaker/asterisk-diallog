<script lang="ts">
	import { addToast } from '$lib/toast.svelte.js';

	let { src = '', autoPlay = false, playing = $bindable(false) } = $props<{ src: string, autoPlay?: boolean, playing?: boolean }>();

	let audio: HTMLAudioElement;
	let duration = $state(0);
	let currentTime = $state(0);
	let seeking = $state(false);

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
		addToast('Audio file not found or cannot be played', 'error');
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

<div class={`flex items-center gap-3 bg-black/5 dark:bg-black/20 rounded-full px-2.5 py-1.5 w-full transition-all border ${playing ? 'opacity-100 border-teal-500/50' : 'opacity-60 group-hover:opacity-100 border-transparent'}`}>
	<audio
		bind:this={audio}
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
		class="relative cursor-pointer flex items-center justify-center w-8 h-8 rounded-full shrink-0 group transition-all shadow-sm"
		onclick={togglePlay}
		type="button"
	>
		<!-- Gradient border layer -->
		<div class="absolute inset-0 rounded-full bg-gradient-to-tr from-teal-500 to-blue-600 opacity-60 group-hover:opacity-100 transition-opacity"></div>
		<!-- Inner background layer -->
		<div class="absolute inset-[1.5px] rounded-full bg-white dark:bg-[#1f2937] flex items-center justify-center">
			<div class="text-teal-600 dark:text-teal-400 flex items-center justify-center">
				{#if playing}
					<svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="currentColor"><path d="M6 4h4v16H6zm8 0h4v16h-4z"/></svg>
				{:else}
					<svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="currentColor" stroke="none" class="ml-[2px]"><polygon points="5 3 19 12 5 21 5 3"/></svg>
				{/if}
			</div>
		</div>
	</button>

	<div class="flex flex-col flex-1 mr-1 gap-1">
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
			class="w-full h-1.5 bg-white/50 rounded-lg appearance-none cursor-pointer [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:w-4 [&::-webkit-slider-thumb]:h-4 [&::-webkit-slider-thumb]:bg-white [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:shadow-sm [&::-moz-range-thumb]:w-4 [&::-moz-range-thumb]:h-4 [&::-moz-range-thumb]:bg-white [&::-moz-range-thumb]:rounded-full [&::-moz-range-thumb]:border-none [&::-moz-range-thumb]:shadow-sm"
		/>
		<div class="flex justify-between text-[11px] text-white font-bold leading-none font-mono mt-1 drop-shadow-sm">
			<span>{formatTime(currentTime)}</span>
			<span>{formatTime(duration)}</span>
		</div>
	</div>
</div>
