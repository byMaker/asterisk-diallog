<script lang="ts">
	let { src = '' } = $props<{ src: string }>();

	let audio: HTMLAudioElement;
	let playing = $state(false);
	let duration = $state(0);
	let currentTime = $state(0);
	let seeking = $state(false);

	function togglePlay() {
		if (playing) {
			audio.pause();
		} else {
			audio.play();
		}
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

<div class="flex items-center gap-3 bg-slate-100 dark:bg-[#252f43] rounded-full px-2.5 py-1.5 w-full max-w-[200px] opacity-60 group-hover:opacity-100 transition-opacity">
	<audio
		bind:this={audio}
		{src}
		preload="none"
		onplay={() => playing = true}
		onpause={() => playing = false}
		ontimeupdate={onTimeUpdate}
		ondurationchange={onDurationChange}
		onloadedmetadata={onDurationChange}
	></audio>

	<button 
		class="w-8 h-8 flex items-center justify-center rounded-full bg-teal-500 hover:bg-teal-600 text-white shrink-0 shadow-sm transition-colors cursor-pointer"
		onclick={togglePlay}
		type="button"
	>
		{#if playing}
			<svg class="w-4 h-4" viewBox="0 0 24 24" fill="currentColor"><path d="M6 4h4v16H6zm8 0h4v16h-4z"/></svg>
		{:else}
			<svg class="w-4 h-4 ml-0.5" viewBox="0 0 24 24" fill="currentColor"><path d="M8 5v14l11-7z"/></svg>
		{/if}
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
			class="w-full h-1 bg-slate-300 dark:bg-[#374151] rounded-lg appearance-none cursor-pointer accent-teal-500"
		/>
		<div class="flex justify-between text-[10px] text-slate-500 dark:text-slate-400 leading-none font-mono mt-0.5">
			<span>{formatTime(currentTime)}</span>
			<span>{formatTime(duration)}</span>
		</div>
	</div>
</div>
