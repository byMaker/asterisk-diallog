<script lang="ts">
	import { icons } from './icons';
</script>

<svg width="0" height="0" class="hidden" style="display: none;">
	<defs>
		{#each Object.entries(icons) as [name, icon]}
			<symbol id={name} viewBox={icon.viewBox || "0 0 24 24"}>
				<g fill={icon.fill || "none"} stroke={icon.stroke || "currentColor"} stroke-width={icon.strokeWidth || "2"} stroke-linecap="round" stroke-linejoin="round">
					{@html icon.paths}
				</g>
			</symbol>
		{/each}
	</defs>
</svg>
