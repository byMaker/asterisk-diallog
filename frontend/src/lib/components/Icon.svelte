<script lang="ts">
	import { icons } from './icons';

	let { name, class: className = "w-5 h-5", ...rest } = $props<{
		name: string;
		class?: string;
		[key: string]: any;
	}>();

	let icon = $derived(icons[name]);
</script>

{#if icon}
	<svg 
		class={className} 
		viewBox={icon.viewBox || "0 0 24 24"} 
		fill={icon.fill || "none"} 
		stroke={icon.stroke || "currentColor"} 
		stroke-width={icon.strokeWidth || "2"}
		stroke-linecap={(icon as any).strokeLinecap || "round"}
		stroke-linejoin={(icon as any).strokeLinejoin || "round"}
		xmlns="http://www.w3.org/2000/svg"
		{...rest}
	>
		{@html icon.paths}
	</svg>
{/if}
