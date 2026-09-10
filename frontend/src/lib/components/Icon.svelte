<script lang="ts">
	import { icons } from './icons';

	let { name, class: className = "w-5 h-5", ...rest } = $props<{
		name: string;
		class?: string;
		[key: string]: any;
	}>();

	let icon = $derived(icons[name] || null);
</script>

{#if icon}
	<svg 
		class={className} 
		viewBox={icon.viewBox || "0 0 24 24"} 
		{...rest}
	>
		<use href={`#${name}`} />
	</svg>
{/if}
