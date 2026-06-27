<script lang="ts">
	import { fade } from 'svelte/transition';

	let { 
		text, 
		children, 
		position = 'bottom',
		align = 'center'
	} = $props<{
		text: string;
		children: any;
		position?: 'top' | 'bottom' | 'left' | 'right';
		align?: 'left' | 'center' | 'right';
	}>();

	let show = $state(false);
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div 
	class="relative inline-flex" 
	onmouseenter={() => show = true} 
	onmouseleave={() => show = false}
>
	{@render children()}
	
	{#if show}
		<div 
			transition:fade={{ duration: 150 }}
			class={`absolute z-[9999] px-2.5 py-1.5 text-xs font-medium text-white bg-slate-800 dark:bg-slate-700 rounded-lg shadow-lg whitespace-nowrap pointer-events-none 
				${position === 'top' ? 'bottom-full mb-2' : ''}
				${position === 'bottom' ? 'top-full mt-2' : ''}
				${(position === 'top' || position === 'bottom') && align === 'center' ? 'left-1/2 -translate-x-1/2' : ''}
				${(position === 'top' || position === 'bottom') && align === 'right' ? 'right-0' : ''}
				${(position === 'top' || position === 'bottom') && align === 'left' ? 'left-0' : ''}
				${position === 'left' ? 'right-full top-1/2 -translate-y-1/2 mr-2' : ''}
				${position === 'right' ? 'left-full top-1/2 -translate-y-1/2 ml-2' : ''}
			`}
		>
			{text}
			<!-- Arrow -->
			<div 
				class={`absolute w-2 h-2 bg-slate-800 dark:bg-slate-700 rotate-45 
					${position === 'top' ? 'bottom-[-4px]' : ''}
					${position === 'bottom' ? 'top-[-4px]' : ''}
					${(position === 'top' || position === 'bottom') && align === 'center' ? 'left-1/2 -translate-x-1/2' : ''}
					${(position === 'top' || position === 'bottom') && align === 'right' ? 'right-3.5' : ''}
					${(position === 'top' || position === 'bottom') && align === 'left' ? 'left-3.5' : ''}
					${position === 'left' ? 'right-[-4px] top-1/2 -translate-y-1/2' : ''}
					${position === 'right' ? 'left-[-4px] top-1/2 -translate-y-1/2' : ''}
				`}
			></div>
		</div>
	{/if}
</div>
